package service

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"time"

	"github/t-takamichi/fintech-game/backend/economy/internal/ai"
	"github/t-takamichi/fintech-game/backend/economy/internal/client"
	"github/t-takamichi/fintech-game/backend/economy/internal/domain"
	"github/t-takamichi/fintech-game/backend/economy/internal/entity"
	"github/t-takamichi/fintech-game/backend/economy/internal/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var ErrInvalidInput = errors.New("invalid input")

type EconomyService interface {
	RunBatch(ctx context.Context, forceLiquidate bool) (*domain.BatchExecutionResult, error)
	ListNews(ctx context.Context, limit int) ([]domain.BatchExecutionResult, error)
	ListBoardPosts(ctx context.Context, limit int) ([]domain.BoardPostView, error)
	CreateBoardPost(ctx context.Context, authorName, stockCode, content string) (*domain.BoardPostView, error)
}

type economyService struct {
	repo          repository.EconomyRepository
	analyzer      ai.TrendAnalyzer
	stockClient   client.StockClient
	bankClient    client.BankClient
	accountClient client.AccountClient
}

func NewEconomyService(
	repo repository.EconomyRepository,
	analyzer ai.TrendAnalyzer,
	stockClient client.StockClient,
	bankClient client.BankClient,
	accountClient client.AccountClient,
) EconomyService {
	return &economyService{
		repo:          repo,
		analyzer:      analyzer,
		stockClient:   stockClient,
		bankClient:    bankClient,
		accountClient: accountClient,
	}
}

func (s *economyService) RunBatch(ctx context.Context, forceLiquidate bool) (*domain.BatchExecutionResult, error) {
	nextCycle := 1
	if latest, err := s.repo.GetLatestBatchLog(ctx); err == nil && latest != nil {
		nextCycle = latest.Cycle + 1
	} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	stocks, err := s.stockClient.ListStocks(ctx)
	if err != nil {
		return nil, err
	}

	pending, err := s.stockClient.ConsumePendingOrders(ctx)
	if err != nil {
		return nil, err
	}
	userDemandByCode := make(map[string]int64, len(pending))
	for _, p := range pending {
		userDemandByCode[p.StockCode] = p.NetDemand
	}

	scenario, err := s.analyzer.AnalyzeAndDecide(ctx, nextCycle, stocks)
	if err != nil {
		return nil, err
	}

	decisionByCode := make(map[string]domain.AIStockDecision, len(scenario.Decisions))
	for _, d := range scenario.Decisions {
		decisionByCode[d.StockCode] = d
	}

	priceUpdates := make([]domain.PriceUpdateItem, 0, len(stocks))
	for _, st := range stocks {
		dec, ok := decisionByCode[st.Code]
		if !ok {
			dec = domain.AIStockDecision{
				StockCode:     st.Code,
				Action:        "HOLD",
				WhaleOrderQty: 0,
				Reason:        "市場の様子見",
			}
		}
		userNet := userDemandByCode[st.Code]
		newPrice := calculateNewPrice(st.CurrentPrice, dec.WhaleOrderQty, userNet)
		priceUpdates = append(priceUpdates, domain.PriceUpdateItem{
			StockCode: st.Code,
			NewPrice:  newPrice,
			Reason:    truncateRunes(dec.Reason, 15),
			Cycle:     nextCycle,
		})
	}

	if err := s.stockClient.UpdatePrices(ctx, priceUpdates); err != nil {
		return nil, err
	}

	interestApplied := false
	if err := s.bankClient.ApplyInterestBatch(ctx); err == nil {
		interestApplied = true
	}
	_ = s.bankClient.AdvanceTurnBatch(ctx)

	accountsAdvanced := false
	if err := s.accountClient.SyncAllActiveCycles(ctx); err == nil {
		accountsAdvanced = true
	}

	liquidationRan := false
	if forceLiquidate || (nextCycle%2 == 0) {
		if err := s.stockClient.LiquidateAll(ctx); err == nil {
			liquidationRan = true
		}
	}

	now := time.Now()
	result := &domain.BatchExecutionResult{
		BatchID:          uuid.New(),
		Cycle:            nextCycle,
		NewsSummary:      scenario.NewsSummary,
		UsedAI:           scenario.UsedAI,
		Decisions:        scenario.Decisions,
		PriceUpdates:     priceUpdates,
		LiquidationRan:   liquidationRan,
		InterestApplied:  interestApplied,
		AccountsAdvanced: accountsAdvanced,
		CreatedAt:        now,
	}

	rawDetails, _ := json.Marshal(result)
	logEntry := &entity.EconomyBatchLog{
		ID:          result.BatchID,
		Cycle:       nextCycle,
		NewsSummary: scenario.NewsSummary,
		DetailsJSON: string(rawDetails),
		UsedAI:      scenario.UsedAI,
		CreatedAt:   now,
	}
	if err := s.repo.CreateBatchLog(ctx, logEntry); err != nil {
		return nil, err
	}

	if scenario.BoardHint != "" {
		_ = s.repo.CreateBoardPost(ctx, &entity.BoardPost{
			ID:         uuid.New(),
			AuthorName: "AIクジラ",
			AuthorType: "AI_WHALE",
			Content:    scenario.BoardHint,
			Cycle:      nextCycle,
			CreatedAt:  now,
		})
	}

	return result, nil
}

func (s *economyService) ListNews(ctx context.Context, limit int) ([]domain.BatchExecutionResult, error) {
	logs, err := s.repo.ListBatchLogs(ctx, limit)
	if err != nil {
		return nil, err
	}
	results := make([]domain.BatchExecutionResult, 0, len(logs))
	for _, l := range logs {
		var r domain.BatchExecutionResult
		if err := json.Unmarshal([]byte(l.DetailsJSON), &r); err == nil {
			results = append(results, r)
		}
	}
	return results, nil
}

func (s *economyService) ListBoardPosts(ctx context.Context, limit int) ([]domain.BoardPostView, error) {
	posts, err := s.repo.ListBoardPosts(ctx, limit)
	if err != nil {
		return nil, err
	}
	views := make([]domain.BoardPostView, 0, len(posts))
	for _, p := range posts {
		views = append(views, domain.BoardPostView{
			ID:         p.ID,
			AuthorName: p.AuthorName,
			AuthorType: p.AuthorType,
			StockCode:  p.StockCode,
			Content:    p.Content,
			Cycle:      p.Cycle,
			CreatedAt:  p.CreatedAt,
		})
	}
	return views, nil
}

func (s *economyService) CreateBoardPost(ctx context.Context, authorName, stockCode, content string) (*domain.BoardPostView, error) {
	authorName = strings.TrimSpace(authorName)
	content = strings.TrimSpace(content)
	if authorName == "" || content == "" {
		return nil, ErrInvalidInput
	}

	cycle := 0
	if latest, err := s.repo.GetLatestBatchLog(ctx); err == nil && latest != nil {
		cycle = latest.Cycle
	}

	post := &entity.BoardPost{
		ID:         uuid.New(),
		AuthorName: authorName,
		AuthorType: "PLAYER",
		StockCode:  strings.TrimSpace(stockCode),
		Content:    content,
		Cycle:      cycle,
		CreatedAt:  time.Now(),
	}
	if err := s.repo.CreateBoardPost(ctx, post); err != nil {
		return nil, err
	}

	return &domain.BoardPostView{
		ID:         post.ID,
		AuthorName: post.AuthorName,
		AuthorType: post.AuthorType,
		StockCode:  post.StockCode,
		Content:    post.Content,
		Cycle:      post.Cycle,
		CreatedAt:  post.CreatedAt,
	}, nil
}

func calculateNewPrice(currentPrice, whaleQty, userNetDemand int64) int64 {
	combinedDemand := float64(whaleQty) + float64(userNetDemand)*0.5
	pctChange := combinedDemand / 1000.0
	if pctChange > 0.50 {
		pctChange = 0.50
	} else if pctChange < -0.35 {
		pctChange = -0.35
	}
	raw := int64(math.Round(float64(currentPrice) * (1.0 + pctChange)))
	if raw < 100 {
		return 100
	}
	return raw
}

func truncateRunes(s string, maxLen int) string {
	r := []rune(s)
	if len(r) <= maxLen {
		return s
	}
	return string(r[:maxLen])
}
