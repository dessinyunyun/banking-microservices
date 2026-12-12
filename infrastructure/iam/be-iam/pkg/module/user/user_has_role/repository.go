package user_has_role

import (
	"context"

	gormpagination "github.com/dessinyunyun/go-common/gormx/pagination"
	"github.com/dessinyunyun/go-common/pagination"
	"github.com/dessinyunyun/iam/pkg/entity"
	"github.com/dessinyunyun/iam/pkg/model"
	"gorm.io/gorm"
)

type Repository interface {
	FindAll(ctx context.Context, filter *entity.UserHasRoleFilterDto) (*pagination.Result[entity.UserHasRoleDto], error)
	FindAllByUserID(ctx context.Context, userID string) ([]entity.UserHasRoleDto, error)
	Create(ctx context.Context, UserHasRole *entity.UserHasRoleDto) (*entity.UserHasRoleDto, error)
	CountByUserIDAndRoleID(ctx context.Context, userID string, roleID string) (int64, error)
	CountRolesByIDs(ctx context.Context, roleIDs []string) (int64, error)
	ReplaceForUser(ctx context.Context, userID string, roleIDs []string) error
}

func (r *repository) FindAllByUserID(ctx context.Context, userID string) ([]entity.UserHasRoleDto, error) {
	var relations []model.UserHasRole
	err := r.db.WithContext(ctx).
		Model(&model.UserHasRole{}).
		Joins("JOIN role AS assigned_roles ON assigned_roles.id = user_has_role.role_id AND assigned_roles.deleted_at IS NULL").
		Where("user_has_role.user_id = ?", userID).
		Preload("Role").
		Preload("User").
		Order("assigned_roles.name ASC").
		Order("user_has_role.role_id ASC").
		Find(&relations).Error
	if err != nil {
		return nil, err
	}

	result := make([]entity.UserHasRoleDto, len(relations))
	for index := range relations {
		result[index] = *new(entity.UserHasRoleDto).ModelToDto(&relations[index])
	}
	return result, nil
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) FindAll(ctx context.Context, filter *entity.UserHasRoleFilterDto) (*pagination.Result[entity.UserHasRoleDto], error) {
	page, err := gormpagination.Paginate[*entity.UserHasRoleFilterDto, model.UserHasRole](
		ctx,
		func(_ *entity.UserHasRoleFilterDto) *gorm.DB {
			return r.db.WithContext(ctx).Model(&model.UserHasRole{}).Preload("Role").Preload("User")
		},
		filter,
		gormpagination.Options{
			AllowedFields:         []string{"userId", "roleId"},
			ExcludedDefaultFields: []string{"isActive"},
		},
	)

	if err != nil {
		return nil, err
	}

	return pagination.Map(page, func(data model.UserHasRole) entity.UserHasRoleDto {
		return *new(entity.UserHasRoleDto).ModelToDto(&data)
	}), nil
}

func (r *repository) CountRolesByIDs(ctx context.Context, roleIDs []string) (int64, error) {
	if len(roleIDs) == 0 {
		return 0, nil
	}

	var count int64
	err := r.db.WithContext(ctx).Model(&model.Role{}).Where("id IN ?", roleIDs).Count(&count).Error
	return count, err
}

func (r *repository) ReplaceForUser(ctx context.Context, userID string, roleIDs []string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", userID).Delete(&model.UserHasRole{}).Error; err != nil {
			return err
		}
		if len(roleIDs) == 0 {
			return nil
		}

		relations := make([]model.UserHasRole, len(roleIDs))
		for index, roleID := range roleIDs {
			relations[index] = model.UserHasRole{UserID: userID, RoleID: roleID}
		}
		return tx.Create(&relations).Error
	})
}

func (r *repository) CountByUserIDAndRoleID(ctx context.Context, userID string, roleID string) (int64, error) {
	var count int64

	err := r.db.WithContext(ctx).Model(&model.UserHasRole{}).Where("user_id = ? AND role_id = ?", userID, roleID).Count(&count).Error
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (r *repository) Create(ctx context.Context, userHasRole *entity.UserHasRoleDto) (*entity.UserHasRoleDto, error) {
	m := userHasRole.DtoToModel()

	err := r.db.WithContext(ctx).Create(m).Error
	if err != nil {
		return nil, err
	}

	userHasRole.ID = m.ID

	return userHasRole, nil
}
