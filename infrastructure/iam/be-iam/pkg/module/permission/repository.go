package permission

import (
	"context"

	gormmodel "github.com/dessinyunyun/go-common/gormx/model"
	gormpagination "github.com/dessinyunyun/go-common/gormx/pagination"
	"github.com/dessinyunyun/go-common/pagination"
	"github.com/dessinyunyun/iam/pkg/entity"
	"github.com/dessinyunyun/iam/pkg/model"
	"gorm.io/gorm"
)

type Repository interface {
	Create(ctx context.Context, Permission *entity.PermissionDto) (*entity.PermissionDto, error)
	FindByID(ctx context.Context, id string) (*entity.PermissionDto, error)
	FindByNameAndModule(ctx context.Context, name string, module string) (*entity.PermissionDto, error)
	FindAll(ctx context.Context, filter *entity.PermissionFilterDto) (*pagination.Result[entity.PermissionDto], error)
	Update(ctx context.Context, permission *entity.PermissionDto) (*entity.PermissionDto, error)
	Delete(ctx context.Context, id string) error
	CountAssignments(ctx context.Context, id string) (int64, error)
	HasForRoles(ctx context.Context, roleIDs []string, name string) (bool, error)
}

func (r *repository) FindByID(ctx context.Context, id string) (*entity.PermissionDto, error) {
	var permission model.Permission
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&permission).Error; err != nil {
		return nil, err
	}
	return new(entity.PermissionDto).ModelToDto(&permission), nil
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) HasForRoles(ctx context.Context, roleIDs []string, name string) (bool, error) {
	if len(roleIDs) == 0 {
		return false, nil
	}

	var count int64
	err := r.db.WithContext(ctx).
		Model(&model.Permission{}).
		Joins("INNER JOIN role_has_permission ON role_has_permission.permission_id = permission.id").
		Where("role_has_permission.role_id IN ?", roleIDs).
		Where("role_has_permission.deleted_at IS NULL").
		Where("permission.name = ?", name).
		Distinct("permission.id").
		Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *repository) FindAll(ctx context.Context, req *entity.PermissionFilterDto) (*pagination.Result[entity.PermissionDto], error) {
	page, err := gormpagination.Paginate[*entity.PermissionFilterDto, model.Permission](
		ctx,
		func(req *entity.PermissionFilterDto) *gorm.DB {
			query := r.db.WithContext(ctx).Model(&model.Permission{})

			if req.RoleIDs != nil {
				query = query.Where(
					"EXISTS (SELECT 1 FROM role_has_permission relation WHERE relation.permission_id = permission.id AND relation.role_id IN ? AND relation.deleted_at IS NULL)",
					req.RoleIDs,
				)
			}

			return query
		},
		req,
		gormpagination.Options{
			SearchFields:          []string{"name", "module"},
			AllowedFields:         []string{"name", "module"},
			ExcludedDefaultFields: []string{"isActive"},
		},
	)
	if err != nil {
		return nil, err
	}

	return pagination.Map(page, func(data model.Permission) entity.PermissionDto {
		return *new(entity.PermissionDto).ModelToDto(&data)
	}), nil
}

func (r *repository) Create(ctx context.Context, Permission *entity.PermissionDto) (*entity.PermissionDto, error) {
	m := Permission.DtoToModel()

	err := r.db.WithContext(ctx).Create(m).Error
	if err != nil {
		return nil, err
	}

	Permission.ID = m.ID

	return Permission, nil
}

func (r *repository) Update(ctx context.Context, permission *entity.PermissionDto) (*entity.PermissionDto, error) {
	modelPermission := permission.DtoToModel()
	selectedColumns := []string{"name", "module", "description"}
	selectedColumns = gormmodel.EnsureUpdatedByColumn(ctx, selectedColumns)
	if err := r.db.WithContext(ctx).
		Model(&model.Permission{}).
		Where("id = ?", permission.ID).
		Select(selectedColumns).
		Updates(modelPermission).Error; err != nil {
		return nil, err
	}
	return r.FindByID(ctx, permission.ID)
}

func (r *repository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&model.Permission{}).Error
}

func (r *repository) CountAssignments(ctx context.Context, id string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.RoleHasPermission{}).Where("permission_id = ?", id).Count(&count).Error
	return count, err
}

func (r *repository) FindByNameAndModule(ctx context.Context, name string, module string) (*entity.PermissionDto, error) {
	var m entity.PermissionDto

	err := r.db.WithContext(ctx).Model(&model.Permission{}).Where("name = ? AND module = ?", name, module).First(&m).Error
	if err != nil {
		return nil, err
	}

	return &m, nil
}
