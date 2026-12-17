package entity

import (
	"time"

	"github.com/google/uuid"
)

type EconomyBatchLog struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;column:id"`
	Cycle       int       `gorm:"not null;column:cycle"`
	NewsSummary string    `gorm:"type:text;not null;column:news_summary"`
	DetailsJSON string    `gorm:"type:text;not null;column:details_json"`
	UsedAI      bool      `gorm:"not null;default:false;column:used_ai"`
	CreatedAt   time.Time `gorm:"column:created_at"`
}

func (EconomyBatchLog) TableName() string {
	return "economy_batch_logs"
}

type BoardPost struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;column:id"`
	AuthorName string    `gorm:"type:text;not null;column:author_name"`
	AuthorType string    `gorm:"type:text;not null;column:author_type"` // PLAYER, AI_WHALE, AI_NEWS
	StockCode  string    `gorm:"type:text;column:stock_code"`
	Content    string    `gorm:"type:text;not null;column:content"`
	Cycle      int       `gorm:"not null;default:0;column:cycle"`
	CreatedAt  time.Time `gorm:"column:created_at"`
}

func (BoardPost) TableName() string {
	return "board_posts"
}
