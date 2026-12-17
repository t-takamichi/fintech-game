package domain

import (
	"time"

	"github.com/google/uuid"
)

type StockSnapshot struct {
	Code         string `json:"code"`
	Name         string `json:"name"`
	Category     string `json:"category"`
	CurrentPrice int64  `json:"current_price"`
}

type PendingOrderSummary struct {
	StockCode string `json:"stock_code"`
	NetDemand int64  `json:"net_demand"`
	BuyQty    int64  `json:"buy_qty"`
	SellQty   int64  `json:"sell_qty"`
}

type AIStockDecision struct {
	StockCode     string `json:"stock_code"`
	Action        string `json:"action"`         // BUY, SELL, HOLD
	WhaleOrderQty int64  `json:"whale_order_qty"` // positive for buy, negative for sell, 0 for hold
	Reason        string `json:"reason"`          // ~15 chars for passbook/history
}

type AIScenarioResult struct {
	NewsSummary string            `json:"news_summary"`
	BoardHint   string            `json:"board_hint"`
	Decisions   []AIStockDecision `json:"decisions"`
	UsedAI      bool              `json:"used_ai"`
}

type PriceUpdateItem struct {
	StockCode string `json:"stock_code"`
	NewPrice  int64  `json:"new_price"`
	Reason    string `json:"reason"`
	Cycle     int    `json:"cycle"`
}

type BatchExecutionResult struct {
	BatchID           uuid.UUID         `json:"batch_id"`
	Cycle             int               `json:"cycle"`
	NewsSummary       string            `json:"news_summary"`
	UsedAI            bool              `json:"used_ai"`
	Decisions         []AIStockDecision `json:"decisions"`
	PriceUpdates      []PriceUpdateItem `json:"price_updates"`
	LiquidationRan    bool              `json:"liquidation_ran"`
	InterestApplied   bool              `json:"interest_applied"`
	AccountsAdvanced  bool              `json:"accounts_advanced"`
	CreatedAt         time.Time         `json:"created_at"`
}

type BoardPostView struct {
	ID         uuid.UUID `json:"id"`
	AuthorName string    `json:"author_name"`
	AuthorType string    `json:"author_type"`
	StockCode  string    `json:"stock_code"`
	Content    string    `json:"content"`
	Cycle      int       `json:"cycle"`
	CreatedAt  time.Time `json:"created_at"`
}
