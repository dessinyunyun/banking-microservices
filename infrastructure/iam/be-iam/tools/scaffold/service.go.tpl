package {{MODULE_NAME}}

import (
    "github.com/go-playground/validator/v10"
	log "github.com/dessinyunyun/go-common/logging"
	"github.com/dessinyunyun/iam/config"
)

type Service interface {
}

type service struct {
	cfg       *config.Config
	validator *validator.Validate
	logger    log.Logger
	repo      Repository
}

func NewService(
	cfg *config.Config,
	validate *validator.Validate,
	logger log.Logger,
	repo Repository,
) Service {
	return &service{
		cfg: cfg,
		validator: validate,
		logger: logger,
		repo: repo,
	}
}
