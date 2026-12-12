package presenter

import (
	"encoding/json"
	"testing"

	gormmodel "github.com/dessinyunyun/go-common/gormx/model"
	"github.com/dessinyunyun/iam/pkg/entity"
)

func TestSharedFieldsRemainFlattenedInResponseJSON(t *testing.T) {
	dto := entity.UserDto{
		Fields:   gormmodel.Fields{ID: "user-1", CreatedBy: "admin-1"},
		Username: "meylian",
		Roles:    []entity.RoleDto{},
	}
	response := new(UserResp).DtoToResp(&dto)
	payload, err := json.Marshal(response)
	if err != nil {
		t.Fatal(err)
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(payload, &fields); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"id", "createdBy", "createdAt", "updatedBy", "updatedAt", "deletedBy", "deletedAt", "username", "roles"} {
		if _, exists := fields[name]; !exists {
			t.Fatalf("missing JSON field %q in %s", name, payload)
		}
	}
	if _, leaked := fields["Fields"]; leaked {
		t.Fatalf("embedded field name leaked into JSON: %s", payload)
	}
}
