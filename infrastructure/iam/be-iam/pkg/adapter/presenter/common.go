package presenter

import (
	"time"

	"github.com/dessinyunyun/go-common/ptr"
	"github.com/dessinyunyun/go-common/timeutil"
	"github.com/dessinyunyun/iam/pkg/entity"
)

type MetaFields struct {
	ID        string     `json:"id"`
	CreatedBy string     `json:"createdBy"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedBy *string    `json:"updatedBy"`
	UpdatedAt *time.Time `json:"updatedAt"`
	DeletedBy *string    `json:"deletedBy"`
	DeletedAt *time.Time `json:"deletedAt"`
}

func NewMetaFields(meta entity.MetaFields) MetaFields {
	return MetaFields{
		ID:        meta.ID,
		CreatedBy: meta.CreatedBy,
		CreatedAt: meta.CreatedAt.UTC(),
		UpdatedBy: ptr.Clone(meta.UpdatedBy),
		UpdatedAt: timeutil.CloneUTC(meta.UpdatedAt),
		DeletedBy: ptr.Clone(meta.DeletedBy),
		DeletedAt: timeutil.CloneUTC(meta.DeletedAt),
	}
}
