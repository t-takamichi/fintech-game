package service

import (
	"context"
	"errors"
	"testing"

	"github/t-takamichi/fintech-game/backend/stock/internal/client"
	"github/t-takamichi/fintech-game/backend/stock/internal/db"
	"github/t-takamichi/fintech-game/backend/stock/internal/domain"
	"github/t-takamichi/fintech-game/backend/stock/internal/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type mockBankClient struct {
	balance       int64
	loanPrincipal int64
	creditScore   int
	isFrozen      bool
	settled       bool
}

func (m *mockBankClient) GetAccountStatus(ctx context.Context, subjectID string) (*client.BankAccountStatus, error) {
	return &client.BankAccountStatus{
		Balance:       m.balance,
		LoanPrincipal: m.loanPrincipal,
		NetAsset:      m.balance - m.loanPrincipal,
		IsDebt:        m.balance < m.loanPrincipal,
		IsFrozen:      m.isFrozen,
		CreditScore:   m.creditScore,
	}, nil
}

func (m *mockBankClient) ExecuteTransaction(ctx context.Context, subjectID string, amount int64, txType, description, idempotencyKey string) (*client.BankAccountResponse, error) {
	if txType == "REPAYMENT" {
		repay := min(-amount, m.loanPrincipal)
		m.balance -= repay
		m.loanPrincipal -= repay
	} else {
		m.balance += amount
	}
	return &client.BankAccountResponse{
		Balance:       m.balance,
		LoanPrincipal: m.loanPrincipal,
		CreditScore:   m.creditScore,
		IsFrozen:      m.isFrozen,
	}, nil
}

func (m *mockBankClient) SettleAccount(ctx context.Context, subjectID string) (*client.BankAccountResponse, error) {
	m.settled = true
	if m.balance-m.loanPrincipal >= 0 {
		m.creditScore++
	} else {
		m.creditScore -= 2
		if m.creditScore <= 1 {
			m.creditScore = 1
			m.isFrozen = true
		}
	}
	return &client.BankAccountResponse{
		Balance:       m.balance,
		LoanPrincipal: m.loanPrincipal,
		CreditScore:   m.creditScore,
		IsFrozen:      m.isFrozen,
	}, nil
}

func setupStockTest(t *testing.T) (*gorm.DB, StockService, *mockBankClient) {
	t.Helper()
	gdb, err := db.InitDBFromEnv()
	if err != nil {
		t.Fatalf("failed to connect DB: %v", err)
	}
	if err := gdb.Exec("TRUNCATE TABLE stocks, stock_orders, stock_holdings, stock_price_histories CASCADE").Error; err != nil {
		t.Fatalf("failed to truncate tables: %v", err)
	}
	if err := db.SeedDefaultStocks(gdb); err != nil {
		t.Fatalf("failed to seed stocks: %v", err)
	}
	bank := &mockBankClient{
		balance:       1000000,
		loanPrincipal: 1000000,
		creditScore:   3,
	}
	repo := repository.NewStockRepository(gdb)
	svc := NewStockService(repo, bank, gdb)
	return gdb, svc, bank
}

func TestStockService_BuySellPortfolioAndLiquidate(t *testing.T) {
	_, svc, bank := setupStockTest(t)
	ctx := context.Background()
	subjectID := "player-stock-test-1"

	stocks, err := svc.ListStocks(ctx)
	if err != nil || len(stocks) < 3 {
		t.Fatalf("expected seeded stocks, got %d (err=%v)", len(stocks), err)
	}

	// 1. Buy 100 SWEETS (1000 * 100 = 100,000)
	idempKey := uuid.New()
	resBuy, err := svc.BuyStock(ctx, subjectID, "SWEETS", 100, &idempKey)
	if err != nil {
		t.Fatalf("BuyStock failed: %v", err)
	}
	if resBuy.TotalAmount != 100000 || bank.balance != 900000 {
		t.Fatalf("unexpected buy result: %+v, balance=%d", resBuy, bank.balance)
	}

	// Idempotent retry
	resBuy2, err := svc.BuyStock(ctx, subjectID, "SWEETS", 100, &idempKey)
	if err != nil || resBuy2.OrderID != resBuy.OrderID || bank.balance != 900000 {
		t.Fatalf("idempotency check failed: %+v, balance=%d", resBuy2, bank.balance)
	}

	// 2. Sell 40 SWEETS
	resSell, err := svc.SellStock(ctx, subjectID, "SWEETS", 40, nil)
	if err != nil {
		t.Fatalf("SellStock failed: %v", err)
	}
	if resSell.TotalAmount != 40000 || bank.balance != 940000 {
		t.Fatalf("unexpected sell result: %+v, balance=%d", resSell, bank.balance)
	}

	// Over-sell fails
	if _, err := svc.SellStock(ctx, subjectID, "SWEETS", 100, nil); !errors.Is(err, ErrInsufficientShares) {
		t.Fatalf("expected ErrInsufficientShares, got %v", err)
	}

	// 3. Consume pending orders
	pending, err := svc.ConsumePendingOrders(ctx)
	if err != nil {
		t.Fatalf("ConsumePendingOrders failed: %v", err)
	}
	var sweetsNet int64
	for _, p := range pending {
		if p.StockCode == "SWEETS" {
			sweetsNet = p.NetDemand
		}
	}
	if sweetsNet != 60 {
		t.Fatalf("expected SWEETS net demand 60, got %d", sweetsNet)
	}

	// 4. Update price (SWEETS 1000 -> 3000)
	_, err = svc.UpdatePrices(ctx, []domain.PriceUpdateItem{
		{StockCode: "SWEETS", NewPrice: 3000, Reason: "グミが大流行", Cycle: 1},
	})
	if err != nil {
		t.Fatalf("UpdatePrices failed: %v", err)
	}

	// 5. Portfolio evaluation (60 * 3000 = 180,000)
	pf, err := svc.GetPortfolio(ctx, subjectID)
	if err != nil {
		t.Fatalf("GetPortfolio failed: %v", err)
	}
	if pf.TotalMarketValue != 180000 || pf.TotalPnL != 120000 {
		t.Fatalf("unexpected portfolio: %+v", pf)
	}

	// 6. Liquidate (sells 60*3000=180,000 -> balance 1,120,000 -> repays 1,000,000 -> balance 120,000, score 4)
	liq, err := svc.LiquidateAccount(ctx, subjectID)
	if err != nil {
		t.Fatalf("LiquidateAccount failed: %v", err)
	}
	if liq.TotalProceeds != 180000 || liq.RepaidAmount != 1000000 || liq.FinalBankBalance != 120000 || liq.FinalCreditScore != 4 {
		t.Fatalf("unexpected liquidation: %+v", liq)
	}

	// 7. 新しい冒険のリセット：買った株が取り残されない
	if _, err := svc.BuyStock(ctx, subjectID, "SWEETS", 5, nil); err != nil {
		t.Fatalf("BuyStock after liquidation failed: %v", err)
	}
	if err := svc.ResetHoldings(ctx, subjectID); err != nil {
		t.Fatalf("ResetHoldings failed: %v", err)
	}
	pf, err = svc.GetPortfolio(ctx, subjectID)
	if err != nil || len(pf.Holdings) != 0 || pf.TotalMarketValue != 0 {
		t.Fatalf("expected empty portfolio after reset, got %+v (err=%v)", pf, err)
	}
}
