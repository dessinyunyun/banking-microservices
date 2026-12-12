package presenter

import (
	"testing"
	"time"

	"github.com/dessinyunyun/iam/pkg/entity"
)

func TestNewMetaFieldsCopiesAndNormalizesMetadata(t *testing.T) {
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
	meta := entity.MetaFields{
		ID:        "entity-id",
		CreatedBy: "creator",
		CreatedAt: createdAt,
		UpdatedBy: &updatedBy,
		UpdatedAt: &updatedAt,
		DeletedBy: &deletedBy,
		DeletedAt: &deletedAt,
	}
	original := meta

	response := NewMetaFields(meta)
	if response.ID != meta.ID || response.CreatedBy != meta.CreatedBy {
		t.Fatalf("unexpected scalar metadata: %#v", response)
	}
	if response.UpdatedBy == nil || *response.UpdatedBy != updatedBy || response.UpdatedBy == meta.UpdatedBy {
		t.Fatalf("updatedBy was not copied: %#v", response.UpdatedBy)
	}
	if response.DeletedBy == nil || *response.DeletedBy != deletedBy || response.DeletedBy == meta.DeletedBy {
		t.Fatalf("deletedBy was not copied: %#v", response.DeletedBy)
	}
	for name, value := range map[string]*time.Time{
		"createdAt": &response.CreatedAt,
		"updatedAt": response.UpdatedAt,
		"deletedAt": response.DeletedAt,
	} {
		if value == nil || value.Location() != time.UTC {
			t.Fatalf("%s = %#v, want UTC time", name, value)
		}
	}
	if response.UpdatedAt == meta.UpdatedAt || response.DeletedAt == meta.DeletedAt {
		t.Fatal("response time pointers alias entity metadata")
	}
	if meta != original || updatedAt != originalUpdatedAt || deletedAt != originalDeletedAt ||
		updatedBy != originalUpdatedBy || deletedBy != originalDeletedBy {
		t.Fatalf("NewMetaFields mutated entity metadata: got %#v want %#v", meta, original)
	}
}
