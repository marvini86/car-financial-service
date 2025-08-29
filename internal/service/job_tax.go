package service

import (
	"context"
	"errors"
	"fmt"
	"github.com/marvini86/car-financial-service/internal/dto"
	"github.com/marvini86/car-financial-service/internal/entity"
	"github.com/marvini86/car-financial-service/internal/repository"
	"gorm.io/gorm"
)

type JobTaxService interface {
	ProcessOrderTax(ctx context.Context, taxRequest dto.JobTaxRequestDto) (*dto.JobTaxResponseDto, error)
}

type jobTaxService struct {
	batchRepository repository.BaseRepository[entity.BatchProcessing]
	uow             repository.UnitOfWork
}

func NewJobTaxService(batchRepository repository.BaseRepository[entity.BatchProcessing], uow *repository.UnitOfWork) JobTaxService {
	return &jobTaxService{
		batchRepository: batchRepository,
		uow:             *uow,
	}
}

func (s *jobTaxService) ProcessOrderTax(ctx context.Context, taxRequest dto.JobTaxRequestDto) (*dto.JobTaxResponseDto, error) {
	var batchEntity entity.BatchProcessing
	var batchOrderEntity entity.BatchProcessingOrder
	var taxEntity entity.Tax

	err := s.uow.Do(ctx, func(tx *gorm.DB) error {
		batchRepository := repository.NewBatchRepository(tx)
		batchOrderRepository := repository.NewBaseRepository[entity.BatchProcessingOrder](tx)
		taxRepository := repository.NewBaseRepository[entity.Tax](tx)

		// Lookup or create batch entity
		var err error
		batchEntity, err = batchRepository.GetBatchProcessingByTransactionId(ctx, taxRequest.TransactionId)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			batchEntity = entity.BatchProcessing{
				TransactionID: taxRequest.TransactionId,
				Status:        "PENDING",
			}
			if err = batchRepository.Create(ctx, &batchEntity); err != nil {
				return fmt.Errorf("failed to create batch: %w", err)
			}
		} else if err != nil {
			return fmt.Errorf("failed to get batch: %w", err)
		}

		// Get tax value
		const taxId = 1
		taxEntity, err = taxRepository.GetByID(ctx, taxId)
		if err != nil {
			return fmt.Errorf("failed to get tax: %w", err)
		}

		// Create batch order record
		batchOrderEntity = entity.BatchProcessingOrder{
			BatchProcessingID: batchEntity.ID,
			CodeIntegration:   taxRequest.CodeIntegration,
		}

		if err = batchOrderRepository.Create(ctx, &batchOrderEntity); err != nil {
			return fmt.Errorf("failed to create batch order: %w", err)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	taxResponse := &dto.JobTaxResponseDto{
		CodeIntegration: taxRequest.CodeIntegration,
		TransactionId:   taxRequest.TransactionId,
		Tax:             taxRequest.TotalValue * taxEntity.Value,
	}

	return taxResponse, nil
}
