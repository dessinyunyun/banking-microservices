package model

import "time"

// The explicit SQL migration owns the schema; this model only maps persistence.
type Note struct {
	ID        string `gorm:"primaryKey"`
	Title     string
	Content   string
	CreatedAt time.Time
	UpdatedAt time.Time
}
