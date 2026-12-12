package user

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/dessinyunyun/go-common/httpx"
	"github.com/dessinyunyun/go-common/logging/zaplog"
	"github.com/dessinyunyun/iam/pkg/entity"
	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

type persistenceStub struct {
	Repository
	cause error
}

func (r persistenceStub) FindByID(context.Context, string) (*entity.UserDto, error) {
	return nil, r.cause
}
func (r persistenceStub) FindByUsername(context.Context, string) (*entity.UserDto, error) {
	return nil, gorm.ErrRecordNotFound
}
func (r persistenceStub) Create(context.Context, *entity.UserDto) (*entity.UserDto, error) {
	return nil, r.cause
}
func TestServicePersistenceErrors(t *testing.T) {
	for _, tc := range []struct {
		name          string
		cause         error
		write         bool
		code, message string
	}{
		{"missing", gorm.ErrRecordNotFound, false, "40401001", "User not found"},
		{"lookup database", errors.New("PRIVATE SQL"), false, "50001001", "Error in database operation"},
		{"duplicate", &mysql.MySQLError{Number: 1062, Message: "PRIVATE for key 'unique_key'"}, true, "40901001", "Entity in request conflicts with entity in server"},
		{"write database", errors.New("PRIVATE SQL"), true, "50001001", "Error in database operation"},
		{"canceled", context.Canceled, false, "49901000", "request canceled"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cause := fmt.Errorf("PRIVATE wrapped: %w", tc.cause)
			svc := NewService(nil, zaplog.Wrap(nil), persistenceStub{cause: cause})
			var err error
			if tc.write {
				_, err = svc.Create(context.Background(), &entity.UserDto{Password: "password"})
			} else {
				_, err = svc.FindByID(context.Background(), "id")
			}
			public := httpx.NewError(err)
			if public.Code != tc.code || public.Message != tc.message {
				t.Fatalf("response: %#v", public)
			}
			if !errors.Is(err, tc.cause) {
				t.Fatalf("cause lost: %v", err)
			}
			var driverCause *mysql.MySQLError
			if tc.name == "duplicate" && !errors.As(err, &driverCause) {
				t.Fatal("driver cause lost")
			}
			body, _ := json.Marshal(public)
			if strings.Contains(string(body), "PRIVATE") {
				t.Fatalf("cause leaked: %s", body)
			}
		})
	}
}
