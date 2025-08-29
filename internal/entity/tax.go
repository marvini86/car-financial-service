package entity

import "time"

type Tax struct {
	ID        int
	Name      string
	Value     float64
	CreatedAt time.Time
	UpdatedAt time.Time
}
