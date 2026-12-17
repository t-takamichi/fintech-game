package repository

import (
	"context"

	"github/t-takamichi/fintech-game/backend/account/internal/entity"

	"gorm.io/gorm"
)

type PlayerRepository interface {
	Create(ctx context.Context, p *entity.Player) error
	GetByUsername(ctx context.Context, username string) (*entity.Player, error)
	GetBySubjectID(ctx context.Context, subjectID string) (*entity.Player, error)
	Update(ctx context.Context, p *entity.Player) error
	ListActive(ctx context.Context) ([]entity.Player, error)
}

type playerRepository struct {
	db *gorm.DB
}

func NewPlayerRepository(db *gorm.DB) PlayerRepository {
	return &playerRepository{db: db}
}

func (r *playerRepository) Create(ctx context.Context, p *entity.Player) error {
	return r.db.WithContext(ctx).Create(p).Error
}

func (r *playerRepository) GetByUsername(ctx context.Context, username string) (*entity.Player, error) {
	var p entity.Player
	if err := r.db.WithContext(ctx).Where("username = ?", username).First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *playerRepository) GetBySubjectID(ctx context.Context, subjectID string) (*entity.Player, error) {
	var p entity.Player
	if err := r.db.WithContext(ctx).Where("subject_id = ?", subjectID).First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *playerRepository) Update(ctx context.Context, p *entity.Player) error {
	return r.db.WithContext(ctx).Save(p).Error
}

func (r *playerRepository) ListActive(ctx context.Context) ([]entity.Player, error) {
	var players []entity.Player
	if err := r.db.WithContext(ctx).Where("game_status = ?", "ACTIVE").Find(&players).Error; err != nil {
		return nil, err
	}
	return players, nil
}
