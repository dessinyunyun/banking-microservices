package iamtoken

import "context"

type contextKey uint8

const (
	rolesKey contextKey = iota
	permissionsKey
)

func withRoles(ctx context.Context, roles []string) context.Context {
	return context.WithValue(ctx, rolesKey, append([]string(nil), roles...))
}

// Roles returns a defensive copy of the authenticated application role names.
func Roles(ctx context.Context) ([]string, bool) {
	roles, ok := ctx.Value(rolesKey).([]string)
	if !ok {
		return nil, false
	}
	return append([]string(nil), roles...), true
}

func withPermissions(ctx context.Context, permissions []string) context.Context {
	return context.WithValue(ctx, permissionsKey, append([]string(nil), permissions...))
}

// Permissions returns a defensive copy of the authenticated application permissions.
func Permissions(ctx context.Context) ([]string, bool) {
	permissions, ok := ctx.Value(permissionsKey).([]string)
	if !ok {
		return nil, false
	}
	return append([]string(nil), permissions...), true
}
