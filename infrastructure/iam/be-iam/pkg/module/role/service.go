package role

import (
	"context"

	"github.com/dessinyunyun/go-common/gormx/dberror"
	log "github.com/dessinyunyun/go-common/logging"
	"github.com/dessinyunyun/go-common/pagination"
	"github.com/dessinyunyun/go-common/status"
	"github.com/dessinyunyun/iam/config"
	"github.com/dessinyunyun/iam/pkg/entity"
)

type Service interface {
	FindAll(ctx context.Context, filter *entity.RoleFilterDto) (*pagination.Result[entity.RoleDto], error)
	FindByID(ctx context.Context, id string) (*entity.RoleDto, error)
	Create(ctx context.Context, role *entity.RoleDto) (*entity.RoleDto, error)
	Update(ctx context.Context, role *entity.RoleDto) (*entity.RoleDto, error)
	Delete(ctx context.Context, ID string) error
}

func (s *service) FindByID(ctx context.Context, id string) (*entity.RoleDto, error) {
	role, err := s.repo.FindByID(ctx, id)
	if err != nil {
		s.logger.LogError(ctx, err, "database error on FindByID Role")
		if dberror.IsNotFound(err) {
			return nil, status.New(status.NotFound, "Role not found", status.Cause(err), status.Case(1))
		}
		if dberror.IsDuplicate(err) {
			return nil, status.New(status.Conflict, "Role already exists", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}
	return role, nil
}

type service struct {
	cfg    *config.Config
	logger log.Logger
	repo   Repository
}

func NewService(
	cfg *config.Config,
	logger log.Logger,
	repo Repository,
) Service {
	return &service{
		cfg:    cfg,
		logger: logger,
		repo:   repo,
	}
}

const (
	COUNT_EMPTY = 0
)

func (s *service) FindAll(ctx context.Context, filter *entity.RoleFilterDto) (*pagination.Result[entity.RoleDto], error) {
	res, err := s.repo.FindAll(ctx, filter)
	if err != nil {
		s.logger.LogError(ctx, err, "database error")
		if dberror.IsNotFound(err) {
			return nil, status.New(status.NotFound, "Role not found", status.Cause(err), status.Case(1))
		}
		if dberror.IsDuplicate(err) {
			return nil, status.New(status.Conflict, "Role already exists", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}

	return res, nil
}

func (s *service) Create(ctx context.Context, role *entity.RoleDto) (*entity.RoleDto, error) {
	nameExist, err := s.repo.FindByName(ctx, role.Name)
	if err != nil && !dberror.IsNotFound(err) {
		s.logger.LogError(ctx, err, "database error on FindByName")
		if dberror.IsDuplicate(err) {
			return nil, status.New(status.Conflict, "Role already exists", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}

	if nameExist != nil {
		return nil, status.New(status.Conflict, "Role already exists", status.Case(1))
	}

	res, err := s.repo.Create(ctx, role)
	if err != nil {
		s.logger.LogError(ctx, err, "database error on Create Role")
		if dberror.IsNotFound(err) {
			return nil, status.New(status.NotFound, "Role not found", status.Cause(err), status.Case(1))
		}
		if dberror.IsDuplicate(err) {
			return nil, status.New(status.Conflict, "Role already exists", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}

	return res, nil
}

func (s *service) Update(ctx context.Context, role *entity.RoleDto) (*entity.RoleDto, error) {
	existingRole, err := s.repo.FindByName(ctx, role.Name)
	if err != nil && !dberror.IsNotFound(err) {
		s.logger.LogError(ctx, err, "database error on FindByName")
		if dberror.IsDuplicate(err) {
			return nil, status.New(status.Conflict, "Role already exists", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}
	if existingRole != nil && existingRole.ID != role.ID {
		return nil, status.New(status.Conflict, "Role already exists", status.Case(1))
	}

	updatedRole, err := s.repo.Update(ctx, role)
	if err != nil {
		s.logger.LogError(ctx, err, "database error on Update Role")
		if dberror.IsNotFound(err) {
			return nil, status.New(status.NotFound, "Role not found", status.Cause(err), status.Case(1))
		}
		if dberror.IsDuplicate(err) {
			return nil, status.New(status.Conflict, "Role already exists", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}
	return updatedRole, nil
}

func (s *service) Delete(ctx context.Context, ID string) error {
	res, err := s.repo.ValidateRoleWithoutUser(ctx, ID)
	if err != nil {
		s.logger.LogError(
			ctx,
			err,
			"database error on ValidateRoleWithoutUser",
		)
		if dberror.IsNotFound(err) {
			return status.New(status.NotFound, "Role not found", status.Cause(err), status.Case(1))
		}
		if dberror.IsDuplicate(err) {
			return status.New(status.Conflict, "Role already exists", status.Cause(err), status.Case(1))
		}
		return status.Database(err)
	}

	if res > COUNT_EMPTY {
		return status.New(status.InvalidInput, "Role is still assigned to active users")
	}

	err = s.repo.Delete(ctx, ID)
	if err != nil {
		s.logger.LogError(
			ctx,
			err,
			"database error on Delete Role",
		)
		if dberror.IsNotFound(err) {
			return status.New(status.NotFound, "Role not found", status.Cause(err), status.Case(1))
		}
		if dberror.IsDuplicate(err) {
			return status.New(status.Conflict, "Role already exists", status.Cause(err), status.Case(1))
		}
		return status.Database(err)
	}

	return nil
}
