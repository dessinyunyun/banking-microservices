package role_has_permission

import (
	"context"

	"github.com/dessinyunyun/go-common/gormx/dberror"
	log "github.com/dessinyunyun/go-common/logging"
	"github.com/dessinyunyun/go-common/pagination"
	"github.com/dessinyunyun/go-common/status"
	"github.com/dessinyunyun/iam/config"
	"github.com/dessinyunyun/iam/pkg/entity"
)

const (
	COUNT_EMPTY = 0
)

type Service interface {
	FindAll(ctx context.Context, req *entity.RoleHasPermissionFilterDto) (*pagination.Result[entity.RoleHasPermissionDto], error)
	FindAllByRoleIDs(ctx context.Context, roleIDs []string) ([]entity.RoleHasPermissionDto, error)
	Create(ctx context.Context, req *entity.RoleHasPermissionDto) (*entity.RoleHasPermissionDto, error)
	ReplaceForRole(ctx context.Context, roleID string, permissionIDs []string) error
}

func (s *service) FindAllByRoleIDs(ctx context.Context, roleIDs []string) ([]entity.RoleHasPermissionDto, error) {
	res, err := s.repo.FindAllByRoleIDs(ctx, roleIDs)
	if err != nil {
		s.logger.LogError(ctx, err, "database error on find all RoleHasPermission by role IDs")
		if dberror.IsDuplicate(err) {
			return nil, status.New(status.InvalidInput, "Role has Permission already exist", status.Cause(err))
		}
		return nil, status.Database(err)
	}

	return res, nil
}

type service struct {
	cfg    *config.Config
	logger log.Logger
	repo   Repository
}

func NewService(cfg *config.Config, logger log.Logger, repo Repository) Service {
	return &service{
		cfg:    cfg,
		logger: logger,
		repo:   repo,
	}
}

func (s *service) FindAll(ctx context.Context, req *entity.RoleHasPermissionFilterDto) (*pagination.Result[entity.RoleHasPermissionDto], error) {
	res, err := s.repo.FindAll(ctx, req)
	if err != nil {
		s.logger.LogError(ctx, err, "database error on find all RoleHasPermission")
		if dberror.IsDuplicate(err) {
			return nil, status.New(status.InvalidInput, "Role has Permission already exist", status.Cause(err))
		}
		return nil, status.Database(err)
	}

	return res, nil
}

func (s *service) Create(ctx context.Context, req *entity.RoleHasPermissionDto) (*entity.RoleHasPermissionDto, error) {
	roleIDAndPermissionIDExist, err := s.repo.CountByRoleIDAndPermissionID(ctx, req.RoleID, req.PermissionID)
	if err != nil {
		s.logger.LogError(ctx, err, "database error on CountByRoleIDAndPermissionID")
		if dberror.IsDuplicate(err) {
			return nil, status.New(status.InvalidInput, "Role has Permission already exist", status.Cause(err))
		}
		return nil, status.Database(err)
	}

	if roleIDAndPermissionIDExist > COUNT_EMPTY {
		return nil, status.New(status.InvalidInput, "Role has Permission already exist")
	}

	res, err := s.repo.Create(ctx, req)
	if err != nil {
		s.logger.LogError(ctx, err, "database error on create RoleHasPermission")
		if dberror.IsDuplicate(err) {
			return nil, status.New(status.InvalidInput, "Role has Permission already exist", status.Cause(err))
		}
		return nil, status.Database(err)
	}

	return res, nil
}

func (s *service) ReplaceForRole(ctx context.Context, roleID string, permissionIDs []string) error {
	uniquePermissionIDs := uniqueIDs(permissionIDs)
	count, err := s.repo.CountPermissionsByIDs(ctx, uniquePermissionIDs)
	if err != nil {
		s.logger.LogError(ctx, err, "database error on CountPermissionsByIDs")
		if dberror.IsDuplicate(err) {
			return status.New(status.InvalidInput, "Role has Permission already exist", status.Cause(err))
		}
		return status.Database(err)
	}
	if count != int64(len(uniquePermissionIDs)) {
		return status.New(status.InvalidInput, "one or more permissions do not exist")
	}
	if err := s.repo.ReplaceForRole(ctx, roleID, uniquePermissionIDs); err != nil {
		s.logger.LogError(ctx, err, "database error on ReplaceForRole")
		if dberror.IsDuplicate(err) {
			return status.New(status.InvalidInput, "Role has Permission already exist", status.Cause(err))
		}
		return status.Database(err)
	}
	return nil
}

func uniqueIDs(ids []string) []string {
	seen := make(map[string]struct{}, len(ids))
	unique := make([]string, 0, len(ids))
	for _, id := range ids {
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	return unique
}
