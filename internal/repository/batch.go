package repository

import (
	"context"
	"github.com/marvini86/car-financial-service/internal/db"
	"github.com/marvini86/car-financial-service/internal/entity"
	"gorm.io/gorm"
)

type BatchRepository interface {
	BaseRepository[entity.BatchProcessing]
	GetBatchProcessingByTransactionId(ctx context.Context, transactionId string) (entity.BatchProcessing, error)
}

type batchRepository struct {
	db *gorm.DB
	BaseRepository[entity.BatchProcessing]
}

func NewBatchRepository(dbArg ...*gorm.DB) BatchRepository {
	var usedDB *gorm.DB
	if len(dbArg) > 0 && dbArg[0] != nil {
		usedDB = dbArg[0]
	} else {
		usedDB = db.GetDB()
	}

	return &batchRepository{
		BaseRepository: NewBaseRepository[entity.BatchProcessing](usedDB),
		db:             usedDB,
	}
}

func (r *batchRepository) GetBatchProcessingByTransactionId(ctx context.Context, transactionId string) (entity.BatchProcessing, error) {
	var batchEntity entity.BatchProcessing
	err := r.db.WithContext(ctx).Where("transaction_id = ?", transactionId).
		First(&batchEntity).Error
	return batchEntity, err
}
