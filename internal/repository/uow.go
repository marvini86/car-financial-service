package repository

import (
	"context"
	"github.com/marvini86/car-financial-service/internal/db"

	"gorm.io/gorm"
)

type UnitOfWork struct{}

// Constructor
func NewUnitOfWork() *UnitOfWork {
	return &UnitOfWork{}
}

// Do starts a transaction and gives the service a transactional *gorm.DB to pass to repositories.
func (u *UnitOfWork) Do(ctx context.Context, fn func(tx *gorm.DB) error) error {
	return db.GetDB().WithContext(ctx).Transaction(fn)
}
