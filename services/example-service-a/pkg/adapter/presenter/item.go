package presenter

import (
	"time"

	"github.com/dessinyunyun/banking-microservices/services/example-service-a/pkg/entity"
)

type ItemResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func NewItemResponse(row *entity.Item) *ItemResponse {
	return &ItemResponse{row.ID, row.Name, row.Description, row.CreatedAt.UTC(), row.UpdatedAt.UTC()}
}
