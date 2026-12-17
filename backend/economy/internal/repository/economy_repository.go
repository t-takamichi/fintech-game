package repository

import (
	"context"

	"github/t-takamichi/fintech-game/backend/economy/internal/entity"

	"gorm.io/gorm"
)

type EconomyRepository interface {
	CreateBatchLog(ctx context.Context, log *entity.EconomyBatchLog) error
	GetLatestBatchLog(ctx context.Context) (*entity.EconomyBatchLog, error)
	ListBatchLogs(ctx context.Context, limit int) ([]entity.EconomyBatchLog, error)

	CreateBoardPost(ctx context.Context, post *entity.BoardPost) error
	ListBoardPosts(ctx context.Context, limit int) ([]entity.BoardPost, error)
}

type economyRepository struct {
	db *gorm.DB
}

func NewEconomyRepository(db *gorm.DB) EconomyRepository {
	return &economyRepository{db: db}
}

func (r *economyRepository) CreateBatchLog(ctx context.Context, log *entity.EconomyBatchLog) error {
	return r.db.WithContext(ctx).Create(log).Error
}

func (r *economyRepository) GetLatestBatchLog(ctx context.Context) (*entity.EconomyBatchLog, error) {
	var log entity.EconomyBatchLog
	if err := r.db.WithContext(ctx).Order("cycle DESC, created_at DESC").First(&log).Error; err != nil {
		return nil, err
	}
	return &log, nil
}

func (r *economyRepository) ListBatchLogs(ctx context.Context, limit int) ([]entity.EconomyBatchLog, error) {
	if limit <= 0 {
		limit = 20
	}
	var logs []entity.EconomyBatchLog
	if err := r.db.WithContext(ctx).Order("cycle DESC, created_at DESC").Limit(limit).Find(&logs).Error; err != nil {
		return nil, err
	}
	return logs, nil
}

func (r *economyRepository) CreateBoardPost(ctx context.Context, post *entity.BoardPost) error {
	return r.db.WithContext(ctx).Create(post).Error
}

func (r *economyRepository) ListBoardPosts(ctx context.Context, limit int) ([]entity.BoardPost, error) {
	if limit <= 0 {
		limit = 50
	}
	var posts []entity.BoardPost
	if err := r.db.WithContext(ctx).Order("created_at DESC").Limit(limit).Find(&posts).Error; err != nil {
		return nil, err
	}
	return posts, nil
}
