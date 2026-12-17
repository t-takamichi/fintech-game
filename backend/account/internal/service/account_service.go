package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github/t-takamichi/fintech-game/backend/account/internal/client"
	"github/t-takamichi/fintech-game/backend/account/internal/domain"
	"github/t-takamichi/fintech-game/backend/account/internal/entity"
	"github/t-takamichi/fintech-game/backend/account/internal/repository"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const restartCreditScore = 3 // 新規登録時と同じ初期スコア

var (
	ErrInvalidInput    = errors.New("invalid input")
	ErrAlreadyExists   = errors.New("username already exists")
	ErrUnauthorized    = errors.New("invalid username or password")
	ErrNotFound        = errors.New("player not found")
	ErrAccountFrozen   = errors.New("account is frozen (game over)")
	ErrCycleInProgress = errors.New("current game cycle is not settled yet")
)

type AccountService interface {
	Register(ctx context.Context, username, password, displayName string) (*domain.AuthResponse, error)
	Login(ctx context.Context, username, password string) (*domain.AuthResponse, error)
	GetProfile(ctx context.Context, subjectID string) (*domain.PlayerProfile, error)
	AdvanceCycle(ctx context.Context, subjectID string) (*domain.PlayerProfile, error)
	SyncAllActiveCycles(ctx context.Context) (int, error)
	Replay(ctx context.Context, subjectID string) (*domain.PlayerProfile, error)
}

type accountService struct {
	repo        repository.PlayerRepository
	bankClient  client.BankClient
	stockClient client.StockClient
}

func NewAccountService(repo repository.PlayerRepository, bankClient client.BankClient, stockClient client.StockClient) AccountService {
	return &accountService{
		repo:        repo,
		bankClient:  bankClient,
		stockClient: stockClient,
	}
}

func (s *accountService) Register(ctx context.Context, username, password, displayName string) (*domain.AuthResponse, error) {
	username = strings.TrimSpace(username)
	displayName = strings.TrimSpace(displayName)
	if username == "" || len(password) < 4 {
		return nil, fmt.Errorf("%w: username and password (min 4 chars) are required", ErrInvalidInput)
	}
	if displayName == "" {
		displayName = username
	}

	existing, err := s.repo.GetByUsername(ctx, username)
	if err == nil && existing != nil {
		return nil, ErrAlreadyExists
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	playerID := uuid.New()
	subjectID := "player-" + playerID.String()

	if err := s.bankClient.CreateAccount(ctx, subjectID, 3); err != nil {
		return nil, fmt.Errorf("failed to create bank account: %w", err)
	}
	initKey := uuid.NewSHA1(uuid.NameSpaceOID, []byte(subjectID+"-init-loan")).String()
	if err := s.bankClient.InitializeAccount(ctx, subjectID, initKey); err != nil {
		return nil, fmt.Errorf("failed to initialize bank loan: %w", err)
	}

	player := &entity.Player{
		ID:           playerID,
		SubjectID:    subjectID,
		Username:     username,
		PasswordHash: string(hash),
		DisplayName:  displayName,
		GameCycle:    0,
		GameStatus:   domain.GameStatusActive,
	}
	if err := s.repo.Create(ctx, player); err != nil {
		return nil, err
	}

	bankStatus, _ := s.bankClient.GetAccountStatus(ctx, subjectID)
	return &domain.AuthResponse{
		Player: toProfile(player, bankStatus),
		Token:  subjectID,
	}, nil
}

func (s *accountService) Login(ctx context.Context, username, password string) (*domain.AuthResponse, error) {
	player, err := s.repo.GetByUsername(ctx, strings.TrimSpace(username))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUnauthorized
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(player.PasswordHash), []byte(password)); err != nil {
		return nil, ErrUnauthorized
	}

	bankStatus, err := s.bankClient.GetAccountStatus(ctx, player.SubjectID)
	if err == nil && bankStatus != nil {
		s.syncGameStatus(ctx, player, bankStatus)
	}

	return &domain.AuthResponse{
		Player: toProfile(player, bankStatus),
		Token:  player.SubjectID,
	}, nil
}

func (s *accountService) GetProfile(ctx context.Context, subjectID string) (*domain.PlayerProfile, error) {
	player, err := s.repo.GetBySubjectID(ctx, subjectID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	bankStatus, err := s.bankClient.GetAccountStatus(ctx, player.SubjectID)
	if err == nil && bankStatus != nil {
		s.syncGameStatus(ctx, player, bankStatus)
	}

	profile := toProfile(player, bankStatus)
	return &profile, nil
}

func (s *accountService) AdvanceCycle(ctx context.Context, subjectID string) (*domain.PlayerProfile, error) {
	player, err := s.repo.GetBySubjectID(ctx, subjectID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if player.GameStatus == domain.GameStatusGameOver {
		return nil, ErrAccountFrozen
	}

	if player.GameCycle < 2 {
		player.GameCycle++
	}
	if player.GameCycle >= 2 {
		player.GameStatus = domain.GameStatusSettled
	}

	bankStatus, err := s.bankClient.GetAccountStatus(ctx, player.SubjectID)
	if err == nil && bankStatus != nil && bankStatus.IsFrozen {
		player.GameStatus = domain.GameStatusGameOver
	}

	if err := s.repo.Update(ctx, player); err != nil {
		return nil, err
	}

	profile := toProfile(player, bankStatus)
	return &profile, nil
}

func (s *accountService) SyncAllActiveCycles(ctx context.Context) (int, error) {
	players, err := s.repo.ListActive(ctx)
	if err != nil {
		return 0, err
	}
	updated := 0
	for i := range players {
		if _, err := s.AdvanceCycle(ctx, players[i].SubjectID); err == nil {
			updated++
		}
	}
	return updated, nil
}

func (s *accountService) Replay(ctx context.Context, subjectID string) (*domain.PlayerProfile, error) {
	player, err := s.repo.GetBySubjectID(ctx, subjectID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	bankStatus, err := s.bankClient.GetAccountStatus(ctx, player.SubjectID)
	if err != nil {
		return nil, fmt.Errorf("failed to verify bank status: %w", err)
	}
	gameOver := bankStatus.IsFrozen || bankStatus.CreditScore <= 1
	// 精算前（投資の途中）は次の冒険へ進めない。ゲームオーバーならいつでも再挑戦できる
	if !gameOver && player.GameStatus == domain.GameStatusActive && player.GameCycle < 2 {
		return nil, ErrCycleInProgress
	}

	// 今回の成績を記録して、毎回ローン100万円・信用スコア3の新しい口座で始める
	if player.BestNetAsset == nil || bankStatus.NetAsset > *player.BestNetAsset {
		best := bankStatus.NetAsset
		player.BestNetAsset = &best
	}
	// 保有株が次の冒険に持ち越されないよう、先に破棄する（失敗したら銀行はそのまま）
	if err := s.stockClient.ResetHoldings(ctx, player.SubjectID); err != nil {
		return nil, fmt.Errorf("failed to reset stock holdings: %w", err)
	}
	if err := s.bankClient.RestartAccount(ctx, player.SubjectID, restartCreditScore); err != nil {
		return nil, fmt.Errorf("failed to restart bank account: %w", err)
	}
	player.Attempt = max(1, player.Attempt) + 1
	player.GameCycle = 0
	player.GameStatus = domain.GameStatusActive
	if err := s.repo.Update(ctx, player); err != nil {
		return nil, err
	}

	restarted, err := s.bankClient.GetAccountStatus(ctx, player.SubjectID)
	if err != nil {
		return nil, fmt.Errorf("failed to verify bank status: %w", err)
	}
	profile := toProfile(player, restarted)
	return &profile, nil
}

func (s *accountService) syncGameStatus(ctx context.Context, player *entity.Player, status *domain.BankAccountStatus) {
	if status.IsFrozen && player.GameStatus != domain.GameStatusGameOver {
		player.GameStatus = domain.GameStatusGameOver
		_ = s.repo.Update(ctx, player)
	}
}

func toProfile(p *entity.Player, bankStatus *domain.BankAccountStatus) domain.PlayerProfile {
	return domain.PlayerProfile{
		ID:           p.ID,
		SubjectID:    p.SubjectID,
		Username:     p.Username,
		DisplayName:  p.DisplayName,
		GameCycle:    p.GameCycle,
		GameStatus:   p.GameStatus,
		Attempt:      max(1, p.Attempt),
		BestNetAsset: p.BestNetAsset,
		CreatedAt:    p.CreatedAt,
		BankStatus:   bankStatus,
	}
}
