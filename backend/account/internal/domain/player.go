package domain

import (
	"time"

	"github.com/google/uuid"
)

const (
	GameStatusActive   = "ACTIVE"
	GameStatusSettled  = "SETTLED"
	GameStatusGameOver = "GAME_OVER"
)

type BankAccountStatus struct {
	UserID        uuid.UUID `json:"user_id"`
	Balance       int64     `json:"balance"`
	LoanPrincipal int64     `json:"loan_principal"`
	NetAsset      int64     `json:"net_asset"`
	IsDebt        bool      `json:"is_debt"`
	IsFrozen      bool      `json:"is_frozen"`
	CurrentTurn   int       `json:"current_turn"`
	CreditScore   int       `json:"credit_score"`
}

type PlayerProfile struct {
	ID           uuid.UUID          `json:"id"`
	SubjectID    string             `json:"subject_id"`
	Username     string             `json:"username"`
	DisplayName  string             `json:"display_name"`
	GameCycle    int                `json:"game_cycle"`
	GameStatus   string             `json:"game_status"`
	Attempt      int                `json:"attempt"`
	BestNetAsset *int64             `json:"best_net_asset"`
	CreatedAt    time.Time          `json:"created_at"`
	BankStatus   *BankAccountStatus `json:"bank_status,omitempty"`
}

type AuthResponse struct {
	Player PlayerProfile `json:"player"`
	Token  string        `json:"token"`
}
