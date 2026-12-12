package entity

import (
	"testing"
	"time"

	gormmodel "github.com/dessinyunyun/go-common/gormx/model"
)

func TestMetaFieldsFromModel(t *testing.T) {
	location := time.FixedZone("UTC+7", 7*60*60)
	createdAt := time.Date(2026, time.August, 15, 10, 0, 0, 1, location)
	updatedAt := createdAt.Add(time.Hour)
	deletedAt := createdAt.Add(2 * time.Hour)
	updatedBy := "updater"
	deletedBy := "deleter"
	originalUpdatedAt := updatedAt
	originalDeletedAt := deletedAt
	originalUpdatedBy := updatedBy
	originalDeletedBy := deletedBy
	fields := gormmodel.Fields{
		ID:        "entity-id",
		CreatedBy: "creator",
		CreatedAt: createdAt,
		UpdatedBy: &updatedBy,
		UpdatedAt: &updatedAt,
		DeletedBy: &deletedBy,
		DeletedAt: gormmodel.DeletedAt{Time: deletedAt, Valid: true},
	}

	meta := MetaFieldsFromModel(fields)
	if meta.ID != fields.ID || meta.CreatedBy != fields.CreatedBy {
		t.Fatalf("unexpected scalar metadata: %#v", meta)
	}
	if meta.UpdatedBy == nil || *meta.UpdatedBy != updatedBy || meta.UpdatedBy == fields.UpdatedBy {
		t.Fatalf("updatedBy was not copied: %#v", meta.UpdatedBy)
	}
	if meta.DeletedBy == nil || *meta.DeletedBy != deletedBy || meta.DeletedBy == fields.DeletedBy {
		t.Fatalf("deletedBy was not copied: %#v", meta.DeletedBy)
	}
	for name, value := range map[string]*time.Time{
		"createdAt": &meta.CreatedAt,
		"updatedAt": meta.UpdatedAt,
		"deletedAt": meta.DeletedAt,
	} {
		if value == nil || value.Location() != time.UTC {
			t.Fatalf("%s = %#v, want UTC time", name, value)
		}
	}
	if !meta.CreatedAt.Equal(createdAt) || !meta.UpdatedAt.Equal(updatedAt) || !meta.DeletedAt.Equal(deletedAt) {
		t.Fatal("metadata conversion changed a timestamp instant")
	}
	if fields.CreatedAt != createdAt || updatedAt != originalUpdatedAt || deletedAt != originalDeletedAt ||
		updatedBy != originalUpdatedBy || deletedBy != originalDeletedBy {
		t.Fatal("metadata conversion mutated persistence fields")
	}
}

func TestMetaFieldsFromModelInvalidDeletedAt(t *testing.T) {
	if meta := MetaFieldsFromModel(gormmodel.Fields{}); meta.DeletedAt != nil {
		t.Fatalf("invalid DeletedAt mapped to %#v, want nil", meta.DeletedAt)
	}
}
