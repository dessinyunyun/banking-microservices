package iamtoken

import (
	"errors"
	"strings"

	"github.com/dessinyunyun/go-common/apperror"
	"github.com/dessinyunyun/go-common/requestctx"
	"github.com/gofiber/fiber/v3"
)

// Middleware verifies an IAM Bearer access token and installs its application
// identity in the request context for downstream authorization and business I/O.
func Middleware(verifier Verifier) fiber.Handler {
	return func(c fiber.Ctx) error {
		rawToken, err := bearerToken(c.Get(fiber.HeaderAuthorization))
		if err != nil {
			return apperror.Wrap(apperror.ErrMissingOrMalformedJWT, err)
		}
		identity, err := verifier.Verify(c.Context(), rawToken)
		if err != nil {
			var unavailable *verificationUnavailableError
			if errors.As(err, &unavailable) {
				return apperror.Wrap(apperror.ExternalServerError, err)
			}
			return apperror.Wrap(apperror.InvalidToken, err)
		}
		if identity == nil || identity.UserID == "" {
			return apperror.Wrap(apperror.InvalidToken, errors.New("verified identity is missing"))
		}
		ctx := requestctx.WithUserID(c.Context(), identity.UserID)
		ctx = requestctx.WithRoleIDs(ctx, identity.RoleIDs)
		ctx = withRoles(ctx, identity.Roles)
		ctx = withPermissions(ctx, identity.Permissions)
		c.SetContext(ctx)
		return c.Next()
	}
}

// RequirePermission enforces one exact application permission. Authentication
// remains a separate boundary, and an absent principal is always a 401.
func RequirePermission(permission string) fiber.Handler {
	return func(c fiber.Ctx) error {
		if userID, ok := requestctx.UserID(c.Context()); !ok || userID == "" {
			return apperror.New(apperror.Unauthorized)
		}
		permissions, ok := Permissions(c.Context())
		if !ok || !contains(permissions, permission) {
			return apperror.New(apperror.Forbidden)
		}
		return c.Next()
	}
}

func contains(values []string, expected string) bool {
	for _, value := range values {
		if value == expected {
			return true
		}
	}
	return false
}

func bearerToken(header string) (string, error) {
	parts := strings.Fields(header)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
		return "", errors.New("authorization header must contain one Bearer token")
	}
	return parts[1], nil
}
