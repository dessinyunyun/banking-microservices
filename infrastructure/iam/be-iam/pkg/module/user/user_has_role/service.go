package user_has_role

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
	Create(ctx context.Context, req *entity.UserHasRoleDto) (*entity.UserHasRoleDto, error)
	FindAll(ctx context.Context, req *entity.UserHasRoleFilterDto) (*pagination.Result[entity.UserHasRoleDto], error)
	FindAllByUserID(ctx context.Context, userID string) ([]entity.UserHasRoleDto, error)
	ReplaceForUser(ctx context.Context, userID string, roleIDs []string) error
}

func (s *service) FindAllByUserID(ctx context.Context, userID string) ([]entity.UserHasRoleDto, error) {
	res, err := s.repo.FindAllByUserID(ctx, userID)
	if err != nil {
		s.logger.LogError(ctx, err, "database error on find all UserHasRole by user ID")
		if dberror.IsDuplicate(err) {
			return nil, status.New(status.InvalidInput, "User has Role already exist", status.Cause(err))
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

func (s *service) FindAll(ctx context.Context, req *entity.UserHasRoleFilterDto) (*pagination.Result[entity.UserHasRoleDto], error) {
	res, err := s.repo.FindAll(ctx, req)
	if err != nil {
		s.logger.LogError(ctx, err, "database error on find all UserHasRole")
		if dberror.IsDuplicate(err) {
			return nil, status.New(status.InvalidInput, "User has Role already exist", status.Cause(err))
		}
		return nil, status.Database(err)
	}

	return res, nil
}

func (s *service) Create(ctx context.Context, req *entity.UserHasRoleDto) (*entity.UserHasRoleDto, error) {
	roleIdAndUserIdExist, err := s.repo.CountByUserIDAndRoleID(ctx, req.UserID, req.RoleID)
	if err != nil {
		s.logger.LogError(ctx, err, "database error on CountByUserIDAndRoleID")
		if dberror.IsDuplicate(err) {
			return nil, status.New(status.InvalidInput, "User has Role already exist", status.Cause(err))
		}
		return nil, status.Database(err)
	}

	if roleIdAndUserIdExist > COUNT_EMPTY {
		return nil, status.New(status.InvalidInput, "User has Role already exist")
	}

	res, err := s.repo.Create(ctx, req)
	if err != nil {
		s.logger.LogError(ctx, err, "database error on create UserHasRole")
		if dberror.IsDuplicate(err) {
			return nil, status.New(status.InvalidInput, "User has Role already exist", status.Cause(err))
		}
		return nil, status.Database(err)
	}

	return res, nil
}

func (s *service) ReplaceForUser(ctx context.Context, userID string, roleIDs []string) error {
	uniqueRoleIDs := uniqueIDs(roleIDs)
	count, err := s.repo.CountRolesByIDs(ctx, uniqueRoleIDs)
	if err != nil {
		s.logger.LogError(ctx, err, "database error on CountRolesByIDs")
		if dberror.IsDuplicate(err) {
			return status.New(status.InvalidInput, "User has Role already exist", status.Cause(err))
		}
		return status.Database(err)
	}
	if count != int64(len(uniqueRoleIDs)) {
		return status.New(status.InvalidInput, "one or more roles do not exist")
	}
	if err := s.repo.ReplaceForUser(ctx, userID, uniqueRoleIDs); err != nil {
		s.logger.LogError(ctx, err, "database error on ReplaceForUser")
		if dberror.IsDuplicate(err) {
			return status.New(status.InvalidInput, "User has Role already exist", status.Cause(err))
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
