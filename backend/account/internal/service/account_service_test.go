package service

import (
	"context"
	"errors"
	"testing"

	"github/t-takamichi/fintech-game/backend/account/internal/domain"
	"github/t-takamichi/fintech-game/backend/account/internal/entity"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type mockPlayerRepo struct {
	players map[string]*entity.Player
}

func newMockPlayerRepo() *mockPlayerRepo {
	return &mockPlayerRepo{players: make(map[string]*entity.Player)}
}

func (m *mockPlayerRepo) Create(ctx context.Context, p *entity.Player) error {
	m.players[p.SubjectID] = p
	return nil
}

func (m *mockPlayerRepo) GetByUsername(ctx context.Context, username string) (*entity.Player, error) {
	for _, p := range m.players {
		if p.Username == username {
			return p, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockPlayerRepo) GetBySubjectID(ctx context.Context, subjectID string) (*entity.Player, error) {
	p, ok := m.players[subjectID]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	return p, nil
}

func (m *mockPlayerRepo) Update(ctx context.Context, p *entity.Player) error {
	m.players[p.SubjectID] = p
	return nil
}

func (m *mockPlayerRepo) ListActive(ctx context.Context) ([]entity.Player, error) {
	var res []entity.Player
	for _, p := range m.players {
		if p.GameStatus == domain.GameStatusActive {
			res = append(res, *p)
		}
	}
	return res, nil
}

type mockStockClient struct{ resets int }

func (m *mockStockClient) ResetHoldings(ctx context.Context, subjectID string) error {
	m.resets++
	return nil
}

type mockBankClient struct {
	created     bool
	initialized bool
	restarted   bool
	status      *domain.BankAccountStatus
}

func (m *mockBankClient) CreateAccount(ctx context.Context, subjectID string, initialScore int) error {
	m.created = true
	m.status = &domain.BankAccountStatus{
		UserID:      uuid.New(),
		CreditScore: initialScore,
	}
	return nil
}

func (m *mockBankClient) InitializeAccount(ctx context.Context, subjectID string, idempotencyKey string) error {
	m.initialized = true
	if m.status != nil {
		m.status.Balance = 1000000
		m.status.LoanPrincipal = 1000000
	}
	return nil
}

func (m *mockBankClient) RestartAccount(ctx context.Context, subjectID string, initialScore int) error {
	m.restarted = true
	m.status.IsFrozen = false
	m.status.CreditScore = initialScore
	m.status.Balance = 1000000
	m.status.LoanPrincipal = 1000000
	m.status.NetAsset = 0
	return nil
}

func (m *mockBankClient) GetAccountStatus(ctx context.Context, subjectID string) (*domain.BankAccountStatus, error) {
	return m.status, nil
}

func TestAccountService_RegisterLoginCycleAndReplay(t *testing.T) {
	ctx := context.Background()
	repo := newMockPlayerRepo()
	bank := &mockBankClient{}
	stock := &mockStockClient{}
	svc := NewAccountService(repo, bank, stock)

	// 1. Register
	res, err := svc.Register(ctx, "taro", "secret123", "たろう")
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	if !bank.created || !bank.initialized {
		t.Fatalf("expected bank account created and initialized")
	}
	if res.Player.GameCycle != 0 || res.Player.GameStatus != domain.GameStatusActive {
		t.Fatalf("unexpected initial game state: %+v", res.Player)
	}

	// Duplicate username
	if _, err := svc.Register(ctx, "taro", "secret123", "たろう2"); !errors.Is(err, ErrAlreadyExists) {
		t.Fatalf("expected ErrAlreadyExists, got %v", err)
	}

	// 2. Login
	loginRes, err := svc.Login(ctx, "taro", "secret123")
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}
	if loginRes.Player.SubjectID != res.Player.SubjectID {
		t.Fatalf("subject_id mismatch")
	}

	// Wrong password
	if _, err := svc.Login(ctx, "taro", "wrong"); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized, got %v", err)
	}

	// 投資の途中は次の冒険へ進めない
	if _, err := svc.Replay(ctx, res.Player.SubjectID); !errors.Is(err, ErrCycleInProgress) {
		t.Fatalf("expected ErrCycleInProgress mid-game, got %v", err)
	}

	// 3. Advance cycles (0 -> 1 -> 2 SETTLED)
	p1, err := svc.AdvanceCycle(ctx, res.Player.SubjectID)
	if err != nil || p1.GameCycle != 1 || p1.GameStatus != domain.GameStatusActive {
		t.Fatalf("expected cycle 1 ACTIVE, got %+v (err=%v)", p1, err)
	}
	p2, err := svc.AdvanceCycle(ctx, res.Player.SubjectID)
	if err != nil || p2.GameCycle != 2 || p2.GameStatus != domain.GameStatusSettled {
		t.Fatalf("expected cycle 2 SETTLED, got %+v (err=%v)", p2, err)
	}

	// 4. 精算後の次の冒険：信用スコアが上がっていても、毎回ローン100万円・スコア3から始める
	bank.status.CreditScore = 5
	replayed, err := svc.Replay(ctx, res.Player.SubjectID)
	if err != nil || replayed.GameCycle != 0 || replayed.GameStatus != domain.GameStatusActive {
		t.Fatalf("expected replay reset to cycle 0 ACTIVE, got %+v (err=%v)", replayed, err)
	}
	if replayed.Attempt != 2 || replayed.BestNetAsset == nil {
		t.Fatalf("expected attempt 2 with best recorded after clear, got attempt=%d best=%v", replayed.Attempt, replayed.BestNetAsset)
	}

	if !bank.restarted || replayed.BankStatus.CreditScore != 3 || replayed.BankStatus.LoanPrincipal != 1000000 {
		t.Fatalf("expected fresh bank (score 3, loan 1,000,000), got %+v", replayed.BankStatus)
	}
	if stock.resets != 1 {
		t.Fatalf("expected holdings reset once, got %d", stock.resets)
	}
	bank.restarted = false

	// 5. Frozen account can restart: bank is reset, attempt count and best result are recorded
	bank.status.IsFrozen = true
	bank.status.CreditScore = 1
	bank.status.NetAsset = -250000
	restarted, err := svc.Replay(ctx, res.Player.SubjectID)
	if err != nil {
		t.Fatalf("expected restart after game over, got %v", err)
	}
	if !bank.restarted || restarted.GameStatus != domain.GameStatusActive || restarted.GameCycle != 0 {
		t.Fatalf("expected fresh ACTIVE game after restart, got %+v", restarted)
	}
	if restarted.Attempt != 3 || restarted.BestNetAsset == nil || *restarted.BestNetAsset != 0 {
		t.Fatalf("expected attempt 3 with best kept, got attempt=%d best=%v", restarted.Attempt, restarted.BestNetAsset)
	}
	if restarted.BankStatus.IsFrozen || restarted.BankStatus.CreditScore != 3 {
		t.Fatalf("expected unfrozen bank with score 3, got %+v", restarted.BankStatus)
	}
}
