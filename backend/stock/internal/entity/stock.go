package entity

import (
	"time"

	"github.com/google/uuid"
)

type Stock struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;column:id"`
	Code          string    `gorm:"type:text;uniqueIndex;not null;column:code"`
	Name          string    `gorm:"type:text;not null;column:name"`
	Category      string    `gorm:"type:text;not null;column:category"`
	Description   string    `gorm:"type:text;not null;column:description"`
	BasePrice     int64     `gorm:"not null;column:base_price"`
	CurrentPrice  int64     `gorm:"not null;column:current_price"`
	PreviousPrice int64     `gorm:"not null;column:previous_price"`
	CityLevel     int       `gorm:"not null;default:1;column:city_level"`
	UpdatedAt     time.Time `gorm:"column:updated_at"`
}

func (Stock) TableName() string {
	return "stocks"
}

type StockPriceHistory struct {
	ID        int64     `gorm:"primaryKey;autoIncrement;column:id"`
	StockID   uuid.UUID `gorm:"type:uuid;index;not null;column:stock_id"`
	Cycle     int       `gorm:"not null;column:cycle"`
	Price     int64     `gorm:"not null;column:price"`
	Reason    string    `gorm:"type:text;not null;column:reason"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

func (StockPriceHistory) TableName() string {
	return "stock_price_histories"
}

type StockHolding struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;column:id"`
	SubjectID string    `gorm:"type:text;uniqueIndex:idx_holding_subject_stock;not null;column:subject_id"`
	StockID   uuid.UUID `gorm:"type:uuid;uniqueIndex:idx_holding_subject_stock;not null;column:stock_id"`
	Quantity  int64     `gorm:"not null;default:0;column:quantity"`
	AvgCost   int64     `gorm:"not null;default:0;column:avg_cost"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (StockHolding) TableName() string {
	return "stock_holdings"
}

type StockOrder struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey;column:id"`
	SubjectID      string     `gorm:"type:text;index;not null;column:subject_id"`
	StockID        uuid.UUID  `gorm:"type:uuid;index;not null;column:stock_id"`
	Side           string     `gorm:"type:text;not null;column:side"` // BUY or SELL
	Quantity       int64      `gorm:"not null;column:quantity"`
	Price          int64      `gorm:"not null;column:price"`
	TotalAmount    int64      `gorm:"not null;column:total_amount"`
	SettledInBatch bool       `gorm:"not null;default:false;index;column:settled_in_batch"`
	IdempotencyKey *uuid.UUID `gorm:"type:uuid;uniqueIndex;column:idempotency_key"`
	CreatedAt      time.Time  `gorm:"column:created_at"`
}

func (StockOrder) TableName() string {
	return "stock_orders"
}
