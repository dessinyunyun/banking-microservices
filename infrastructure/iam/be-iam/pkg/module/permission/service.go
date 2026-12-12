package permission

import (
	"context"

	"github.com/dessinyunyun/go-common/gormx/dberror"
	log "github.com/dessinyunyun/go-common/logging"
	"github.com/dessinyunyun/go-common/pagination"
	"github.com/dessinyunyun/go-common/status"
	"github.com/dessinyunyun/iam/config"
	"github.com/dessinyunyun/iam/pkg/entity"
	"github.com/go-playground/validator/v10"
)

type Service interface {
	FindAll(ctx context.Context, filter *entity.PermissionFilterDto) (*pagination.Result[entity.PermissionDto], error)
	FindByID(ctx context.Context, id string) (*entity.PermissionDto, error)
	Create(ctx context.Context, permission *entity.PermissionDto) (*entity.PermissionDto, error)
	Update(ctx context.Context, permission *entity.PermissionDto) (*entity.PermissionDto, error)
	Delete(ctx context.Context, id string) error
	HasForRoles(ctx context.Context, roleIDs []string, name string) (bool, error)
}

type service struct {
	cfg       *config.Config
	validator *validator.Validate
	logger    log.Logger
	repo      Repository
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

func (s *service) FindByID(ctx context.Context, id string) (*entity.PermissionDto, error) {
	permission, err := s.repo.FindByID(ctx, id)
	if err != nil {
		s.logger.LogError(ctx, err, "database error on FindByID Permission")
		if dberror.IsNotFound(err) {
			return nil, status.New(status.NotFound, "Entity requested is not found", status.Cause(err), status.Case(1))
		}
		if dberror.IsDuplicate(err) {
			return nil, status.New(status.Conflict, "Permission already exists", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}
	return permission, nil
}

func (s *service) FindAll(ctx context.Context, filter *entity.PermissionFilterDto) (*pagination.Result[entity.PermissionDto], error) {
	result, err := s.repo.FindAll(ctx, filter)
	if err != nil {
		s.logger.LogError(ctx, err, "database error on FindAll Permission")
		if dberror.IsNotFound(err) {
			return nil, status.New(status.NotFound, "Entity requested is not found", status.Cause(err), status.Case(1))
		}
		if dberror.IsDuplicate(err) {
			return nil, status.New(status.Conflict, "Permission already exists", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}

	return result, nil
}

func (s *service) HasForRoles(ctx context.Context, roleIDs []string, name string) (bool, error) {
	hasPermission, err := s.repo.HasForRoles(ctx, roleIDs, name)
	if err != nil {
		s.logger.LogError(ctx, err, "database error on checking role permission")
		if dberror.IsNotFound(err) {
			return false, status.New(status.NotFound, "Entity requested is not found", status.Cause(err), status.Case(1))
		}
		if dberror.IsDuplicate(err) {
			return false, status.New(status.Conflict, "Permission already exists", status.Cause(err), status.Case(1))
		}
		return false, status.Database(err)
	}

	return hasPermission, nil
}

func (s *service) Create(ctx context.Context, permission *entity.PermissionDto) (*entity.PermissionDto, error) {
	existingPermission, err := s.repo.FindByNameAndModule(ctx, permission.Name, permission.Module)
	if err != nil && !dberror.IsNotFound(err) {
		s.logger.LogError(ctx, err, "database error on FindByNameAndModule")
		if dberror.IsDuplicate(err) {
			return nil, status.New(status.Conflict, "Permission already exists", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}

	if existingPermission != nil {
		return nil, status.New(status.InvalidInput, "Permission already exists")
	}

	res, err := s.repo.Create(ctx, permission)
	if err != nil {
		s.logger.LogError(ctx, err, "database error on Create Permission")
		if dberror.IsNotFound(err) {
			return nil, status.New(status.NotFound, "Entity requested is not found", status.Cause(err), status.Case(1))
		}
		if dberror.IsDuplicate(err) {
			return nil, status.New(status.Conflict, "Permission already exists", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}
	return res, nil
}

func (s *service) Update(ctx context.Context, permission *entity.PermissionDto) (*entity.PermissionDto, error) {
	existing, err := s.repo.FindByNameAndModule(ctx, permission.Name, permission.Module)
	if err != nil && !dberror.IsNotFound(err) {
		s.logger.LogError(ctx, err, "database error on FindByNameAndModule")
		if dberror.IsDuplicate(err) {
			return nil, status.New(status.Conflict, "Permission already exists", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}
	if existing != nil && existing.ID != permission.ID {
		return nil, status.New(status.Conflict, "Permission already exists", status.Case(1))
	}

	updated, err := s.repo.Update(ctx, permission)
	if err != nil {
		s.logger.LogError(ctx, err, "database error on Update Permission")
		if dberror.IsNotFound(err) {
			return nil, status.New(status.NotFound, "Entity requested is not found", status.Cause(err), status.Case(1))
		}
		if dberror.IsDuplicate(err) {
			return nil, status.New(status.Conflict, "Permission already exists", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}
	return updated, nil
}

func (s *service) Delete(ctx context.Context, id string) error {
	count, err := s.repo.CountAssignments(ctx, id)
	if err != nil {
		s.logger.LogError(ctx, err, "database error on CountAssignments")
		if dberror.IsNotFound(err) {
			return status.New(status.NotFound, "Entity requested is not found", status.Cause(err), status.Case(1))
		}
		if dberror.IsDuplicate(err) {
			return status.New(status.Conflict, "Permission already exists", status.Cause(err), status.Case(1))
		}
		return status.Database(err)
	}
	if count > 0 {
		return status.New(status.InvalidInput, "permission is still assigned to an active role")
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		s.logger.LogError(ctx, err, "database error on Delete Permission")
		if dberror.IsNotFound(err) {
			return status.New(status.NotFound, "Entity requested is not found", status.Cause(err), status.Case(1))
		}
		if dberror.IsDuplicate(err) {
			return status.New(status.Conflict, "Permission already exists", status.Cause(err), status.Case(1))
		}
		return status.Database(err)
	}
	return nil
}
