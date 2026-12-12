package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/dessinyunyun/go-common/apperror"
	"github.com/dessinyunyun/go-common/gormx/model"
	"github.com/dessinyunyun/go-common/httpx"
	"github.com/dessinyunyun/go-common/logging/zaplog"
	"github.com/dessinyunyun/iam/pkg/entity"
	rolehaspermission "github.com/dessinyunyun/iam/pkg/module/role/role_has_permission"
	userModule "github.com/dessinyunyun/iam/pkg/module/user"
	userhasrole "github.com/dessinyunyun/iam/pkg/module/user/user_has_role"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

func TestAuthenticateCredentialsDoesNotIssueLegacyTokens(t *testing.T) {
	passwordHash, err := hashPassword("secret-password")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	users := userModule.NewMockService(t)
	userRoles := userhasrole.NewMockService(t)
	permissionRoles := rolehaspermission.NewMockService(t)
	repository := NewMockRepository(t)
	users.EXPECT().FindByUsername(mock.Anything, "user@example.com").Return(&entity.UserDto{
		Fields:   model.Fields{ID: "authenticated-user"},
		Username: "user",
		Password: passwordHash,
	}, nil)
	userRoles.EXPECT().FindAllByUserID(mock.Anything, "authenticated-user").Return([]entity.UserHasRoleDto{}, nil)
	permissionRoles.EXPECT().FindAllByRoleIDs(mock.Anything, []string{}).Return([]entity.RoleHasPermissionDto{}, nil)
	service := NewService(nil, zaplog.Wrap(nil), users, userRoles, permissionRoles, repository)

	result, err := service.AuthenticateCredentials(context.Background(), &entity.LoginInput{
		Identifier: "user@example.com",
		Password:   "secret-password",
	})
	if err != nil {
		t.Fatalf("authenticate credentials: %v", err)
	}
	if result.UserDto == nil || result.UserDto.ID != "authenticated-user" {
		t.Fatalf("authenticated user = %#v", result.UserDto)
	}
	if result.AccessToken != "" || result.RefreshToken != "" || !result.ExpiredAt.IsZero() {
		t.Fatalf("credential-only authentication issued legacy tokens: %#v", result)
	}
}

func TestAuthenticateCredentialsReturnsCompleteEffectivePermissionSet(t *testing.T) {
	passwordHash, err := hashPassword("secret-password")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	users := userModule.NewMockService(t)
	userRoles := userhasrole.NewMockService(t)
	permissionRoles := rolehaspermission.NewMockService(t)
	repository := NewMockRepository(t)
	users.EXPECT().FindByUsername(mock.Anything, "superadmin").Return(&entity.UserDto{
		Fields:   model.Fields{ID: "superadmin-user"},
		Username: "superadmin",
		Password: passwordHash,
	}, nil)
	userRoles.EXPECT().FindAllByUserID(mock.Anything, "superadmin-user").Return([]entity.UserHasRoleDto{{
		RoleID: "super-admin-role",
		Role: entity.RoleDto{
			Fields: model.Fields{ID: "super-admin-role"},
			Name:   "super_admin",
		},
	}}, nil)

	permissions := make([]entity.RoleHasPermissionDto, 0, 26)
	for index := 1; index <= 24; index++ {
		permissionID := fmt.Sprintf("permission-%02d", index)
		permissions = append(permissions, entity.RoleHasPermissionDto{
			RoleID:       "super-admin-role",
			PermissionID: permissionID,
			Permission: entity.PermissionDto{
				Fields: model.Fields{ID: permissionID},
				Name:   fmt.Sprintf("permission:%02d", index),
			},
		})
	}
	permissions = append(permissions, entity.RoleHasPermissionDto{
		RoleID:       "super-admin-role",
		PermissionID: "application-read-permission",
		Permission: entity.PermissionDto{
			Fields: model.Fields{ID: "application-read-permission"},
			Name:   "application:read",
		},
	})
	permissions = append(permissions, entity.RoleHasPermissionDto{
		RoleID:       "super-admin-role",
		PermissionID: "application-role-update-permission",
		Permission: entity.PermissionDto{
			Fields: model.Fields{ID: "application-role-update-permission"},
			Name:   "application_role:update",
		},
	})
	permissionRoles.EXPECT().FindAllByRoleIDs(mock.Anything, []string{"super-admin-role"}).Return(permissions, nil)

	service := NewService(nil, zaplog.Wrap(nil), users, userRoles, permissionRoles, repository)
	result, err := service.AuthenticateCredentials(context.Background(), &entity.LoginInput{
		Identifier: "superadmin",
		Password:   "secret-password",
	})
	if err != nil {
		t.Fatalf("authenticate credentials: %v", err)
	}
	if len(result.PermissionRoles) != 26 {
		t.Fatalf("permission count = %d, want 26", len(result.PermissionRoles))
	}

	foundApplicationRead := false
	foundApplicationRoleUpdate := false
	for _, relation := range result.PermissionRoles {
		switch relation.Permission.Name {
		case "application:read":
			foundApplicationRead = true
		case "application_role:update":
			foundApplicationRoleUpdate = true
		}
	}
	if !foundApplicationRead {
		t.Fatal("permission beyond item 20 application:read was omitted")
	}
	if !foundApplicationRoleUpdate {
		t.Fatal("later application_role:update permission was omitted")
	}
}

type credentialUserRepository struct {
	userModule.Repository
	cause    error
	password string
}

func (r credentialUserRepository) FindByUsername(context.Context, string) (*entity.UserDto, error) {
	if r.cause != nil {
		return nil, r.cause
	}
	return &entity.UserDto{Password: r.password}, nil
}
func TestCredentialFailureWireBehavior(t *testing.T) {
	password, err := hashPassword("correct-password")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name          string
		cause         error
		code, message string
	}{
		{"unknown username", fmt.Errorf("PRIVATE SQL: %w", gorm.ErrRecordNotFound), "40401001", "User not found"},
		{"wrong password", nil, httpx.NewError(apperror.InvalidCredential).Code, httpx.NewError(apperror.InvalidCredential).Message},
		{"database failure", errors.New("PRIVATE SQL"), "50001001", "Error in database operation"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			users := userModule.NewService(nil, zaplog.Wrap(nil), credentialUserRepository{cause: tc.cause, password: password})
			svc := NewService(nil, zaplog.Wrap(nil), users, nil, nil, nil)
			_, err := svc.AuthenticateCredentials(context.Background(), &entity.LoginInput{Identifier: "unknown", Password: "incorrect"})
			public := httpx.NewError(err)
			if public.Code != tc.code || public.Message != tc.message {
				t.Fatalf("changed credential behavior: %#v", public)
			}
			data, _ := json.Marshal(public)
			if strings.Contains(string(data), "PRIVATE") {
				t.Fatalf("cause exposed: %s", data)
			}
		})
	}
}
