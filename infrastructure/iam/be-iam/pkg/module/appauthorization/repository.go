package appauthorization

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	gormmodel "github.com/dessinyunyun/go-common/gormx/model"
	gormpagination "github.com/dessinyunyun/go-common/gormx/pagination"
	"github.com/dessinyunyun/go-common/pagination"
	"github.com/dessinyunyun/go-common/requestctx"
	"github.com/dessinyunyun/iam/pkg/entity"
	"github.com/dessinyunyun/iam/pkg/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ErrAlreadyActive reports an active record found before an INSERT is attempted.
var ErrAlreadyActive = errors.New("application authorization record already active")

type Repository interface {
	FindUserAuthorization(ctx context.Context, userID, clientID string) (*entity.OIDCClientAuthorization, error)
	FindRoles(ctx context.Context, clientID string, filter *entity.OIDCClientAuthorizationFilter) (*pagination.Result[entity.OIDCClientRole], error)
	FindRoleByID(ctx context.Context, roleID string) (*entity.OIDCClientRole, error)
	CreateRole(ctx context.Context, role *entity.OIDCClientRole) (*entity.OIDCClientRole, error)
	UpdateRole(ctx context.Context, role *entity.OIDCClientRole) (*entity.OIDCClientRole, error)
	DeleteRole(ctx context.Context, roleID string) error
	FindPermissions(ctx context.Context, clientID string, filter *entity.OIDCClientAuthorizationFilter) (*pagination.Result[entity.OIDCClientPermission], error)
	FindPermissionByID(ctx context.Context, permissionID string) (*entity.OIDCClientPermission, error)
	CreatePermission(ctx context.Context, permission *entity.OIDCClientPermission) (*entity.OIDCClientPermission, error)
	UpdatePermission(ctx context.Context, permission *entity.OIDCClientPermission) (*entity.OIDCClientPermission, error)
	DeletePermission(ctx context.Context, permissionID string) error
	FindRolePermissions(ctx context.Context, roleID string, filter *entity.OIDCClientAuthorizationFilter) (*pagination.Result[entity.OIDCClientRolePermission], error)
	AssignRolePermission(ctx context.Context, clientID, roleID, permissionID string) (*entity.OIDCClientRolePermission, error)
	RemoveRolePermission(ctx context.Context, roleID, permissionID string) error
	FindUserRoleAssignments(ctx context.Context, clientID string, filter *entity.OIDCClientAuthorizationFilter) (*pagination.Result[entity.UserOIDCClientRoleAssignment], error)
	AssignUserRole(ctx context.Context, clientID, userID, roleID string) (*entity.UserOIDCClientRoleAssignment, error)
	RemoveUserRoleAssignment(ctx context.Context, clientID, assignmentID string) error
}

type repository struct {
	db *gorm.DB
}

type authorizationRecord struct {
	RoleID         string
	RoleName       string
	PermissionName sql.NullString
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func roleQuery(db *gorm.DB) *gorm.DB {
	return db.Model(&model.OIDCClientRole{}).Select(`oidc_client_role.*,
		(SELECT COUNT(*) FROM oidc_client_role_has_permission relations
		 WHERE relations.oidc_client_role_id = oidc_client_role.id AND relations.deleted_at IS NULL) AS permission_count`)
}

func (r *repository) FindRoles(ctx context.Context, clientID string, filter *entity.OIDCClientAuthorizationFilter) (*pagination.Result[entity.OIDCClientRole], error) {
	page, err := gormpagination.Paginate[*entity.OIDCClientAuthorizationFilter, model.OIDCClientRole](ctx, func(*entity.OIDCClientAuthorizationFilter) *gorm.DB {
		return roleQuery(r.db.WithContext(ctx)).Where("oidc_client_id = ?", clientID)
	}, filter, gormpagination.Options{
		SearchFields:  []string{"name", "description"},
		AllowedFields: []string{"name", "description"},
	})
	if err != nil {
		return nil, err
	}
	return pagination.Map(page, func(record model.OIDCClientRole) entity.OIDCClientRole {
		return *entity.OIDCClientRoleFromModel(&record)
	}), nil
}

func (r *repository) FindRoleByID(ctx context.Context, roleID string) (*entity.OIDCClientRole, error) {
	var record model.OIDCClientRole
	if err := roleQuery(r.db.WithContext(ctx)).Where("id = ?", roleID).First(&record).Error; err != nil {
		return nil, err
	}
	return entity.OIDCClientRoleFromModel(&record), nil
}

func restoreValues(ctx context.Context) map[string]any {
	values := map[string]any{"deleted_at": nil, "deleted_by": nil, "updated_at": time.Now().UTC()}
	if userID, ok := requestctx.UserID(ctx); ok && strings.TrimSpace(userID) != "" {
		values["updated_by"] = userID
	}
	return values
}

func (r *repository) CreateRole(ctx context.Context, role *entity.OIDCClientRole) (*entity.OIDCClientRole, error) {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var historical model.OIDCClientRole
		err := tx.Unscoped().Clauses(clause.Locking{Strength: "UPDATE"}).Where("oidc_client_id = ? AND name = ?", role.OIDCClientID, role.Name).First(&historical).Error
		switch {
		case err == nil && !historical.DeletedAt.Valid:
			return ErrAlreadyActive
		case err == nil:
			values := restoreValues(ctx)
			values["description"] = role.Description
			values["is_active"] = role.IsActive
			if err := tx.Unscoped().Model(&model.OIDCClientRole{}).Where("id = ?", historical.ID).Updates(values).Error; err != nil {
				return err
			}
			role.ID = historical.ID
			return nil
		case !errors.Is(err, gorm.ErrRecordNotFound):
			return err
		}
		record := &model.OIDCClientRole{OIDCClientID: role.OIDCClientID, Name: role.Name, Description: role.Description, IsActive: role.IsActive}
		if err := tx.Create(record).Error; err != nil {
			return err
		}
		role.ID = record.ID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return r.FindRoleByID(ctx, role.ID)
}

func (r *repository) UpdateRole(ctx context.Context, role *entity.OIDCClientRole) (*entity.OIDCClientRole, error) {
	columns := gormmodel.EnsureUpdatedByColumn(ctx, []string{"name", "description", "is_active"})
	updates := &model.OIDCClientRole{Name: role.Name, Description: role.Description, IsActive: role.IsActive}
	if userID, ok := requestctx.UserID(ctx); ok && strings.TrimSpace(userID) != "" {
		updates.UpdatedBy = &userID
	}
	result := r.db.WithContext(ctx).Model(&model.OIDCClientRole{}).Where("id = ?", role.ID).Select(columns).Updates(updates)
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return r.FindRoleByID(ctx, role.ID)
}

func (r *repository) DeleteRole(ctx context.Context, roleID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockRole(tx, roleID, ""); err != nil {
			return err
		}
		if err := tx.Where("oidc_client_role_id = ?", roleID).Delete(&model.OIDCClientRoleHasPermission{}).Error; err != nil {
			return err
		}
		if err := tx.Where("oidc_client_role_id = ?", roleID).Delete(&model.UserHasOIDCClientRole{}).Error; err != nil {
			return err
		}
		result := tx.Where("id = ?", roleID).Delete(&model.OIDCClientRole{})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}

func permissionQuery(db *gorm.DB) *gorm.DB {
	return db.Model(&model.OIDCClientPermission{}).Select(`oidc_client_permission.*,
		(SELECT COUNT(*) FROM oidc_client_role_has_permission relations
		 WHERE relations.oidc_client_permission_id = oidc_client_permission.id AND relations.deleted_at IS NULL) AS role_count`)
}

func (r *repository) FindPermissions(ctx context.Context, clientID string, filter *entity.OIDCClientAuthorizationFilter) (*pagination.Result[entity.OIDCClientPermission], error) {
	page, err := gormpagination.Paginate[*entity.OIDCClientAuthorizationFilter, model.OIDCClientPermission](ctx, func(*entity.OIDCClientAuthorizationFilter) *gorm.DB {
		return permissionQuery(r.db.WithContext(ctx)).Where("oidc_client_id = ?", clientID)
	}, filter, gormpagination.Options{
		SearchFields:  []string{"name", "description"},
		AllowedFields: []string{"name", "description"},
	})
	if err != nil {
		return nil, err
	}
	return pagination.Map(page, func(record model.OIDCClientPermission) entity.OIDCClientPermission {
		return *entity.OIDCClientPermissionFromModel(&record)
	}), nil
}

func (r *repository) FindPermissionByID(ctx context.Context, permissionID string) (*entity.OIDCClientPermission, error) {
	var record model.OIDCClientPermission
	if err := permissionQuery(r.db.WithContext(ctx)).Where("id = ?", permissionID).First(&record).Error; err != nil {
		return nil, err
	}
	return entity.OIDCClientPermissionFromModel(&record), nil
}

func (r *repository) CreatePermission(ctx context.Context, permission *entity.OIDCClientPermission) (*entity.OIDCClientPermission, error) {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var historical model.OIDCClientPermission
		err := tx.Unscoped().Clauses(clause.Locking{Strength: "UPDATE"}).Where("oidc_client_id = ? AND name = ?", permission.OIDCClientID, permission.Name).First(&historical).Error
		switch {
		case err == nil && !historical.DeletedAt.Valid:
			return ErrAlreadyActive
		case err == nil:
			values := restoreValues(ctx)
			values["description"] = permission.Description
			values["is_active"] = permission.IsActive
			if err := tx.Unscoped().Model(&model.OIDCClientPermission{}).Where("id = ?", historical.ID).Updates(values).Error; err != nil {
				return err
			}
			permission.ID = historical.ID
			return nil
		case !errors.Is(err, gorm.ErrRecordNotFound):
			return err
		}
		record := &model.OIDCClientPermission{OIDCClientID: permission.OIDCClientID, Name: permission.Name, Description: permission.Description, IsActive: permission.IsActive}
		if err := tx.Create(record).Error; err != nil {
			return err
		}
		permission.ID = record.ID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return r.FindPermissionByID(ctx, permission.ID)
}

func (r *repository) UpdatePermission(ctx context.Context, permission *entity.OIDCClientPermission) (*entity.OIDCClientPermission, error) {
	columns := gormmodel.EnsureUpdatedByColumn(ctx, []string{"name", "description", "is_active"})
	updates := &model.OIDCClientPermission{Name: permission.Name, Description: permission.Description, IsActive: permission.IsActive}
	if userID, ok := requestctx.UserID(ctx); ok && strings.TrimSpace(userID) != "" {
		updates.UpdatedBy = &userID
	}
	result := r.db.WithContext(ctx).Model(&model.OIDCClientPermission{}).Where("id = ?", permission.ID).Select(columns).Updates(updates)
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return r.FindPermissionByID(ctx, permission.ID)
}

func (r *repository) DeletePermission(ctx context.Context, permissionID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockPermission(tx, permissionID, ""); err != nil {
			return err
		}
		if err := tx.Where("oidc_client_permission_id = ?", permissionID).Delete(&model.OIDCClientRoleHasPermission{}).Error; err != nil {
			return err
		}
		result := tx.Where("id = ?", permissionID).Delete(&model.OIDCClientPermission{})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}

func (r *repository) FindUserAuthorization(ctx context.Context, userID, clientID string) (*entity.OIDCClientAuthorization, error) {
	var records []authorizationRecord
	err := r.db.WithContext(ctx).Raw(`
		SELECT DISTINCT
			roles.id AS role_id,
			roles.name AS role_name,
			permissions.name AS permission_name
		FROM user_has_oidc_client_role assignments
		INNER JOIN oidc_client clients
			ON clients.id = assignments.oidc_client_id
			AND clients.client_id = ?
			AND clients.is_active = TRUE
			AND clients.deleted_at IS NULL
		INNER JOIN oidc_client_role roles
			ON roles.id = assignments.oidc_client_role_id
			AND roles.oidc_client_id = assignments.oidc_client_id
			AND roles.is_active = TRUE
			AND roles.deleted_at IS NULL
		LEFT JOIN oidc_client_role_has_permission role_permissions
			ON role_permissions.oidc_client_id = roles.oidc_client_id
			AND role_permissions.oidc_client_role_id = roles.id
			AND role_permissions.deleted_at IS NULL
		LEFT JOIN oidc_client_permission permissions
			ON permissions.oidc_client_id = role_permissions.oidc_client_id
			AND permissions.id = role_permissions.oidc_client_permission_id
			AND permissions.is_active = TRUE
			AND permissions.deleted_at IS NULL
		WHERE assignments.user_id = ?
			AND assignments.deleted_at IS NULL
		ORDER BY roles.name, permissions.name
	`, clientID, userID).Scan(&records).Error
	if err != nil {
		return nil, err
	}

	authorization := &entity.OIDCClientAuthorization{
		RoleIDs:     []string{},
		Roles:       []string{},
		Permissions: []string{},
	}
	roleIDs := make(map[string]struct{})
	permissions := make(map[string]struct{})
	for _, record := range records {
		if _, exists := roleIDs[record.RoleID]; !exists {
			roleIDs[record.RoleID] = struct{}{}
			authorization.RoleIDs = append(authorization.RoleIDs, record.RoleID)
			authorization.Roles = append(authorization.Roles, record.RoleName)
		}
		if record.PermissionName.Valid {
			if _, exists := permissions[record.PermissionName.String]; !exists {
				permissions[record.PermissionName.String] = struct{}{}
				authorization.Permissions = append(authorization.Permissions, record.PermissionName.String)
			}
		}
	}
	return authorization, nil
}

func rolePermissionEntity(record *model.OIDCClientRoleHasPermission) *entity.OIDCClientRolePermission {
	if record == nil {
		return nil
	}
	return &entity.OIDCClientRolePermission{MetaFields: entity.MetaFieldsFromModel(record.Fields), OIDCClientID: record.OIDCClientID,
		RoleID: record.OIDCClientRoleID, PermissionID: record.OIDCClientPermissionID, PermissionName: record.Permission.Name}
}

func (r *repository) FindRolePermissions(ctx context.Context, roleID string, filter *entity.OIDCClientAuthorizationFilter) (*pagination.Result[entity.OIDCClientRolePermission], error) {
	page, err := gormpagination.Paginate[*entity.OIDCClientAuthorizationFilter, model.OIDCClientRoleHasPermission](ctx, func(*entity.OIDCClientAuthorizationFilter) *gorm.DB {
		return r.db.WithContext(ctx).Model(&model.OIDCClientRoleHasPermission{}).Preload("Permission").
			Joins("JOIN oidc_client_permission permissions ON permissions.id = oidc_client_role_has_permission.oidc_client_permission_id AND permissions.deleted_at IS NULL").
			Where("oidc_client_role_id = ?", roleID)
	}, filter, gormpagination.Options{SearchFields: []string{"permissions.name"}, AllowedFields: []string{"name"}, ExcludedDefaultFields: []string{"updatedAt", "isActive"}, FieldMap: map[string]string{"name": "permissions.name", "createdAt": "oidc_client_role_has_permission.created_at"}})
	if err != nil {
		return nil, err
	}
	return pagination.Map(page, func(record model.OIDCClientRoleHasPermission) entity.OIDCClientRolePermission {
		return *rolePermissionEntity(&record)
	}), nil
}

func (r *repository) AssignRolePermission(ctx context.Context, clientID, roleID, permissionID string) (*entity.OIDCClientRolePermission, error) {
	relation := new(model.OIDCClientRoleHasPermission)
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockRole(tx, roleID, clientID); err != nil {
			return err
		}
		if err := lockPermission(tx, permissionID, clientID); err != nil {
			return err
		}
		err := tx.Unscoped().Clauses(clause.Locking{Strength: "UPDATE"}).Where("oidc_client_id = ? AND oidc_client_role_id = ? AND oidc_client_permission_id = ?", clientID, roleID, permissionID).First(relation).Error
		switch {
		case err == nil && !relation.DeletedAt.Valid:
			return ErrAlreadyActive
		case err == nil:
			if err := tx.Unscoped().Model(&model.OIDCClientRoleHasPermission{}).Where("id = ?", relation.ID).Updates(restoreValues(ctx)).Error; err != nil {
				return err
			}
			return nil
		case !errors.Is(err, gorm.ErrRecordNotFound):
			return err
		}
		relation = &model.OIDCClientRoleHasPermission{OIDCClientID: clientID, OIDCClientRoleID: roleID, OIDCClientPermissionID: permissionID}
		return tx.Create(relation).Error
	})
	if err != nil {
		return nil, err
	}
	var found model.OIDCClientRoleHasPermission
	if err := r.db.WithContext(ctx).Preload("Permission").Where("id = ?", relation.ID).First(&found).Error; err != nil {
		return nil, err
	}
	return rolePermissionEntity(&found), nil
}

func (r *repository) RemoveRolePermission(ctx context.Context, roleID, permissionID string) error {
	result := r.db.WithContext(ctx).Where("oidc_client_role_id = ? AND oidc_client_permission_id = ?", roleID, permissionID).Delete(&model.OIDCClientRoleHasPermission{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func assignmentEntity(record *model.UserHasOIDCClientRole) *entity.UserOIDCClientRoleAssignment {
	if record == nil {
		return nil
	}
	return &entity.UserOIDCClientRoleAssignment{MetaFields: entity.MetaFieldsFromModel(record.Fields), OIDCClientID: record.OIDCClientID,
		UserID: record.UserID, Username: record.User.Username, RoleID: record.OIDCClientRoleID, RoleName: record.Role.Name}
}

func (r *repository) FindUserRoleAssignments(ctx context.Context, clientID string, filter *entity.OIDCClientAuthorizationFilter) (*pagination.Result[entity.UserOIDCClientRoleAssignment], error) {
	page, err := gormpagination.Paginate[*entity.OIDCClientAuthorizationFilter, model.UserHasOIDCClientRole](ctx, func(*entity.OIDCClientAuthorizationFilter) *gorm.DB {
		return r.db.WithContext(ctx).Model(&model.UserHasOIDCClientRole{}).Preload("User").Preload("Role").
			Joins("JOIN user users ON users.id = user_has_oidc_client_role.user_id AND users.deleted_at IS NULL").
			Joins("JOIN oidc_client_role roles ON roles.id = user_has_oidc_client_role.oidc_client_role_id AND roles.deleted_at IS NULL").
			Where("user_has_oidc_client_role.oidc_client_id = ?", clientID)
	}, filter, gormpagination.Options{SearchFields: []string{"users.username", "users.email", "roles.name"}, AllowedFields: []string{"username", "email", "roleName"}, ExcludedDefaultFields: []string{"updatedAt", "isActive"}, FieldMap: map[string]string{"username": "users.username", "email": "users.email", "roleName": "roles.name", "createdAt": "user_has_oidc_client_role.created_at"}})
	if err != nil {
		return nil, err
	}
	return pagination.Map(page, func(record model.UserHasOIDCClientRole) entity.UserOIDCClientRoleAssignment {
		return *assignmentEntity(&record)
	}), nil
}

func (r *repository) AssignUserRole(ctx context.Context, clientID, userID, roleID string) (*entity.UserOIDCClientRoleAssignment, error) {
	relation := new(model.UserHasOIDCClientRole)
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockRole(tx, roleID, clientID); err != nil {
			return err
		}
		if err := lockUser(tx, userID); err != nil {
			return err
		}
		err := tx.Unscoped().Clauses(clause.Locking{Strength: "UPDATE"}).Where("oidc_client_id = ? AND user_id = ? AND oidc_client_role_id = ?", clientID, userID, roleID).First(relation).Error
		switch {
		case err == nil && !relation.DeletedAt.Valid:
			return ErrAlreadyActive
		case err == nil:
			return tx.Unscoped().Model(&model.UserHasOIDCClientRole{}).Where("id = ?", relation.ID).Updates(restoreValues(ctx)).Error
		case !errors.Is(err, gorm.ErrRecordNotFound):
			return err
		}
		relation = &model.UserHasOIDCClientRole{OIDCClientID: clientID, UserID: userID, OIDCClientRoleID: roleID}
		return tx.Create(relation).Error
	})
	if err != nil {
		return nil, err
	}
	var found model.UserHasOIDCClientRole
	if err := r.db.WithContext(ctx).Preload("User").Preload("Role").Where("id = ?", relation.ID).First(&found).Error; err != nil {
		return nil, err
	}
	return assignmentEntity(&found), nil
}

func (r *repository) RemoveUserRoleAssignment(ctx context.Context, clientID, assignmentID string) error {
	result := r.db.WithContext(ctx).Where("oidc_client_id = ? AND id = ?", clientID, assignmentID).Delete(&model.UserHasOIDCClientRole{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func lockRole(tx *gorm.DB, roleID, clientID string) error {
	query := tx.Model(&model.OIDCClientRole{}).Select("id").Where("id = ?", roleID)
	if clientID != "" {
		query = query.Where("oidc_client_id = ?", clientID)
	}
	return query.Clauses(clause.Locking{Strength: "UPDATE"}).First(new(model.OIDCClientRole)).Error
}

func lockPermission(tx *gorm.DB, permissionID, clientID string) error {
	query := tx.Model(&model.OIDCClientPermission{}).Select("id").Where("id = ?", permissionID)
	if clientID != "" {
		query = query.Where("oidc_client_id = ?", clientID)
	}
	return query.Clauses(clause.Locking{Strength: "UPDATE"}).First(new(model.OIDCClientPermission)).Error
}

func lockUser(tx *gorm.DB, userID string) error {
	return tx.Model(&model.User{}).Select("id").Where("id = ?", userID).
		Clauses(clause.Locking{Strength: "UPDATE"}).First(new(model.User)).Error
}
