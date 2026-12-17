package domain

import (
	"time"

	"github.com/google/uuid"
)

type StockView struct {
	ID            uuid.UUID `json:"id"`
	Code          string    `json:"code"`
	Name          string    `json:"name"`
	Category      string    `json:"category"`
	Description   string    `json:"description"`
	BasePrice     int64     `json:"base_price"`
	CurrentPrice  int64     `json:"current_price"`
	PreviousPrice int64     `json:"previous_price"`
	PriceChange   int64     `json:"price_change"`
	CityLevel     int       `json:"city_level"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type PriceHistoryItem struct {
	Cycle     int       `json:"cycle"`
	Price     int64     `json:"price"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
}

type StockDetail struct {
	Stock   StockView          `json:"stock"`
	History []PriceHistoryItem `json:"history"`
}

type HoldingItem struct {
	StockCode     string `json:"stock_code"`
	StockName     string `json:"stock_name"`
	Category      string `json:"category"`
	Quantity      int64  `json:"quantity"`
	AvgCost       int64  `json:"avg_cost"`
	CurrentPrice  int64  `json:"current_price"`
	MarketValue   int64  `json:"market_value"`
	UnrealizedPnL int64  `json:"unrealized_pnl"`
}

type Portfolio struct {
	SubjectID        string        `json:"subject_id"`
	Holdings         []HoldingItem `json:"holdings"`
	TotalMarketValue int64         `json:"total_market_value"`
	TotalCost        int64         `json:"total_cost"`
	TotalPnL         int64         `json:"total_pnl"`
}

type TradeResult struct {
	OrderID     uuid.UUID `json:"order_id"`
	SubjectID   string    `json:"subject_id"`
	StockCode   string    `json:"stock_code"`
	Side        string    `json:"side"`
	Quantity    int64     `json:"quantity"`
	Price       int64     `json:"price"`
	TotalAmount int64     `json:"total_amount"`
	BankBalance int64     `json:"bank_balance"`
}

type PendingOrderSummary struct {
	StockCode string `json:"stock_code"`
	NetDemand int64  `json:"net_demand"` // sum(BUY) - sum(SELL)
	BuyQty    int64  `json:"buy_qty"`
	SellQty   int64  `json:"sell_qty"`
}

type PriceUpdateItem struct {
	StockCode string `json:"stock_code"`
	NewPrice  int64  `json:"new_price"`
	Reason    string `json:"reason"`
	Cycle     int    `json:"cycle"`
}

type LiquidationResult struct {
	SubjectID        string `json:"subject_id"`
	SoldCount        int    `json:"sold_count"`
	TotalProceeds    int64  `json:"total_proceeds"`
	RepaidAmount     int64  `json:"repaid_amount"`
	FinalBankBalance int64  `json:"final_bank_balance"`
	FinalCreditScore int    `json:"final_credit_score"`
	IsFrozen         bool   `json:"is_frozen"`
}
