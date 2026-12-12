package entity

import (
	"time"

	gormmodel "github.com/dessinyunyun/go-common/gormx/model"
	"github.com/dessinyunyun/go-common/ptr"
	"github.com/dessinyunyun/go-common/timeutil"
)

type MetaFields struct {
	ID        string
	CreatedBy string
	CreatedAt time.Time
	UpdatedBy *string
	UpdatedAt *time.Time
	DeletedBy *string
	DeletedAt *time.Time
}

func MetaFieldsFromModel(fields gormmodel.Fields) MetaFields {
	return MetaFields{
		ID:        fields.ID,
		CreatedBy: fields.CreatedBy,
		CreatedAt: fields.CreatedAt.UTC(),
		UpdatedBy: ptr.Clone(fields.UpdatedBy),
		UpdatedAt: timeutil.CloneUTC(fields.UpdatedAt),
		DeletedBy: ptr.Clone(fields.DeletedBy),
		DeletedAt: fields.DeletedAt.UTCTime(),
	}
}
