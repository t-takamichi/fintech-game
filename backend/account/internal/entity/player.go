package entity

import (
	"time"

	"github.com/google/uuid"
)

type Player struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;column:id"`
	SubjectID    string    `gorm:"type:text;uniqueIndex;not null;column:subject_id"`
	Username     string    `gorm:"type:text;uniqueIndex;not null;column:username"`
	PasswordHash string    `gorm:"type:text;not null;column:password_hash"`
	DisplayName  string    `gorm:"type:text;not null;column:display_name"`
	GameCycle    int       `gorm:"not null;default:0;column:game_cycle"`
	GameStatus   string    `gorm:"type:text;not null;default:'ACTIVE';column:game_status"`
	Attempt      int       `gorm:"not null;default:1;column:attempt"`
	BestNetAsset *int64    `gorm:"column:best_net_asset"`
	CreatedAt    time.Time `gorm:"column:created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`
}

func (Player) TableName() string {
	return "players"
}
