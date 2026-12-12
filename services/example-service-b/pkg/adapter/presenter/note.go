package presenter

import (
	"time"

	"github.com/dessinyunyun/banking-microservices/services/example-service-b/pkg/entity"
)

type NoteResponse struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func NewNoteResponse(row *entity.Note) *NoteResponse {
	return &NoteResponse{row.ID, row.Title, row.Content, row.CreatedAt.UTC(), row.UpdatedAt.UTC()}
}
