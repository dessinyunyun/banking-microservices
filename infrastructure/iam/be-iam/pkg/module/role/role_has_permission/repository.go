package role_has_permission

import (
	"context"

	gormpagination "github.com/dessinyunyun/go-common/gormx/pagination"
	"github.com/dessinyunyun/go-common/pagination"
	"github.com/dessinyunyun/iam/pkg/entity"
	"github.com/dessinyunyun/iam/pkg/model"
	"gorm.io/gorm"
)

type Repository interface {
	FindAll(ctx context.Context, filter *entity.RoleHasPermissionFilterDto) (*pagination.Result[entity.RoleHasPermissionDto], error)
	FindAllByRoleIDs(ctx context.Context, roleIDs []string) ([]entity.RoleHasPermissionDto, error)
	Create(ctx context.Context, roleHasPermission *entity.RoleHasPermissionDto) (*entity.RoleHasPermissionDto, error)
	CountByRoleIDAndPermissionID(ctx context.Context, roleID string, permissionID string) (int64, error)
	CountPermissionsByIDs(ctx context.Context, permissionIDs []string) (int64, error)
	ReplaceForRole(ctx context.Context, roleID string, permissionIDs []string) error
}

func (r *repository) FindAllByRoleIDs(ctx context.Context, roleIDs []string) ([]entity.RoleHasPermissionDto, error) {
	if len(roleIDs) == 0 {
		return []entity.RoleHasPermissionDto{}, nil
	}

	var relations []model.RoleHasPermission
	err := r.db.WithContext(ctx).
		Model(&model.RoleHasPermission{}).
		Joins("JOIN role AS assigned_roles ON assigned_roles.id = role_has_permission.role_id AND assigned_roles.deleted_at IS NULL").
		Joins("JOIN permission AS assigned_permissions ON assigned_permissions.id = role_has_permission.permission_id AND assigned_permissions.deleted_at IS NULL").
		Where("role_has_permission.role_id IN ?", roleIDs).
		Preload("Role").
		Preload("Permission").
		Order("assigned_permissions.name ASC").
		Order("role_has_permission.permission_id ASC").
		Order("role_has_permission.role_id ASC").
		Find(&relations).Error
	if err != nil {
		return nil, err
	}

	result := make([]entity.RoleHasPermissionDto, len(relations))
	for index := range relations {
		result[index] = *new(entity.RoleHasPermissionDto).ModelToDto(&relations[index])
	}
	return result, nil
}

func (r *repository) CountPermissionsByIDs(ctx context.Context, permissionIDs []string) (int64, error) {
	if len(permissionIDs) == 0 {
		return 0, nil
	}

	var count int64
	err := r.db.WithContext(ctx).Model(&model.Permission{}).Where("id IN ?", permissionIDs).Count(&count).Error
	return count, err
}

func (r *repository) ReplaceForRole(ctx context.Context, roleID string, permissionIDs []string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("role_id = ?", roleID).Delete(&model.RoleHasPermission{}).Error; err != nil {
			return err
		}
		if len(permissionIDs) == 0 {
			return nil
		}

		relations := make([]model.RoleHasPermission, len(permissionIDs))
		for index, permissionID := range permissionIDs {
			relations[index] = model.RoleHasPermission{RoleID: roleID, PermissionID: permissionID}
		}
		return tx.Create(&relations).Error
	})
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) FindAll(ctx context.Context, filter *entity.RoleHasPermissionFilterDto) (*pagination.Result[entity.RoleHasPermissionDto], error) {
	page, err := gormpagination.Paginate[*entity.RoleHasPermissionFilterDto, model.RoleHasPermission](
		ctx,
		func(f *entity.RoleHasPermissionFilterDto) *gorm.DB {
			query := r.db.Model(&model.RoleHasPermission{}).Preload("Role").Preload("Permission")
			if len(f.RoleIDs) > 0 {
				query = query.Where("role_id IN ?", f.RoleIDs)
			}
			return query
		},
		filter,
		gormpagination.Options{
			AllowedFields:         []string{"roleId", "permissionId"},
			ExcludedDefaultFields: []string{"isActive"},
		},
	)
	if err != nil {
		return nil, err
	}

	return pagination.Map(page, func(data model.RoleHasPermission) entity.RoleHasPermissionDto {
		return *new(entity.RoleHasPermissionDto).ModelToDto(&data)
	}), nil
}

func (r *repository) CountByRoleIDAndPermissionID(ctx context.Context, roleID string, permissionID string) (int64, error) {
	var count int64

	err := r.db.WithContext(ctx).Model(&model.RoleHasPermission{}).Where("role_id = ? AND permission_id = ?", roleID, permissionID).Count(&count).Error
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (r *repository) Create(ctx context.Context, roleHasPermission *entity.RoleHasPermissionDto) (*entity.RoleHasPermissionDto, error) {
	m := roleHasPermission.DtoToModel()

	err := r.db.WithContext(ctx).Create(m).Error
	if err != nil {
		return nil, err
	}

	roleHasPermission.ID = m.ID

	return roleHasPermission, nil
}
