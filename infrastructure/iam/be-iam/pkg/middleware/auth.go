package middleware

import (
	"errors"
	"strings"

	"github.com/dessinyunyun/go-common/apperror"
	log "github.com/dessinyunyun/go-common/logging"
	"github.com/dessinyunyun/go-common/requestctx"
	"github.com/dessinyunyun/iam/config"
	"github.com/dessinyunyun/iam/pkg/module/auth"
	"github.com/gofiber/fiber/v3"
)

type AuthMiddleware struct {
	cfg         *config.Config
	authService auth.Service
	logger      log.Logger
}

func NewAuthMiddleware(cfg *config.Config, logger log.Logger, authService auth.Service) *AuthMiddleware {
	return &AuthMiddleware{cfg: cfg, authService: authService, logger: logger}
}

func (m *AuthMiddleware) Authenticate(c fiber.Ctx) error {
	authHeader := c.Get(fiber.HeaderAuthorization)
	if authHeader == "" {
		const message = "authorization header required"
		return apperror.Wrap(
			apperror.Unauthorized,
			errors.New(message),
			apperror.WithPublicMessage(message),
		)
	}

	parts := strings.Fields(authHeader)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
		const message = "authorization format must be Bearer {token}"
		return apperror.Wrap(
			apperror.Unauthorized,
			errors.New(message),
			apperror.WithPublicMessage(message),
		)
	}

	claims, err := m.authService.VerifyAccessToken(parts[1], m.cfg)
	if err != nil {
		m.logger.WithContext(c.Context()).Warn("invalid access token", log.Error(err))
		return apperror.InvalidToken
	}

	ctx := requestctx.WithUserID(c.Context(), claims.UserID)
	ctx = requestctx.WithRoleIDs(ctx, claims.RoleIDs)
	c.SetContext(ctx)

	return c.Next()
}
