package repository

import (
	"context"
	"github.com/marvini86/car-financial-service/internal/db"

	"gorm.io/gorm"
)

// BaseRepository defines common data access methods for entity T.
type BaseRepository[T any] interface {
	GetAll(ctx context.Context) ([]T, error)
	GetByID(ctx context.Context, id int) (T, error)
	Create(ctx context.Context, entity *T) error
	Update(ctx context.Context, entity *T) error
	Delete(ctx context.Context, id int) error
}

// baseRepository is the concrete implementation of BaseRepository.
type baseRepository[T any] struct {
	db *gorm.DB
}

// NewBaseRepository creates a new instance of a generic base repository.
func NewBaseRepository[T any](customDB ...*gorm.DB) BaseRepository[T] {
	var gormDB *gorm.DB
	if len(customDB) > 0 && customDB[0] != nil {
		gormDB = customDB[0]
	} else {
		gormDB = db.GetDB()
	}
	return &baseRepository[T]{db: gormDB}
}

func (r *baseRepository[T]) GetAll(ctx context.Context) ([]T, error) {
	var entities []T
	if err := r.db.WithContext(ctx).Find(&entities).Error; err != nil {
		return nil, err
	}
	return entities, nil
}

func (r *baseRepository[T]) GetByID(ctx context.Context, id int) (T, error) {
	var entity T
	if err := r.db.WithContext(ctx).First(&entity, id).Error; err != nil {
		return entity, err
	}
	return entity, nil
}

func (r *baseRepository[T]) Create(ctx context.Context, entity *T) error {
	return r.db.WithContext(ctx).Create(entity).Error
}

func (r *baseRepository[T]) Update(ctx context.Context, entity *T) error {
	return r.db.WithContext(ctx).Save(entity).Error
}

func (r *baseRepository[T]) Delete(ctx context.Context, id int) error {
	var entity T
	return r.db.WithContext(ctx).Delete(&entity, id).Error
}
