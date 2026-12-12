package entity

import (
	"time"

	"github.com/dessinyunyun/go-common/pagination"
)

type Item struct {
	ID          string
	Name        string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type CreateItemInput struct {
	Name        string `json:"name" validate:"required,max=150"`
	Description string `json:"description" validate:"max=1000"`
}

type ItemFilter struct{ pagination.Params }

type ItemIDParam struct {
	ID string `uri:"id" validate:"required,uuid"`
}
