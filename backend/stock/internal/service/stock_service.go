package service

import (
	"context"
	"errors"
	"fmt"

	"github/t-takamichi/fintech-game/backend/stock/internal/client"
	"github/t-takamichi/fintech-game/backend/stock/internal/domain"
	"github/t-takamichi/fintech-game/backend/stock/internal/entity"
	"github/t-takamichi/fintech-game/backend/stock/internal/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrInvalidInput        = errors.New("invalid input")
	ErrNotFound            = errors.New("stock not found")
	ErrInsufficientShares  = errors.New("insufficient stock holdings")
	ErrAccountFrozen       = errors.New("bank account is frozen")
	ErrInsufficientBalance = errors.New("insufficient bank balance")
)

type StockService interface {
	ListStocks(ctx context.Context) ([]domain.StockView, error)
	GetStockDetail(ctx context.Context, code string) (*domain.StockDetail, error)
	GetPortfolio(ctx context.Context, subjectID string) (*domain.Portfolio, error)
	BuyStock(ctx context.Context, subjectID, stockCode string, quantity int64, idempotencyKey *uuid.UUID) (*domain.TradeResult, error)
	SellStock(ctx context.Context, subjectID, stockCode string, quantity int64, idempotencyKey *uuid.UUID) (*domain.TradeResult, error)
	ConsumePendingOrders(ctx context.Context) ([]domain.PendingOrderSummary, error)
	UpdatePrices(ctx context.Context, items []domain.PriceUpdateItem) ([]domain.StockView, error)
	LiquidateAccount(ctx context.Context, subjectID string) (*domain.LiquidationResult, error)
	LiquidateAll(ctx context.Context) ([]domain.LiquidationResult, error)
	ResetHoldings(ctx context.Context, subjectID string) error
}

type stockService struct {
	repo       repository.StockRepository
	bankClient client.BankClient
	db         *gorm.DB
}

func NewStockService(repo repository.StockRepository, bankClient client.BankClient, db *gorm.DB) StockService {
	return &stockService{
		repo:       repo,
		bankClient: bankClient,
		db:         db,
	}
}

func (s *stockService) ListStocks(ctx context.Context) ([]domain.StockView, error) {
	stocks, err := s.repo.ListStocks(ctx)
	if err != nil {
		return nil, err
	}
	res := make([]domain.StockView, 0, len(stocks))
	for i := range stocks {
		res = append(res, toStockView(&stocks[i]))
	}
	return res, nil
}

func (s *stockService) GetStockDetail(ctx context.Context, code string) (*domain.StockDetail, error) {
	stock, err := s.repo.GetStockByCode(ctx, code)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	histories, err := s.repo.GetPriceHistory(ctx, stock.ID)
	if err != nil {
		return nil, err
	}
	items := make([]domain.PriceHistoryItem, 0, len(histories))
	for _, h := range histories {
		items = append(items, domain.PriceHistoryItem{
			Cycle:     h.Cycle,
			Price:     h.Price,
			Reason:    h.Reason,
			CreatedAt: h.CreatedAt,
		})
	}
	return &domain.StockDetail{
		Stock:   toStockView(stock),
		History: items,
	}, nil
}

func (s *stockService) GetPortfolio(ctx context.Context, subjectID string) (*domain.Portfolio, error) {
	stocks, err := s.repo.ListStocks(ctx)
	if err != nil {
		return nil, err
	}
	stockMap := make(map[uuid.UUID]entity.Stock, len(stocks))
	for _, st := range stocks {
		stockMap[st.ID] = st
	}

	holdings, err := s.repo.ListHoldingsBySubjectID(ctx, subjectID)
	if err != nil {
		return nil, err
	}

	items := make([]domain.HoldingItem, 0, len(holdings))
	var totalValue, totalCost int64
	for _, h := range holdings {
		st, ok := stockMap[h.StockID]
		if !ok {
			continue
		}
		val := h.Quantity * st.CurrentPrice
		cost := h.Quantity * h.AvgCost
		items = append(items, domain.HoldingItem{
			StockCode:     st.Code,
			StockName:     st.Name,
			Category:      st.Category,
			Quantity:      h.Quantity,
			AvgCost:       h.AvgCost,
			CurrentPrice:  st.CurrentPrice,
			MarketValue:   val,
			UnrealizedPnL: val - cost,
		})
		totalValue += val
		totalCost += cost
	}

	return &domain.Portfolio{
		SubjectID:        subjectID,
		Holdings:         items,
		TotalMarketValue: totalValue,
		TotalCost:        totalCost,
		TotalPnL:         totalValue - totalCost,
	}, nil
}

func (s *stockService) BuyStock(ctx context.Context, subjectID, stockCode string, quantity int64, idempotencyKey *uuid.UUID) (*domain.TradeResult, error) {
	if subjectID == "" || stockCode == "" || quantity <= 0 {
		return nil, fmt.Errorf("%w: subject_id, stock_code and positive quantity are required", ErrInvalidInput)
	}

	status, err := s.bankClient.GetAccountStatus(ctx, subjectID)
	if err != nil {
		return nil, fmt.Errorf("failed to check bank status: %w", err)
	}
	if status.IsFrozen {
		return nil, ErrAccountFrozen
	}

	stock, err := s.repo.GetStockByCode(ctx, stockCode)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	totalAmount := stock.CurrentPrice * quantity
	if status.Balance < totalAmount {
		return nil, ErrInsufficientBalance
	}

	if idempotencyKey == nil {
		k := uuid.New()
		idempotencyKey = &k
	}

	var result *domain.TradeResult
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if existing, err := s.repo.GetOrderByIdempotencyKeyTx(ctx, tx, *idempotencyKey); err == nil && existing != nil {
			result = &domain.TradeResult{
				OrderID:     existing.ID,
				SubjectID:   existing.SubjectID,
				StockCode:   stock.Code,
				Side:        existing.Side,
				Quantity:    existing.Quantity,
				Price:       existing.Price,
				TotalAmount: existing.TotalAmount,
				BankBalance: status.Balance,
			}
			return nil
		}

		bankRes, err := s.bankClient.ExecuteTransaction(ctx, subjectID, -totalAmount, "BUY", truncateDesc(stock.Name+"購入", 15), idempotencyKey.String())
		if err != nil {
			return fmt.Errorf("bank debit failed: %w", err)
		}

		holding, err := s.repo.GetHoldingForUpdateTx(ctx, tx, subjectID, stock.ID)
		if err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
			holding = &entity.StockHolding{
				ID:        uuid.New(),
				SubjectID: subjectID,
				StockID:   stock.ID,
				Quantity:  quantity,
				AvgCost:   stock.CurrentPrice,
			}
		} else {
			newQty := holding.Quantity + quantity
			holding.AvgCost = (holding.Quantity*holding.AvgCost + totalAmount) / newQty
			holding.Quantity = newQty
		}

		if err := s.repo.UpsertHoldingTx(ctx, tx, holding); err != nil {
			return err
		}

		order := &entity.StockOrder{
			ID:             uuid.New(),
			SubjectID:      subjectID,
			StockID:        stock.ID,
			Side:           "BUY",
			Quantity:       quantity,
			Price:          stock.CurrentPrice,
			TotalAmount:    totalAmount,
			IdempotencyKey: idempotencyKey,
		}
		if err := s.repo.CreateOrderTx(ctx, tx, order); err != nil {
			return err
		}

		result = &domain.TradeResult{
			OrderID:     order.ID,
			SubjectID:   subjectID,
			StockCode:   stock.Code,
			Side:        "BUY",
			Quantity:    quantity,
			Price:       stock.CurrentPrice,
			TotalAmount: totalAmount,
			BankBalance: bankRes.Balance,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *stockService) SellStock(ctx context.Context, subjectID, stockCode string, quantity int64, idempotencyKey *uuid.UUID) (*domain.TradeResult, error) {
	if subjectID == "" || stockCode == "" || quantity <= 0 {
		return nil, fmt.Errorf("%w: subject_id, stock_code and positive quantity are required", ErrInvalidInput)
	}

	status, err := s.bankClient.GetAccountStatus(ctx, subjectID)
	if err != nil {
		return nil, fmt.Errorf("failed to check bank status: %w", err)
	}
	if status.IsFrozen {
		return nil, ErrAccountFrozen
	}

	stock, err := s.repo.GetStockByCode(ctx, stockCode)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	totalAmount := stock.CurrentPrice * quantity
	if idempotencyKey == nil {
		k := uuid.New()
		idempotencyKey = &k
	}

	var result *domain.TradeResult
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if existing, err := s.repo.GetOrderByIdempotencyKeyTx(ctx, tx, *idempotencyKey); err == nil && existing != nil {
			result = &domain.TradeResult{
				OrderID:     existing.ID,
				SubjectID:   existing.SubjectID,
				StockCode:   stock.Code,
				Side:        existing.Side,
				Quantity:    existing.Quantity,
				Price:       existing.Price,
				TotalAmount: existing.TotalAmount,
				BankBalance: status.Balance,
			}
			return nil
		}

		holding, err := s.repo.GetHoldingForUpdateTx(ctx, tx, subjectID, stock.ID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrInsufficientShares
			}
			return err
		}
		if holding.Quantity < quantity {
			return ErrInsufficientShares
		}

		holding.Quantity -= quantity
		if err := s.repo.UpsertHoldingTx(ctx, tx, holding); err != nil {
			return err
		}

		bankRes, err := s.bankClient.ExecuteTransaction(ctx, subjectID, totalAmount, "SELL", truncateDesc(stock.Name+"売却", 15), idempotencyKey.String())
		if err != nil {
			return fmt.Errorf("bank credit failed: %w", err)
		}

		order := &entity.StockOrder{
			ID:             uuid.New(),
			SubjectID:      subjectID,
			StockID:        stock.ID,
			Side:           "SELL",
			Quantity:       quantity,
			Price:          stock.CurrentPrice,
			TotalAmount:    totalAmount,
			IdempotencyKey: idempotencyKey,
		}
		if err := s.repo.CreateOrderTx(ctx, tx, order); err != nil {
			return err
		}

		result = &domain.TradeResult{
			OrderID:     order.ID,
			SubjectID:   subjectID,
			StockCode:   stock.Code,
			Side:        "SELL",
			Quantity:    quantity,
			Price:       stock.CurrentPrice,
			TotalAmount: totalAmount,
			BankBalance: bankRes.Balance,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *stockService) ConsumePendingOrders(ctx context.Context) ([]domain.PendingOrderSummary, error) {
	stocks, err := s.repo.ListStocks(ctx)
	if err != nil {
		return nil, err
	}
	codeByID := make(map[uuid.UUID]string, len(stocks))
	summaries := make(map[string]*domain.PendingOrderSummary, len(stocks))
	for _, st := range stocks {
		codeByID[st.ID] = st.Code
		summaries[st.Code] = &domain.PendingOrderSummary{StockCode: st.Code}
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		orders, err := s.repo.ConsumePendingOrdersTx(ctx, tx)
		if err != nil {
			return err
		}
		for _, o := range orders {
			code, ok := codeByID[o.StockID]
			if !ok {
				continue
			}
			sum := summaries[code]
			if o.Side == "BUY" {
				sum.BuyQty += o.Quantity
				sum.NetDemand += o.Quantity
			} else if o.Side == "SELL" {
				sum.SellQty += o.Quantity
				sum.NetDemand -= o.Quantity
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	res := make([]domain.PendingOrderSummary, 0, len(summaries))
	for _, st := range stocks {
		res = append(res, *summaries[st.Code])
	}
	return res, nil
}

func (s *stockService) UpdatePrices(ctx context.Context, items []domain.PriceUpdateItem) ([]domain.StockView, error) {
	var updated []domain.StockView
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, item := range items {
			stock, err := s.repo.GetStockByCode(ctx, item.StockCode)
			if err != nil {
				return err
			}
			newPrice := max(int64(100), item.NewPrice)
			stock.PreviousPrice = stock.CurrentPrice
			stock.CurrentPrice = newPrice
			stock.CityLevel = calcCityLevel(stock.BasePrice, newPrice)

			history := &entity.StockPriceHistory{
				StockID: stock.ID,
				Cycle:   item.Cycle,
				Price:   newPrice,
				Reason:  item.Reason,
			}
			if err := s.repo.UpdateStockPriceTx(ctx, tx, stock, history); err != nil {
				return err
			}
			updated = append(updated, toStockView(stock))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (s *stockService) LiquidateAccount(ctx context.Context, subjectID string) (*domain.LiquidationResult, error) {
	stocks, err := s.repo.ListStocks(ctx)
	if err != nil {
		return nil, err
	}
	stockMap := make(map[uuid.UUID]entity.Stock, len(stocks))
	for _, st := range stocks {
		stockMap[st.ID] = st
	}

	holdings, err := s.repo.ListHoldingsBySubjectID(ctx, subjectID)
	if err != nil {
		return nil, err
	}

	var soldCount int
	var totalProceeds int64

	if len(holdings) > 0 {
		err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			for _, h := range holdings {
				if h.Quantity <= 0 {
					continue
				}
				locked, err := s.repo.GetHoldingForUpdateTx(ctx, tx, subjectID, h.StockID)
				if err != nil || locked.Quantity <= 0 {
					continue
				}
				st := stockMap[locked.StockID]
				proceeds := locked.Quantity * st.CurrentPrice
				qty := locked.Quantity
				locked.Quantity = 0
				if err := s.repo.UpsertHoldingTx(ctx, tx, locked); err != nil {
					return err
				}

				idempKey := uuid.New()
				if _, err := s.bankClient.ExecuteTransaction(ctx, subjectID, proceeds, "SELL", truncateDesc("強制売却:"+st.Name, 15), idempKey.String()); err != nil {
					return err
				}

				order := &entity.StockOrder{
					ID:             uuid.New(),
					SubjectID:      subjectID,
					StockID:        st.ID,
					Side:           "SELL",
					Quantity:       qty,
					Price:          st.CurrentPrice,
					TotalAmount:    proceeds,
					SettledInBatch: true,
					IdempotencyKey: &idempKey,
				}
				if err := s.repo.CreateOrderTx(ctx, tx, order); err != nil {
					return err
				}
				soldCount++
				totalProceeds += proceeds
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}

	var repaid int64
	bankStatus, err := s.bankClient.GetAccountStatus(ctx, subjectID)
	if err != nil {
		return nil, err
	}

	if !bankStatus.IsFrozen && bankStatus.Balance > 0 && bankStatus.LoanPrincipal > 0 {
		repay := min(bankStatus.Balance, bankStatus.LoanPrincipal)
		repayKey := uuid.New().String()
		if _, err := s.bankClient.ExecuteTransaction(ctx, subjectID, -repay, "REPAYMENT", "ローン返済", repayKey); err != nil {
			return nil, err
		}
		repaid = repay
	}

	settled, err := s.bankClient.SettleAccount(ctx, subjectID)
	if err != nil {
		return nil, err
	}

	return &domain.LiquidationResult{
		SubjectID:        subjectID,
		SoldCount:        soldCount,
		TotalProceeds:    totalProceeds,
		RepaidAmount:     repaid,
		FinalBankBalance: settled.Balance,
		FinalCreditScore: settled.CreditScore,
		IsFrozen:         settled.IsFrozen,
	}, nil
}

func (s *stockService) LiquidateAll(ctx context.Context) ([]domain.LiquidationResult, error) {
	subjects, err := s.repo.ListAllNonZeroHoldingSubjects(ctx)
	if err != nil {
		return nil, err
	}
	results := make([]domain.LiquidationResult, 0, len(subjects))
	for _, sub := range subjects {
		res, err := s.LiquidateAccount(ctx, sub)
		if err != nil {
			return nil, fmt.Errorf("failed to liquidate %s: %w", sub, err)
		}
		results = append(results, *res)
	}
	return results, nil
}

func calcCityLevel(basePrice, currentPrice int64) int {
	if basePrice <= 0 {
		return 1
	}
	ratio := float64(currentPrice) / float64(basePrice)
	switch {
	case ratio >= 1.8:
		return 5
	case ratio >= 1.4:
		return 4
	case ratio >= 1.15:
		return 3
	case ratio >= 0.9:
		return 2
	default:
		return 1
	}
}

func truncateDesc(s string, maxRunes int) string {
	r := []rune(s)
	if len(r) <= maxRunes {
		return s
	}
	return string(r[:maxRunes])
}

func toStockView(s *entity.Stock) domain.StockView {
	return domain.StockView{
		ID:            s.ID,
		Code:          s.Code,
		Name:          s.Name,
		Category:      s.Category,
		Description:   s.Description,
		BasePrice:     s.BasePrice,
		CurrentPrice:  s.CurrentPrice,
		PreviousPrice: s.PreviousPrice,
		PriceChange:   s.CurrentPrice - s.PreviousPrice,
		CityLevel:     s.CityLevel,
		UpdatedAt:     s.UpdatedAt,
	}
}

// ResetHoldings は新しい冒険のために保有株をすべて破棄する（売却代金は発生しない）。
// 口座がゲームオーバーで取引できない場合でも実行できるよう、銀行には触れない。
func (s *stockService) ResetHoldings(ctx context.Context, subjectID string) error {
	return s.db.WithContext(ctx).
		Model(&entity.StockHolding{}).
		Where("subject_id = ? AND quantity > 0", subjectID).
		Updates(map[string]any{"quantity": 0, "avg_cost": 0}).Error
}
