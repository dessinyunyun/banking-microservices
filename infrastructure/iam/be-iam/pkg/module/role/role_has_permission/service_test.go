package role_has_permission

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/dessinyunyun/go-common/httpx"
	"github.com/dessinyunyun/go-common/logging/zaplog"
	"github.com/dessinyunyun/iam/pkg/entity"
	"github.com/go-sql-driver/mysql"
)

type relationshipErrorRepository struct {
	Repository
	count int64
	cause error
}

func (r relationshipErrorRepository) CountByRoleIDAndPermissionID(context.Context, string, string) (int64, error) {
	return r.count, nil
}
func (r relationshipErrorRepository) Create(context.Context, *entity.RoleHasPermissionDto) (*entity.RoleHasPermissionDto, error) {
	return nil, r.cause
}
func TestCreatePreservesRelationshipErrors(t *testing.T) {
	for _, tc := range []struct {
		name  string
		count int64
		cause error
		code  string
	}{
		{"already assigned", 1, nil, "40001000"},
		{"database duplicate", 0, &mysql.MySQLError{Number: 1062, Message: "PRIVATE constraint"}, "40001000"},
		{"technical", 0, errors.New("PRIVATE database failure"), "50001001"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := NewService(nil, zaplog.Wrap(nil), relationshipErrorRepository{count: tc.count, cause: tc.cause})
			_, err := svc.Create(context.Background(), &entity.RoleHasPermissionDto{})
			public := httpx.NewError(err)
			if public.Code != tc.code {
				t.Fatalf("response: %#v", public)
			}
			if tc.code == "40001000" && public.Message != "Role has Permission already exist" {
				t.Fatalf("message: %s", public.Message)
			}
			if tc.cause != nil && !errors.Is(err, tc.cause) {
				t.Fatalf("cause lost: %v", err)
			}
			body, _ := json.Marshal(public)
			if strings.Contains(string(body), "PRIVATE") {
				t.Fatal("private cause exposed")
			}
		})
	}
}
