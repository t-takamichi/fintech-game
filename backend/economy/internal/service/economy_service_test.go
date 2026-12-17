package service

import (
	"context"
	"testing"

	"github/t-takamichi/fintech-game/backend/economy/internal/ai"
	"github/t-takamichi/fintech-game/backend/economy/internal/db"
	"github/t-takamichi/fintech-game/backend/economy/internal/domain"
	"github/t-takamichi/fintech-game/backend/economy/internal/repository"
)

type mockStockClient struct {
	stocks      []domain.StockSnapshot
	pending     []domain.PendingOrderSummary
	updated     []domain.PriceUpdateItem
	liquidated  bool
}

func (m *mockStockClient) ListStocks(ctx context.Context) ([]domain.StockSnapshot, error) {
	return m.stocks, nil
}

func (m *mockStockClient) ConsumePendingOrders(ctx context.Context) ([]domain.PendingOrderSummary, error) {
	return m.pending, nil
}

func (m *mockStockClient) UpdatePrices(ctx context.Context, items []domain.PriceUpdateItem) error {
	m.updated = items
	for _, item := range items {
		for i := range m.stocks {
			if m.stocks[i].Code == item.StockCode {
				m.stocks[i].CurrentPrice = item.NewPrice
			}
		}
	}
	return nil
}

func (m *mockStockClient) LiquidateAll(ctx context.Context) error {
	m.liquidated = true
	return nil
}

type mockBankClient struct {
	interestCount int
	turnCount     int
}

func (m *mockBankClient) ApplyInterestBatch(ctx context.Context) error {
	m.interestCount++
	return nil
}

func (m *mockBankClient) AdvanceTurnBatch(ctx context.Context) error {
	m.turnCount++
	return nil
}

type mockAccountClient struct {
	syncCount int
}

func (m *mockAccountClient) SyncAllActiveCycles(ctx context.Context) error {
	m.syncCount++
	return nil
}

func TestEconomyService_RunBatchNewsAndBoard(t *testing.T) {
	gdb, err := db.InitDBFromEnv()
	if err != nil {
		t.Fatalf("failed to connect DB: %v", err)
	}
	if err := gdb.Exec("TRUNCATE TABLE economy_batch_logs, board_posts CASCADE").Error; err != nil {
		t.Fatalf("failed to truncate tables: %v", err)
	}

	repo := repository.NewEconomyRepository(gdb)
	analyzer := ai.NewTrendAnalyzer("", "") // fallback mode
	stockCli := &mockStockClient{
		stocks: []domain.StockSnapshot{
			{Code: "SWEETS", Name: "お菓子", Category: "お菓子", CurrentPrice: 1000},
			{Code: "GAME", Name: "ゲーム", Category: "ゲーム", CurrentPrice: 2500},
		},
		pending: []domain.PendingOrderSummary{
			{StockCode: "SWEETS", NetDemand: 100, BuyQty: 100},
		},
	}
	bankCli := &mockBankClient{}
	accountCli := &mockAccountClient{}

	svc := NewEconomyService(repo, analyzer, stockCli, bankCli, accountCli)
	ctx := context.Background()

	// Cycle 1: no liquidation yet
	res1, err := svc.RunBatch(ctx, false)
	if err != nil {
		t.Fatalf("RunBatch 1 failed: %v", err)
	}
	if res1.Cycle != 1 || res1.LiquidationRan || !res1.InterestApplied || !res1.AccountsAdvanced {
		t.Fatalf("unexpected cycle 1 result: %+v", res1)
	}
	if len(stockCli.updated) != 2 {
		t.Fatalf("expected 2 price updates, got %d", len(stockCli.updated))
	}

	// Cycle 2: triggers liquidation automatically
	res2, err := svc.RunBatch(ctx, false)
	if err != nil {
		t.Fatalf("RunBatch 2 failed: %v", err)
	}
	if res2.Cycle != 2 || !res2.LiquidationRan || !stockCli.liquidated {
		t.Fatalf("expected cycle 2 to run liquidation, got %+v", res2)
	}

	// News list
	news, err := svc.ListNews(ctx, 10)
	if err != nil || len(news) != 2 {
		t.Fatalf("expected 2 news items, got %d (err=%v)", len(news), err)
	}

	// Board: AI whale should have posted 2 hints + player post
	if _, err := svc.CreateBoardPost(ctx, "たろう", "SWEETS", "お菓子株が上がりそう！"); err != nil {
		t.Fatalf("CreateBoardPost failed: %v", err)
	}
	posts, err := svc.ListBoardPosts(ctx, 10)
	if err != nil || len(posts) != 3 {
		t.Fatalf("expected 3 board posts, got %d (err=%v)", len(posts), err)
	}
}
