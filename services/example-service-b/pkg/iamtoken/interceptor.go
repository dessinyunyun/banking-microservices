package iamtoken

import (
	"context"
	"errors"
	"slices"
	"strings"

	pb "github.com/dessinyunyun/banking-microservices/contracts/gen/go/example/v1"
	"github.com/dessinyunyun/go-common/requestctx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// UnaryInterceptor verifies the original access token; metadata never supplies identity.
func UnaryInterceptor(verifier Verifier) grpc.UnaryServerInterceptor {
	permissions := map[string]string{
		pb.NoteService_ListNotes_FullMethodName: "note:read",
		pb.NoteService_GetNote_FullMethodName:   "note:read",
	}
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if info.FullMethod == "/grpc.health.v1.Health/Check" {
			return handler(ctx, req)
		}
		permission, known := permissions[info.FullMethod]
		if !known {
			return nil, status.Error(codes.PermissionDenied, "method is not authorized")
		}
		md, _ := metadata.FromIncomingContext(ctx)
		values := md.Get("authorization")
		if len(values) != 1 {
			return nil, status.Error(codes.Unauthenticated, "one Bearer token is required")
		}
		fields := strings.Fields(values[0])
		if len(fields) != 2 || !strings.EqualFold(fields[0], "Bearer") {
			return nil, status.Error(codes.Unauthenticated, "Bearer token is required")
		}
		identity, err := verifier.Verify(ctx, fields[1])
		if err != nil {
			var unavailable *verificationUnavailableError
			if errors.As(err, &unavailable) {
				return nil, status.Error(codes.Unavailable, "identity verification unavailable")
			}
			return nil, status.Error(codes.Unauthenticated, "invalid access token")
		}
		if identity == nil || identity.UserID == "" {
			return nil, status.Error(codes.Unauthenticated, "invalid identity")
		}
		if !slices.Contains(identity.Permissions, permission) {
			return nil, status.Error(codes.PermissionDenied, "permission denied")
		}
		ctx = requestctx.WithUserID(ctx, identity.UserID)
		ctx = requestctx.WithRoleIDs(ctx, identity.RoleIDs)
		ctx = withRoles(ctx, identity.Roles)
		ctx = withPermissions(ctx, identity.Permissions)
		return handler(ctx, req)
	}
}
