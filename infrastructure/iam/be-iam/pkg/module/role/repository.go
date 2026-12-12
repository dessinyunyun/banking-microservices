package role

import (
	"context"

	gormmodel "github.com/dessinyunyun/go-common/gormx/model"
	gormpagination "github.com/dessinyunyun/go-common/gormx/pagination"
	"github.com/dessinyunyun/go-common/pagination"
	"github.com/dessinyunyun/iam/pkg/entity"
	"github.com/dessinyunyun/iam/pkg/model"
	"gorm.io/gorm"
)

const idEqualCondition = "id = ?"

type Repository interface {
	FindAll(ctx context.Context, filter *entity.RoleFilterDto) (*pagination.Result[entity.RoleDto], error)
	FindByID(ctx context.Context, id string) (*entity.RoleDto, error)
	Create(ctx context.Context, role *entity.RoleDto) (*entity.RoleDto, error)
	Update(ctx context.Context, role *entity.RoleDto) (*entity.RoleDto, error)
	FindByName(ctx context.Context, name string) (*entity.RoleDto, error)
	Delete(ctx context.Context, ID string) error
	ValidateRoleWithoutUser(ctx context.Context, ID string) (int64, error)
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) FindAll(ctx context.Context, filter *entity.RoleFilterDto) (*pagination.Result[entity.RoleDto], error) {
	page, err := gormpagination.Paginate[*entity.RoleFilterDto, model.Role](
		ctx,
		func(_ *entity.RoleFilterDto) *gorm.DB {
			return withRelationCounts(r.db.WithContext(ctx).Model(&model.Role{}))
		},
		filter,
		gormpagination.Options{
			SearchFields:          []string{"name"},
			AllowedFields:         []string{"name"},
			ExcludedDefaultFields: []string{"isActive"},
		},
	)
	if err != nil {
		return nil, err
	}

	return pagination.Map(page, func(data model.Role) entity.RoleDto {
		return *new(entity.RoleDto).ModelToDto(&data)
	}), nil
}

func withRelationCounts(query *gorm.DB) *gorm.DB {
	return query.Select(`role.*,
		(SELECT COUNT(*) FROM role_has_permission rhp WHERE rhp.role_id = role.id AND rhp.deleted_at IS NULL) AS permission_count,
		(SELECT COUNT(*) FROM user_has_role uhr WHERE uhr.role_id = role.id AND uhr.deleted_at IS NULL) AS user_count`)
}

func (r *repository) FindByID(ctx context.Context, id string) (*entity.RoleDto, error) {
	var role model.Role
	if err := withRelationCounts(r.db.WithContext(ctx).Model(&model.Role{})).Where(idEqualCondition, id).First(&role).Error; err != nil {
		return nil, err
	}
	return new(entity.RoleDto).ModelToDto(&role), nil
}

func (r *repository) Create(ctx context.Context, role *entity.RoleDto) (*entity.RoleDto, error) {
	m := role.DtoToModel()
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return nil, err
	}

	role.ID = m.ID
	return role, nil
}

func (r *repository) Update(ctx context.Context, role *entity.RoleDto) (*entity.RoleDto, error) {
	modelRole := role.DtoToModel()
	selectedColumns := []string{"name", "description"}
	selectedColumns = gormmodel.EnsureUpdatedByColumn(ctx, selectedColumns)
	if err := r.db.WithContext(ctx).
		Model(&model.Role{}).
		Where(idEqualCondition, role.ID).
		Select(selectedColumns).
		Updates(modelRole).Error; err != nil {
		return nil, err
	}
	return r.FindByID(ctx, role.ID)
}

func (r *repository) FindByName(ctx context.Context, name string) (*entity.RoleDto, error) {
	var role model.Role
	if err := r.db.WithContext(ctx).Where("name = ?", name).First(&role).Error; err != nil {
		return nil, err
	}
	dto := new(entity.RoleDto)
	return dto.ModelToDto(&role), nil
}

func (r *repository) Delete(ctx context.Context, ID string) error {
	if err := r.db.WithContext(ctx).Where(idEqualCondition, ID).Delete(&model.Role{}).Error; err != nil {
		return err
	}
	return nil
}

func (r *repository) ValidateRoleWithoutUser(ctx context.Context, ID string) (int64, error) {
	var count int64

	err := r.db.WithContext(ctx).
		Table("user_has_role uhr").
		Joins("JOIN user u ON uhr.user_id = u.id").
		Where("uhr.role_id = ?", ID).
		Where("uhr.deleted_at IS NULL").
		Where("u.deleted_at IS NULL").
		Count(&count).Error

	if err != nil {
		return COUNT_EMPTY, err
	}

	return count, nil
}
