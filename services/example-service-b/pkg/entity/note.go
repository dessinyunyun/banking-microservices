package entity

import (
	"time"

	"github.com/dessinyunyun/go-common/pagination"
)

type Note struct {
	ID        string
	Title     string
	Content   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type CreateNoteInput struct {
	Title   string `json:"title" validate:"required,max=150"`
	Content string `json:"content" validate:"max=1000"`
}

type NoteFilter struct{ pagination.Params }

type NoteIDParam struct {
	ID string `uri:"id" validate:"required,uuid"`
}
