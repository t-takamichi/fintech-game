package repository

import (
	"context"

	"github/t-takamichi/fintech-game/backend/stock/internal/entity"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type StockRepository interface {
	ListStocks(ctx context.Context) ([]entity.Stock, error)
	GetStockByCode(ctx context.Context, code string) (*entity.Stock, error)
	GetPriceHistory(ctx context.Context, stockID uuid.UUID) ([]entity.StockPriceHistory, error)
	UpdateStockPriceTx(ctx context.Context, tx *gorm.DB, stock *entity.Stock, history *entity.StockPriceHistory) error

	GetHoldingForUpdateTx(ctx context.Context, tx *gorm.DB, subjectID string, stockID uuid.UUID) (*entity.StockHolding, error)
	ListHoldingsBySubjectID(ctx context.Context, subjectID string) ([]entity.StockHolding, error)
	ListAllNonZeroHoldingSubjects(ctx context.Context) ([]string, error)
	UpsertHoldingTx(ctx context.Context, tx *gorm.DB, holding *entity.StockHolding) error

	GetOrderByIdempotencyKeyTx(ctx context.Context, tx *gorm.DB, key uuid.UUID) (*entity.StockOrder, error)
	CreateOrderTx(ctx context.Context, tx *gorm.DB, order *entity.StockOrder) error
	ConsumePendingOrdersTx(ctx context.Context, tx *gorm.DB) ([]entity.StockOrder, error)
}

type stockRepository struct {
	db *gorm.DB
}

func NewStockRepository(db *gorm.DB) StockRepository {
	return &stockRepository{db: db}
}

func (r *stockRepository) ListStocks(ctx context.Context) ([]entity.Stock, error) {
	var stocks []entity.Stock
	if err := r.db.WithContext(ctx).Order("code ASC").Find(&stocks).Error; err != nil {
		return nil, err
	}
	return stocks, nil
}

func (r *stockRepository) GetStockByCode(ctx context.Context, code string) (*entity.Stock, error) {
	var stock entity.Stock
	if err := r.db.WithContext(ctx).Where("code = ?", code).First(&stock).Error; err != nil {
		return nil, err
	}
	return &stock, nil
}

func (r *stockRepository) GetPriceHistory(ctx context.Context, stockID uuid.UUID) ([]entity.StockPriceHistory, error) {
	var list []entity.StockPriceHistory
	if err := r.db.WithContext(ctx).Where("stock_id = ?", stockID).Order("cycle ASC, id ASC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *stockRepository) UpdateStockPriceTx(ctx context.Context, tx *gorm.DB, stock *entity.Stock, history *entity.StockPriceHistory) error {
	if err := tx.WithContext(ctx).Save(stock).Error; err != nil {
		return err
	}
	if history != nil {
		if err := tx.WithContext(ctx).Create(history).Error; err != nil {
			return err
		}
	}
	return nil
}

func (r *stockRepository) GetHoldingForUpdateTx(ctx context.Context, tx *gorm.DB, subjectID string, stockID uuid.UUID) (*entity.StockHolding, error) {
	var h entity.StockHolding
	err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("subject_id = ? AND stock_id = ?", subjectID, stockID).
		First(&h).Error
	if err != nil {
		return nil, err
	}
	return &h, nil
}

func (r *stockRepository) ListHoldingsBySubjectID(ctx context.Context, subjectID string) ([]entity.StockHolding, error) {
	var list []entity.StockHolding
	if err := r.db.WithContext(ctx).Where("subject_id = ? AND quantity > 0", subjectID).Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *stockRepository) ListAllNonZeroHoldingSubjects(ctx context.Context) ([]string, error) {
	var subjects []string
	if err := r.db.WithContext(ctx).Model(&entity.StockHolding{}).
		Where("quantity > 0").
		Distinct("subject_id").
		Pluck("subject_id", &subjects).Error; err != nil {
		return nil, err
	}
	return subjects, nil
}

func (r *stockRepository) UpsertHoldingTx(ctx context.Context, tx *gorm.DB, holding *entity.StockHolding) error {
	return tx.WithContext(ctx).Save(holding).Error
}

func (r *stockRepository) GetOrderByIdempotencyKeyTx(ctx context.Context, tx *gorm.DB, key uuid.UUID) (*entity.StockOrder, error) {
	var o entity.StockOrder
	if err := tx.WithContext(ctx).Where("idempotency_key = ?", key).First(&o).Error; err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *stockRepository) CreateOrderTx(ctx context.Context, tx *gorm.DB, order *entity.StockOrder) error {
	return tx.WithContext(ctx).Create(order).Error
}

func (r *stockRepository) ConsumePendingOrdersTx(ctx context.Context, tx *gorm.DB) ([]entity.StockOrder, error) {
	var orders []entity.StockOrder
	if err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("settled_in_batch = ?", false).
		Find(&orders).Error; err != nil {
		return nil, err
	}
	if len(orders) > 0 {
		ids := make([]uuid.UUID, 0, len(orders))
		for _, o := range orders {
			ids = append(ids, o.ID)
		}
		if err := tx.WithContext(ctx).Model(&entity.StockOrder{}).
			Where("id IN ?", ids).
			Update("settled_in_batch", true).Error; err != nil {
			return nil, err
		}
	}
	return orders, nil
}
