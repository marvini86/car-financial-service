package entity

import "time"

type BatchProcessing struct {
	ID            int
	TransactionID string
	Status        string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type BatchProcessingOrder struct {
	ID                int
	BatchProcessingID int
	CodeIntegration   string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}
