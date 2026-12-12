package appauthorization

import (
	"context"
	"errors"

	"github.com/dessinyunyun/go-common/gormx/dberror"
	"github.com/dessinyunyun/go-common/pagination"
	"github.com/dessinyunyun/go-common/status"
	"github.com/dessinyunyun/iam/pkg/entity"
)

type ClientService interface {
	FindByID(ctx context.Context, id string) (*entity.OIDCClient, error)
}

type UserService interface {
	FindByID(ctx context.Context, id string) (*entity.UserDto, error)
}

type Service interface {
	Resolve(ctx context.Context, userID, clientID string) (*entity.OIDCClientAuthorization, error)
	FindRoles(ctx context.Context, clientID string, filter *entity.OIDCClientAuthorizationFilter) (*pagination.Result[entity.OIDCClientRole], error)
	FindRoleByID(ctx context.Context, roleID string) (*entity.OIDCClientRole, error)
	CreateRole(ctx context.Context, clientID string, input *entity.OIDCClientRoleInput) (*entity.OIDCClientRole, error)
	UpdateRole(ctx context.Context, roleID string, input *entity.OIDCClientRoleInput) (*entity.OIDCClientRole, error)
	DeleteRole(ctx context.Context, roleID string) error
	FindPermissions(ctx context.Context, clientID string, filter *entity.OIDCClientAuthorizationFilter) (*pagination.Result[entity.OIDCClientPermission], error)
	FindPermissionByID(ctx context.Context, permissionID string) (*entity.OIDCClientPermission, error)
	CreatePermission(ctx context.Context, clientID string, input *entity.OIDCClientPermissionInput) (*entity.OIDCClientPermission, error)
	UpdatePermission(ctx context.Context, permissionID string, input *entity.OIDCClientPermissionInput) (*entity.OIDCClientPermission, error)
	DeletePermission(ctx context.Context, permissionID string) error
	FindRolePermissions(ctx context.Context, roleID string, filter *entity.OIDCClientAuthorizationFilter) (*pagination.Result[entity.OIDCClientRolePermission], error)
	AssignRolePermission(ctx context.Context, roleID, permissionID string) (*entity.OIDCClientRolePermission, error)
	RemoveRolePermission(ctx context.Context, roleID, permissionID string) error
	FindUserRoleAssignments(ctx context.Context, clientID string, filter *entity.OIDCClientAuthorizationFilter) (*pagination.Result[entity.UserOIDCClientRoleAssignment], error)
	AssignUserRole(ctx context.Context, clientID, userID, roleID string) (*entity.UserOIDCClientRoleAssignment, error)
	RemoveUserRoleAssignment(ctx context.Context, clientID, assignmentID string) error
}

type service struct {
	repo    Repository
	clients ClientService
	users   UserService
}

func NewService(repo Repository, clients ClientService, users UserService) Service {
	return &service{repo: repo, clients: clients, users: users}
}

func (s *service) Resolve(ctx context.Context, userID, clientID string) (*entity.OIDCClientAuthorization, error) {
	return s.repo.FindUserAuthorization(ctx, userID, clientID)
}

func (s *service) FindRoles(ctx context.Context, clientID string, filter *entity.OIDCClientAuthorizationFilter) (*pagination.Result[entity.OIDCClientRole], error) {
	if _, err := s.clients.FindByID(ctx, clientID); err != nil {
		return nil, err
	}
	result, err := s.repo.FindRoles(ctx, clientID, filter)
	if err != nil {
		if dberror.IsNotFound(err) {
			return nil, status.New(status.NotFound, "Application role not found", status.Cause(err), status.Case(1))
		}
		if errors.Is(err, ErrAlreadyActive) || dberror.IsDuplicate(err) {
			return nil, status.New(status.Conflict, "Application role already exists", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}
	return result, nil
}

func (s *service) FindRoleByID(ctx context.Context, roleID string) (*entity.OIDCClientRole, error) {
	role, err := s.repo.FindRoleByID(ctx, roleID)
	if err != nil {
		if dberror.IsNotFound(err) {
			return nil, status.New(status.NotFound, "Application role not found", status.Cause(err), status.Case(1))
		}
		if errors.Is(err, ErrAlreadyActive) || dberror.IsDuplicate(err) {
			return nil, status.New(status.Conflict, "Application role already exists", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}
	return role, nil
}

func (s *service) CreateRole(ctx context.Context, clientID string, input *entity.OIDCClientRoleInput) (*entity.OIDCClientRole, error) {
	if _, err := s.clients.FindByID(ctx, clientID); err != nil {
		return nil, err
	}
	role, err := s.repo.CreateRole(ctx, input.ToEntity(clientID))
	if err != nil {
		if dberror.IsNotFound(err) {
			return nil, status.New(status.NotFound, "Application role not found", status.Cause(err), status.Case(1))
		}
		if errors.Is(err, ErrAlreadyActive) || dberror.IsDuplicate(err) {
			return nil, status.New(status.Conflict, "Application role already exists", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}
	return role, nil
}

func (s *service) UpdateRole(ctx context.Context, roleID string, input *entity.OIDCClientRoleInput) (*entity.OIDCClientRole, error) {
	current, err := s.FindRoleByID(ctx, roleID)
	if err != nil {
		return nil, err
	}
	updated := input.ToEntity(current.OIDCClientID)
	updated.ID = roleID
	result, err := s.repo.UpdateRole(ctx, updated)
	if err != nil {
		if dberror.IsNotFound(err) {
			return nil, status.New(status.NotFound, "Application role not found", status.Cause(err), status.Case(1))
		}
		if errors.Is(err, ErrAlreadyActive) || dberror.IsDuplicate(err) {
			return nil, status.New(status.Conflict, "Application role already exists", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}
	return result, nil
}

func (s *service) DeleteRole(ctx context.Context, roleID string) error {
	if err := s.repo.DeleteRole(ctx, roleID); err != nil {
		if dberror.IsNotFound(err) {
			return status.New(status.NotFound, "Application role not found", status.Cause(err), status.Case(1))
		}
		if errors.Is(err, ErrAlreadyActive) || dberror.IsDuplicate(err) {
			return status.New(status.Conflict, "Application role already exists", status.Cause(err), status.Case(1))
		}
		return status.Database(err)
	}
	return nil
}

func (s *service) FindPermissions(ctx context.Context, clientID string, filter *entity.OIDCClientAuthorizationFilter) (*pagination.Result[entity.OIDCClientPermission], error) {
	if _, err := s.clients.FindByID(ctx, clientID); err != nil {
		return nil, err
	}
	result, err := s.repo.FindPermissions(ctx, clientID, filter)
	if err != nil {
		if dberror.IsNotFound(err) {
			return nil, status.New(status.NotFound, "Application permission not found", status.Cause(err), status.Case(1))
		}
		if errors.Is(err, ErrAlreadyActive) || dberror.IsDuplicate(err) {
			return nil, status.New(status.Conflict, "Application permission already exists", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}
	return result, nil
}

func (s *service) FindPermissionByID(ctx context.Context, permissionID string) (*entity.OIDCClientPermission, error) {
	permission, err := s.repo.FindPermissionByID(ctx, permissionID)
	if err != nil {
		if dberror.IsNotFound(err) {
			return nil, status.New(status.NotFound, "Application permission not found", status.Cause(err), status.Case(1))
		}
		if errors.Is(err, ErrAlreadyActive) || dberror.IsDuplicate(err) {
			return nil, status.New(status.Conflict, "Application permission already exists", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}
	return permission, nil
}

func (s *service) CreatePermission(ctx context.Context, clientID string, input *entity.OIDCClientPermissionInput) (*entity.OIDCClientPermission, error) {
	if _, err := s.clients.FindByID(ctx, clientID); err != nil {
		return nil, err
	}
	permission, err := s.repo.CreatePermission(ctx, input.ToEntity(clientID))
	if err != nil {
		if dberror.IsNotFound(err) {
			return nil, status.New(status.NotFound, "Application permission not found", status.Cause(err), status.Case(1))
		}
		if errors.Is(err, ErrAlreadyActive) || dberror.IsDuplicate(err) {
			return nil, status.New(status.Conflict, "Application permission already exists", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}
	return permission, nil
}

func (s *service) UpdatePermission(ctx context.Context, permissionID string, input *entity.OIDCClientPermissionInput) (*entity.OIDCClientPermission, error) {
	current, err := s.FindPermissionByID(ctx, permissionID)
	if err != nil {
		return nil, err
	}
	updated := input.ToEntity(current.OIDCClientID)
	updated.ID = permissionID
	result, err := s.repo.UpdatePermission(ctx, updated)
	if err != nil {
		if dberror.IsNotFound(err) {
			return nil, status.New(status.NotFound, "Application permission not found", status.Cause(err), status.Case(1))
		}
		if errors.Is(err, ErrAlreadyActive) || dberror.IsDuplicate(err) {
			return nil, status.New(status.Conflict, "Application permission already exists", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}
	return result, nil
}

func (s *service) DeletePermission(ctx context.Context, permissionID string) error {
	if err := s.repo.DeletePermission(ctx, permissionID); err != nil {
		if dberror.IsNotFound(err) {
			return status.New(status.NotFound, "Application permission not found", status.Cause(err), status.Case(1))
		}
		if errors.Is(err, ErrAlreadyActive) || dberror.IsDuplicate(err) {
			return status.New(status.Conflict, "Application permission already exists", status.Cause(err), status.Case(1))
		}
		return status.Database(err)
	}
	return nil
}

func (s *service) FindRolePermissions(ctx context.Context, roleID string, filter *entity.OIDCClientAuthorizationFilter) (*pagination.Result[entity.OIDCClientRolePermission], error) {
	if _, err := s.FindRoleByID(ctx, roleID); err != nil {
		return nil, err
	}
	result, err := s.repo.FindRolePermissions(ctx, roleID, filter)
	if err != nil {
		if dberror.IsNotFound(err) {
			return nil, status.New(status.NotFound, "Role-permission assignment not found", status.Cause(err), status.Case(1))
		}
		if errors.Is(err, ErrAlreadyActive) || dberror.IsDuplicate(err) {
			return nil, status.New(status.Conflict, "Permission is already assigned to this role", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}
	return result, nil
}

func (s *service) AssignRolePermission(ctx context.Context, roleID, permissionID string) (*entity.OIDCClientRolePermission, error) {
	role, err := s.FindRoleByID(ctx, roleID)
	if err != nil {
		return nil, err
	}
	permission, err := s.FindPermissionByID(ctx, permissionID)
	if err != nil {
		return nil, err
	}
	if role.OIDCClientID != permission.OIDCClientID {
		return nil, invalidRelationship("Role and permission must belong to the same application")
	}
	assignment, err := s.repo.AssignRolePermission(ctx, role.OIDCClientID, roleID, permissionID)
	if err != nil {
		if dberror.IsNotFound(err) {
			return nil, status.New(status.NotFound, "Role-permission assignment not found", status.Cause(err), status.Case(1))
		}
		if errors.Is(err, ErrAlreadyActive) || dberror.IsDuplicate(err) {
			return nil, status.New(status.Conflict, "Permission is already assigned to this role", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}
	return assignment, nil
}

func (s *service) RemoveRolePermission(ctx context.Context, roleID, permissionID string) error {
	if err := s.repo.RemoveRolePermission(ctx, roleID, permissionID); err != nil {
		if dberror.IsNotFound(err) {
			return status.New(status.NotFound, "Role-permission assignment not found", status.Cause(err), status.Case(1))
		}
		if errors.Is(err, ErrAlreadyActive) || dberror.IsDuplicate(err) {
			return status.New(status.Conflict, "Permission is already assigned to this role", status.Cause(err), status.Case(1))
		}
		return status.Database(err)
	}
	return nil
}

func (s *service) FindUserRoleAssignments(ctx context.Context, clientID string, filter *entity.OIDCClientAuthorizationFilter) (*pagination.Result[entity.UserOIDCClientRoleAssignment], error) {
	if _, err := s.clients.FindByID(ctx, clientID); err != nil {
		return nil, err
	}
	result, err := s.repo.FindUserRoleAssignments(ctx, clientID, filter)
	if err != nil {
		if dberror.IsNotFound(err) {
			return nil, status.New(status.NotFound, "User-role assignment not found", status.Cause(err), status.Case(1))
		}
		if errors.Is(err, ErrAlreadyActive) || dberror.IsDuplicate(err) {
			return nil, status.New(status.Conflict, "User already has this application role", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}
	return result, nil
}

func (s *service) AssignUserRole(ctx context.Context, clientID, userID, roleID string) (*entity.UserOIDCClientRoleAssignment, error) {
	client, err := s.clients.FindByID(ctx, clientID)
	if err != nil {
		return nil, err
	}
	if !client.IsActive {
		return nil, invalidRelationship("Application must be active before assigning users")
	}
	if _, err := s.users.FindByID(ctx, userID); err != nil {
		return nil, err
	}
	role, err := s.FindRoleByID(ctx, roleID)
	if err != nil {
		return nil, err
	}
	if role.OIDCClientID != clientID {
		return nil, invalidRelationship("Role must belong to the selected application")
	}
	assignment, err := s.repo.AssignUserRole(ctx, clientID, userID, roleID)
	if err != nil {
		if dberror.IsNotFound(err) {
			return nil, status.New(status.NotFound, "User-role assignment not found", status.Cause(err), status.Case(1))
		}
		if errors.Is(err, ErrAlreadyActive) || dberror.IsDuplicate(err) {
			return nil, status.New(status.Conflict, "User already has this application role", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}
	return assignment, nil
}

func (s *service) RemoveUserRoleAssignment(ctx context.Context, clientID, assignmentID string) error {
	if err := s.repo.RemoveUserRoleAssignment(ctx, clientID, assignmentID); err != nil {
		if dberror.IsNotFound(err) {
			return status.New(status.NotFound, "User-role assignment not found", status.Cause(err), status.Case(1))
		}
		if errors.Is(err, ErrAlreadyActive) || dberror.IsDuplicate(err) {
			return status.New(status.Conflict, "User already has this application role", status.Cause(err), status.Case(1))
		}
		return status.Database(err)
	}
	return nil
}

func invalidRelationship(message string) error {
	return status.New(status.InvalidInput, message)
}
