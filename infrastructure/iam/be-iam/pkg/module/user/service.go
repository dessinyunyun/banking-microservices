package user

import (
	"context"

	"github.com/dessinyunyun/go-common/apperror"
	"github.com/dessinyunyun/go-common/gormx/dberror"
	log "github.com/dessinyunyun/go-common/logging"
	"github.com/dessinyunyun/go-common/pagination"
	"github.com/dessinyunyun/go-common/status"
	"github.com/dessinyunyun/iam/config"
	"github.com/dessinyunyun/iam/pkg/entity"
	"golang.org/x/crypto/bcrypt"
)

const (
	SIZE_ONE    = 1
	GET_FIRST   = 0
	COUNT_EMPTY = 0
)

type Service interface {
	FindAll(ctx context.Context, req *entity.UserFilterDto) (*pagination.Result[entity.UserDto], error)
	Create(ctx context.Context, payload *entity.UserDto) (*entity.UserDto, error)
	FindByEmail(ctx context.Context, email string) (*entity.UserDto, error)
	FindByUsername(ctx context.Context, username string) (*entity.UserDto, error)
	FindByIdentifier(ctx context.Context, identifier string) (*entity.UserDto, error)
	FindByID(ctx context.Context, id string) (*entity.UserDto, error)
	Update(ctx context.Context, payload *entity.UserDto) (*entity.UserDto, error)
	Delete(ctx context.Context, id string) error
}

type service struct {
	cfg    *config.Config
	logger log.Logger
	repo   Repository
}

func NewService(cfg *config.Config, logger log.Logger, repo Repository) Service {
	return &service{cfg: cfg, logger: logger, repo: repo}
}

func (s *service) FindAll(ctx context.Context, req *entity.UserFilterDto) (*pagination.Result[entity.UserDto], error) {
	res, err := s.repo.FindAll(ctx, req)
	if err != nil {
		s.logger.LogError(ctx, err, "database error on FindAll Users")
		if dberror.IsNotFound(err) {
			return nil, status.New(status.NotFound, "User not found", status.Cause(err), status.Case(1))
		}
		if dberror.IsDuplicate(err) {
			return nil, status.New(status.Conflict, "Entity in request conflicts with entity in server", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}

	return res, nil
}

func (s *service) Create(ctx context.Context, payload *entity.UserDto) (*entity.UserDto, error) {
	usernameExist, err := s.repo.FindByUsername(ctx, payload.Username)
	if err != nil && !dberror.IsNotFound(err) {
		s.logger.LogError(ctx, err, "database error on FindByUsername")
		if dberror.IsDuplicate(err) {
			return nil, status.New(status.Conflict, "Entity in request conflicts with entity in server", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}

	if usernameExist != nil {
		return nil, status.New(status.Conflict, "User username already exist", status.Case(1))
	}

	if _, err := bcrypt.Cost([]byte(payload.Password)); err != nil {
		hashedPassword, hashErr := bcrypt.GenerateFromPassword(
			[]byte(payload.Password),
			bcrypt.DefaultCost,
		)
		if hashErr != nil {
			s.logger.LogError(ctx, hashErr, "error hashing user password")
			return nil, apperror.InternalServerError
		}
		payload.Password = string(hashedPassword)
	}

	res, err := s.repo.Create(ctx, payload)
	if err != nil {
		s.logger.LogError(
			ctx,
			err,
			"database error on Create User",
		)
		if dberror.IsNotFound(err) {
			return nil, status.New(status.NotFound, "User not found", status.Cause(err), status.Case(1))
		}
		if dberror.IsDuplicate(err) {
			return nil, status.New(status.Conflict, "Entity in request conflicts with entity in server", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}
	return res, nil
}

func (s *service) FindByID(ctx context.Context, id string) (*entity.UserDto, error) {
	res, err := s.repo.FindByID(ctx, id)
	if err != nil {
		s.logger.LogError(ctx, err, "database error on FindByID")
		if dberror.IsNotFound(err) {
			return nil, status.New(status.NotFound, "User not found", status.Cause(err), status.Case(1))
		}
		if dberror.IsDuplicate(err) {
			return nil, status.New(status.Conflict, "Entity in request conflicts with entity in server", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}

	return res, nil
}

func (s *service) Update(ctx context.Context, payload *entity.UserDto) (*entity.UserDto, error) {
	if _, err := s.FindByID(ctx, payload.ID); err != nil {
		return nil, err
	}

	usernameOwner, err := s.repo.FindByUsername(ctx, payload.Username)
	if err != nil && !dberror.IsNotFound(err) {
		s.logger.LogError(ctx, err, "database error on FindByUsername")
		if dberror.IsDuplicate(err) {
			return nil, status.New(status.Conflict, "Entity in request conflicts with entity in server", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}

	if usernameOwner != nil && usernameOwner.ID != payload.ID {
		return nil, status.New(status.Conflict, "User username already exist", status.Case(1))
	}

	updatedUser, err := s.repo.Update(ctx, payload)
	if err != nil {
		s.logger.LogError(ctx, err, "database error on Update User")
		if dberror.IsNotFound(err) {
			return nil, status.New(status.NotFound, "User not found", status.Cause(err), status.Case(1))
		}
		if dberror.IsDuplicate(err) {
			return nil, status.New(status.Conflict, "Entity in request conflicts with entity in server", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}

	return s.FindByID(ctx, updatedUser.ID)
}

func (s *service) Delete(ctx context.Context, id string) error {
	if _, err := s.FindByID(ctx, id); err != nil {
		return err
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		s.logger.LogError(ctx, err, "database error on Delete User")
		if dberror.IsNotFound(err) {
			return status.New(status.NotFound, "User not found", status.Cause(err), status.Case(1))
		}
		if dberror.IsDuplicate(err) {
			return status.New(status.Conflict, "Entity in request conflicts with entity in server", status.Cause(err), status.Case(1))
		}
		return status.Database(err)
	}

	return nil
}

func (s *service) FindByEmail(ctx context.Context, email string) (*entity.UserDto, error) {
	res, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		s.logger.LogError(ctx, err, "database error on FindByEmail")
		if dberror.IsNotFound(err) {
			return nil, status.New(status.NotFound, "User not found", status.Cause(err), status.Case(1))
		}
		if dberror.IsDuplicate(err) {
			return nil, status.New(status.Conflict, "Entity in request conflicts with entity in server", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}

	return res, nil
}

func (s *service) FindByUsername(ctx context.Context, username string) (*entity.UserDto, error) {
	res, err := s.repo.FindByUsername(ctx, username)
	if err != nil {
		s.logger.LogError(ctx, err, "database error on FindByUsername")
		if dberror.IsNotFound(err) {
			return nil, status.New(status.NotFound, "User not found", status.Cause(err), status.Case(1))
		}
		if dberror.IsDuplicate(err) {
			return nil, status.New(status.Conflict, "Entity in request conflicts with entity in server", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}

	return res, nil
}

func (s *service) FindByIdentifier(ctx context.Context, identifier string) (*entity.UserDto, error) {
	res, err := s.repo.FindByIdentifier(ctx, identifier)
	if err != nil {
		s.logger.LogError(ctx, err, "database error on FindByIdentifier")
		if dberror.IsNotFound(err) {
			return nil, status.New(status.NotFound, "User not found", status.Cause(err), status.Case(1))
		}
		if dberror.IsDuplicate(err) {
			return nil, status.New(status.Conflict, "Entity in request conflicts with entity in server", status.Cause(err), status.Case(1))
		}
		return nil, status.Database(err)
	}

	return res, nil
}
