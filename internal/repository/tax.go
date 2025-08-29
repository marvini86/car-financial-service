package repository

import (
	"github.com/marvini86/car-financial-service/internal/db"
	"github.com/marvini86/car-financial-service/internal/entity"
)

type TaxRepository interface {
}

type taxRepository struct {
	baseRepository[entity.Tax]
}

func NewTaxRepository() TaxRepository {
	return &taxRepository{baseRepository[entity.Tax]{db: db.GetDB()}}
}
