package presenter

import (
	"time"

	gormmodel "github.com/dessinyunyun/go-common/gormx/model"
)

// ResponseFields is the public representation of the persistence metadata
// that be-rbac intentionally exposes in its existing response contract.
type ResponseFields struct {
	ID        string              `json:"id"`
	CreatedBy string              `json:"createdBy"`
	CreatedAt time.Time           `json:"createdAt"`
	UpdatedBy *string             `json:"updatedBy"`
	UpdatedAt *time.Time          `json:"updatedAt"`
	DeletedBy *string             `json:"deletedBy"`
	DeletedAt gormmodel.DeletedAt `json:"deletedAt"`
}

func responseFields(fields gormmodel.Fields) ResponseFields {
	return ResponseFields{
		ID:        fields.ID,
		CreatedBy: fields.CreatedBy,
		CreatedAt: fields.CreatedAt,
		UpdatedBy: fields.UpdatedBy,
		UpdatedAt: fields.UpdatedAt,
		DeletedBy: fields.DeletedBy,
		DeletedAt: fields.DeletedAt,
	}
}
