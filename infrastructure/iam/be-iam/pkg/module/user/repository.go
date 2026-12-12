package user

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
const emailEqualCondition = "email = ?"

type Repository interface {
	FindAll(ctx context.Context, req *entity.UserFilterDto) (*pagination.Result[entity.UserDto], error)
	Create(ctx context.Context, user *entity.UserDto) (*entity.UserDto, error)
	FindByID(ctx context.Context, id string) (*entity.UserDto, error)
	FindByEmail(ctx context.Context, email string) (*entity.UserDto, error)
	FindByUsername(ctx context.Context, username string) (*entity.UserDto, error)
	FindByIdentifier(ctx context.Context, identifier string) (*entity.UserDto, error)
	Update(ctx context.Context, user *entity.UserDto) (*entity.UserDto, error)
	Delete(ctx context.Context, id string) error
	CountByEmail(ctx context.Context, email string) (int64, error)
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) FindAll(ctx context.Context, req *entity.UserFilterDto) (*pagination.Result[entity.UserDto], error) {
	page, err := gormpagination.Paginate[*entity.UserFilterDto, model.User](
		ctx,
		func(f *entity.UserFilterDto) *gorm.DB {
			query := r.db.Model(&model.User{}).Preload("UserHasRoles.Role")
			if len(f.IDs) > 0 {
				query = query.Where("id IN ?", f.IDs)
			}
			return query
		},
		req,
		gormpagination.Options{
			SearchFields:          []string{"username", "email"},
			AllowedFields:         []string{"id", "username", "email"},
			ExcludedDefaultFields: []string{"isActive"},
		},
	)
	if err != nil {
		return nil, err
	}

	return pagination.Map(page, func(data model.User) entity.UserDto {
		return *new(entity.UserDto).ModelToDto(&data)
	}), nil
}

func (r *repository) FindByID(ctx context.Context, id string) (*entity.UserDto, error) {
	var m model.User
	if err := r.db.WithContext(ctx).Model(&model.User{}).Preload("UserHasRoles.Role").Where(idEqualCondition, id).First(&m).Error; err != nil {
		return nil, err
	}

	dto := new(entity.UserDto)
	return dto.ModelToDto(&m), nil
}

func (r *repository) FindByEmail(ctx context.Context, email string) (*entity.UserDto, error) {
	var m model.User
	err := r.db.WithContext(ctx).Model(&model.User{}).Where(emailEqualCondition, email).First(&m).Error
	if err != nil {
		return nil, err
	}
	dto := new(entity.UserDto)
	return dto.ModelToDto(&m), nil
}

func (r *repository) FindByUsername(ctx context.Context, username string) (*entity.UserDto, error) {
	var m model.User
	err := r.db.WithContext(ctx).Model(&model.User{}).Where("username = ?", username).First(&m).Error
	if err != nil {
		return nil, err
	}
	dto := new(entity.UserDto)
	return dto.ModelToDto(&m), nil
}

func (r *repository) FindByIdentifier(ctx context.Context, identifier string) (*entity.UserDto, error) {
	var m model.User

	// Find by email or username
	err := r.db.WithContext(ctx).
		Model(&model.User{}).
		Where("email = ? OR username = ?", identifier, identifier).
		First(&m).Error

	if err != nil {
		return nil, err
	}

	dto := new(entity.UserDto)
	return dto.ModelToDto(&m), nil
}

func (r *repository) Create(ctx context.Context, user *entity.UserDto) (*entity.UserDto, error) {
	m := user.DtoToModel()

	err := r.db.WithContext(ctx).Create(m).Error
	if err != nil {
		return nil, err
	}

	user.ID = m.ID
	return user, nil
}

func (r *repository) Update(ctx context.Context, user *entity.UserDto) (*entity.UserDto, error) {
	m := user.DtoToModel()
	selectedColumns := []string{"username", "email"}
	selectedColumns = gormmodel.EnsureUpdatedByColumn(ctx, selectedColumns)

	if err := r.db.WithContext(ctx).
		Model(&model.User{}).
		Where(idEqualCondition, m.ID).
		Select(selectedColumns).
		Updates(m).Error; err != nil {
		return nil, err
	}

	return user, nil
}

func (r *repository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&model.User{}, idEqualCondition, id).Error
}

func (r *repository) CountByEmail(ctx context.Context, email string) (int64, error) {
	var total int64

	query := r.db.WithContext(ctx).Model(&model.User{}).Where("email = ?", email)

	if err := query.Count(&total).Error; err != nil {
		return COUNT_EMPTY, err
	}

	return total, nil
}
