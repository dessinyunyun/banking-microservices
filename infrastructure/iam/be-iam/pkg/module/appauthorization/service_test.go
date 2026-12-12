package appauthorization

import (
	"context"
	"errors"
	"testing"

	"github.com/dessinyunyun/go-common/apperror"
	"github.com/dessinyunyun/go-common/httpx"
	"github.com/dessinyunyun/go-common/repoerr"
	"github.com/dessinyunyun/iam/pkg/entity"
)

const (
	testClientA    = "00000000-0000-4000-8000-000000000001"
	testClientB    = "00000000-0000-4000-8000-000000000002"
	testRoleA      = "00000000-0000-4000-8000-000000000003"
	testRoleB      = "00000000-0000-4000-8000-000000000004"
	testPermission = "00000000-0000-4000-8000-000000000005"
	testUser       = "00000000-0000-4000-8000-000000000006"
)

type repositoryStub struct {
	Repository
	createRoleResult            *entity.OIDCClientRole
	createRoleErr               error
	role                        *entity.OIDCClientRole
	roleErr                     error
	updateRoleResult            *entity.OIDCClientRole
	updateRoleErr               error
	deleteRoleErr               error
	permission                  *entity.OIDCClientPermission
	permissionErr               error
	createPermissionResult      *entity.OIDCClientPermission
	createPermissionErr         error
	updatePermissionResult      *entity.OIDCClientPermission
	updatePermissionErr         error
	deletePermissionErr         error
	assignRolePermissionResult  *entity.OIDCClientRolePermission
	assignRolePermissionErr     error
	assignRolePermissionCalled  bool
	assignUserRoleResult        *entity.UserOIDCClientRoleAssignment
	assignUserRoleErr           error
	assignUserRoleCalled        bool
	removeRolePermissionErr     error
	removeUserRoleAssignmentErr error
}

func (r *repositoryStub) CreateRole(context.Context, *entity.OIDCClientRole) (*entity.OIDCClientRole, error) {
	return r.createRoleResult, r.createRoleErr
}

func (r *repositoryStub) FindRoleByID(context.Context, string) (*entity.OIDCClientRole, error) {
	return r.role, r.roleErr
}

func (r *repositoryStub) UpdateRole(context.Context, *entity.OIDCClientRole) (*entity.OIDCClientRole, error) {
	return r.updateRoleResult, r.updateRoleErr
}

func (r *repositoryStub) DeleteRole(context.Context, string) error {
	return r.deleteRoleErr
}

func (r *repositoryStub) FindPermissionByID(context.Context, string) (*entity.OIDCClientPermission, error) {
	return r.permission, r.permissionErr
}

func (r *repositoryStub) CreatePermission(context.Context, *entity.OIDCClientPermission) (*entity.OIDCClientPermission, error) {
	return r.createPermissionResult, r.createPermissionErr
}

func (r *repositoryStub) UpdatePermission(context.Context, *entity.OIDCClientPermission) (*entity.OIDCClientPermission, error) {
	return r.updatePermissionResult, r.updatePermissionErr
}

func (r *repositoryStub) DeletePermission(context.Context, string) error {
	return r.deletePermissionErr
}

func (r *repositoryStub) AssignRolePermission(context.Context, string, string, string) (*entity.OIDCClientRolePermission, error) {
	r.assignRolePermissionCalled = true
	return r.assignRolePermissionResult, r.assignRolePermissionErr
}

func (r *repositoryStub) AssignUserRole(context.Context, string, string, string) (*entity.UserOIDCClientRoleAssignment, error) {
	r.assignUserRoleCalled = true
	return r.assignUserRoleResult, r.assignUserRoleErr
}

func (r *repositoryStub) RemoveRolePermission(context.Context, string, string) error {
	return r.removeRolePermissionErr
}

func (r *repositoryStub) RemoveUserRoleAssignment(context.Context, string, string) error {
	return r.removeUserRoleAssignmentErr
}

type clientServiceStub struct {
	clients map[string]*entity.OIDCClient
	err     error
}

func (s *clientServiceStub) FindByID(_ context.Context, id string) (*entity.OIDCClient, error) {
	if s.err != nil {
		return nil, s.err
	}
	client, ok := s.clients[id]
	if !ok {
		return nil, apperror.Wrap(apperror.EntityNotFound, repoerr.ErrNotFound)
	}
	return client, nil
}

type userServiceStub struct {
	user *entity.UserDto
	err  error
}

func (s *userServiceStub) FindByID(context.Context, string) (*entity.UserDto, error) {
	return s.user, s.err
}

func TestRoleCreationPreservesConflictAndRepositoryCause(t *testing.T) {
	repositoryCause := errors.New("duplicate role constraint")
	repository := &repositoryStub{createRoleErr: errors.Join(repoerr.ErrDuplicate, repositoryCause)}
	service := newAuthorizationTestService(repository)

	_, err := service.CreateRole(context.Background(), testClientA, &entity.OIDCClientRoleInput{Name: "project_admin", IsActive: true})
	if httpx.NewError(err).Code != "40901001" {
		t.Fatalf("error = %v, want EntityConflict", err)
	}
	if !errors.Is(err, repositoryCause) {
		t.Fatalf("repository cause was not preserved: %v", err)
	}
}

func TestApplicationRoleCRUDUsesTheOwningClient(t *testing.T) {
	created := &entity.OIDCClientRole{OIDCClientID: testClientA, Name: "project_admin", IsActive: true}
	updated := &entity.OIDCClientRole{OIDCClientID: testClientA, Name: "project_owner", IsActive: true}
	repository := &repositoryStub{createRoleResult: created, role: created, updateRoleResult: updated}
	service := newAuthorizationTestService(repository)

	gotCreated, err := service.CreateRole(context.Background(), testClientA, &entity.OIDCClientRoleInput{Name: "project_admin", IsActive: true})
	if err != nil || gotCreated != created {
		t.Fatalf("create role = %#v, %v", gotCreated, err)
	}
	gotFound, err := service.FindRoleByID(context.Background(), testRoleA)
	if err != nil || gotFound != created {
		t.Fatalf("find role = %#v, %v", gotFound, err)
	}
	gotUpdated, err := service.UpdateRole(context.Background(), testRoleA, &entity.OIDCClientRoleInput{Name: "project_owner", IsActive: true})
	if err != nil || gotUpdated != updated || gotUpdated.OIDCClientID != testClientA {
		t.Fatalf("update role = %#v, %v", gotUpdated, err)
	}
	if err := service.DeleteRole(context.Background(), testRoleA); err != nil {
		t.Fatalf("delete role: %v", err)
	}
}

func TestApplicationPermissionCRUDUsesTheOwningClient(t *testing.T) {
	created := &entity.OIDCClientPermission{OIDCClientID: testClientA, Name: "project:read", IsActive: true}
	updated := &entity.OIDCClientPermission{OIDCClientID: testClientA, Name: "project:view", IsActive: true}
	repository := &repositoryStub{
		permission:             created,
		createPermissionResult: created,
		updatePermissionResult: updated,
	}
	service := newAuthorizationTestService(repository)

	gotCreated, err := service.CreatePermission(context.Background(), testClientA, &entity.OIDCClientPermissionInput{Name: "project:read", IsActive: true})
	if err != nil || gotCreated != created {
		t.Fatalf("create permission = %#v, %v", gotCreated, err)
	}
	gotFound, err := service.FindPermissionByID(context.Background(), testPermission)
	if err != nil || gotFound != created {
		t.Fatalf("find permission = %#v, %v", gotFound, err)
	}
	gotUpdated, err := service.UpdatePermission(context.Background(), testPermission, &entity.OIDCClientPermissionInput{Name: "project:view", IsActive: true})
	if err != nil || gotUpdated != updated || gotUpdated.OIDCClientID != testClientA {
		t.Fatalf("update permission = %#v, %v", gotUpdated, err)
	}
	if err := service.DeletePermission(context.Background(), testPermission); err != nil {
		t.Fatalf("delete permission: %v", err)
	}
}

func TestPermissionCreationReturnsConflictForDuplicate(t *testing.T) {
	service := newAuthorizationTestService(&repositoryStub{createPermissionErr: repoerr.ErrDuplicate})

	_, err := service.CreatePermission(context.Background(), testClientA, &entity.OIDCClientPermissionInput{Name: "project:read", IsActive: true})
	if httpx.NewError(err).Code != "40901001" {
		t.Fatalf("error = %v, want EntityConflict", err)
	}
}

func TestRolePermissionAssignmentRejectsCrossClientRelationship(t *testing.T) {
	repository := &repositoryStub{
		role:       &entity.OIDCClientRole{OIDCClientID: testClientA},
		permission: &entity.OIDCClientPermission{OIDCClientID: testClientB},
	}
	service := newAuthorizationTestService(repository)

	_, err := service.AssignRolePermission(context.Background(), testRoleA, testPermission)
	if httpx.NewError(err).Code != "40001000" {
		t.Fatalf("error = %v, want BadRequest", err)
	}
	if repository.assignRolePermissionCalled {
		t.Fatal("cross-client relationship reached repository assignment")
	}
}

func TestRolePermissionAssignmentReturnsConflictForDuplicate(t *testing.T) {
	repository := &repositoryStub{
		role:                    &entity.OIDCClientRole{OIDCClientID: testClientA},
		permission:              &entity.OIDCClientPermission{OIDCClientID: testClientA},
		assignRolePermissionErr: repoerr.ErrDuplicate,
	}
	service := newAuthorizationTestService(repository)

	_, err := service.AssignRolePermission(context.Background(), testRoleA, testPermission)
	if httpx.NewError(err).Code != "40901001" {
		t.Fatalf("error = %v, want EntityConflict", err)
	}
}

func TestRolePermissionAssignmentAcceptsSameClient(t *testing.T) {
	want := &entity.OIDCClientRolePermission{OIDCClientID: testClientA, RoleID: testRoleA, PermissionID: testPermission}
	repository := &repositoryStub{
		role:                       &entity.OIDCClientRole{OIDCClientID: testClientA},
		permission:                 &entity.OIDCClientPermission{OIDCClientID: testClientA},
		assignRolePermissionResult: want,
	}
	service := newAuthorizationTestService(repository)

	got, err := service.AssignRolePermission(context.Background(), testRoleA, testPermission)
	if err != nil {
		t.Fatalf("assign role permission: %v", err)
	}
	if got != want || !repository.assignRolePermissionCalled {
		t.Fatalf("assignment = %#v, want %#v", got, want)
	}
}

func TestUserRoleAssignmentValidatesUserAndClientOwnership(t *testing.T) {
	tests := []struct {
		name       string
		client     *entity.OIDCClient
		userErr    error
		role       *entity.OIDCClientRole
		want       error
		wantCalled bool
	}{
		{name: "valid", client: &entity.OIDCClient{IsActive: true}, role: &entity.OIDCClientRole{OIDCClientID: testClientA}, wantCalled: true},
		{name: "inactive client", client: &entity.OIDCClient{IsActive: false}, role: &entity.OIDCClientRole{OIDCClientID: testClientA}, want: apperror.BadRequest},
		{name: "missing user", client: &entity.OIDCClient{IsActive: true}, userErr: apperror.Wrap(apperror.EntityNotFound, repoerr.ErrNotFound), role: &entity.OIDCClientRole{OIDCClientID: testClientA}, want: apperror.EntityNotFound},
		{name: "cross-client role", client: &entity.OIDCClient{IsActive: true}, role: &entity.OIDCClientRole{OIDCClientID: testClientB}, want: apperror.BadRequest},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := &repositoryStub{
				role:                 test.role,
				assignUserRoleResult: &entity.UserOIDCClientRoleAssignment{OIDCClientID: testClientA, UserID: testUser, RoleID: testRoleA},
			}
			clients := &clientServiceStub{clients: map[string]*entity.OIDCClient{testClientA: test.client}}
			users := &userServiceStub{user: &entity.UserDto{}, err: test.userErr}
			service := NewService(repository, clients, users)

			_, err := service.AssignUserRole(context.Background(), testClientA, testUser, testRoleA)
			if test.want != nil && httpx.NewError(err).Code != httpx.NewError(test.want).Code {
				t.Fatalf("error = %v, want %v", err, test.want)
			}
			if test.want == nil && err != nil {
				t.Fatalf("assign user role: %v", err)
			}
			if repository.assignUserRoleCalled != test.wantCalled {
				t.Fatalf("repository called = %t, want %t", repository.assignUserRoleCalled, test.wantCalled)
			}
		})
	}
}

func TestUserRoleAssignmentReturnsConflictForDuplicate(t *testing.T) {
	repository := &repositoryStub{
		role:              &entity.OIDCClientRole{OIDCClientID: testClientA},
		assignUserRoleErr: repoerr.ErrDuplicate,
	}
	service := newAuthorizationTestService(repository)

	_, err := service.AssignUserRole(context.Background(), testClientA, testUser, testRoleA)
	if httpx.NewError(err).Code != "40901001" {
		t.Fatalf("error = %v, want EntityConflict", err)
	}
}

func TestRelationshipRemovalMapsMissingRowsToNotFound(t *testing.T) {
	repository := &repositoryStub{
		removeRolePermissionErr:     repoerr.ErrNotFound,
		removeUserRoleAssignmentErr: repoerr.ErrNotFound,
	}
	service := newAuthorizationTestService(repository)

	if err := service.RemoveRolePermission(context.Background(), testRoleA, testPermission); httpx.NewError(err).Code != "40401001" {
		t.Fatalf("remove role permission error = %v, want EntityNotFound", err)
	}
	if err := service.RemoveUserRoleAssignment(context.Background(), testClientA, testRoleA); httpx.NewError(err).Code != "40401001" {
		t.Fatalf("remove user assignment error = %v, want EntityNotFound", err)
	}
}

func newAuthorizationTestService(repository Repository) Service {
	return NewService(
		repository,
		&clientServiceStub{clients: map[string]*entity.OIDCClient{
			testClientA: {IsActive: true},
			testClientB: {IsActive: true},
		}},
		&userServiceStub{user: &entity.UserDto{}},
	)
}
