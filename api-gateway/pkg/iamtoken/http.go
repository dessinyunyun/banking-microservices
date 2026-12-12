package iamtoken

import (
	"context"
	"errors"
	"strings"

	"github.com/dessinyunyun/go-common/requestctx"
	"github.com/dessinyunyun/go-common/status"
)

// Authenticate reuses the starter verifier and exposes only safe application errors.
func Authenticate(ctx context.Context, verifier Verifier, header string) (context.Context, error) {
	fields := strings.Fields(header)
	if len(fields) != 2 || !strings.EqualFold(fields[0], "Bearer") {
		return ctx, status.New(status.Unauthenticated, "Bearer token is required")
	}
	identity, err := verifier.Verify(ctx, fields[1])
	if err != nil {
		var unavailable *verificationUnavailableError
		if errors.As(err, &unavailable) {
			return ctx, status.New(status.Unavailable, "identity verification unavailable")
		}
		return ctx, status.New(status.Unauthenticated, "invalid access token")
	}
	if identity == nil || identity.UserID == "" {
		return ctx, status.New(status.Unauthenticated, "invalid identity")
	}
	ctx = requestctx.WithUserID(ctx, identity.UserID)
	ctx = requestctx.WithRoleIDs(ctx, identity.RoleIDs)
	return ctx, nil
}
