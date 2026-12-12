package model

import "time"

// The explicit SQL migration owns the schema; this model only maps persistence.
type Item struct {
	ID          string `gorm:"primaryKey"`
	Name        string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
