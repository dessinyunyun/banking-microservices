package item

import (
	"context"

	"github.com/dessinyunyun/banking-microservices/services/example-service-a/pkg/entity"
	"github.com/dessinyunyun/banking-microservices/services/example-service-a/pkg/model"
	gormpagination "github.com/dessinyunyun/go-common/gormx/pagination"
	"github.com/dessinyunyun/go-common/pagination"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository interface {
	FindAll(context.Context, *entity.ItemFilter) (*pagination.Result[entity.Item], error)
	FindByID(context.Context, string) (*entity.Item, error)
	Create(context.Context, *entity.CreateItemInput) (*entity.Item, error)
}

type repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) Repository { return &repository{db: db} }

func (r *repository) FindAll(ctx context.Context, filter *entity.ItemFilter) (*pagination.Result[entity.Item], error) {
	page, err := gormpagination.Paginate[*entity.ItemFilter, model.Item](ctx, func(_ *entity.ItemFilter) *gorm.DB {
		return r.db.WithContext(ctx).Model(&model.Item{})
	}, filter, gormpagination.Options{
		AllowedFields: []string{"id", "name", "description"},
		SearchFields:  []string{"name", "description"},
		DefaultSort:   gormpagination.Sort{Field: "id", Dir: "asc"},
		MaxPageSize:   100,
	})
	if err != nil {
		return nil, err
	}
	return pagination.Map(page, func(row model.Item) entity.Item { return *fromModel(&row) }), nil
}

func (r *repository) FindByID(ctx context.Context, id string) (*entity.Item, error) {
	var row model.Item
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&row).Error; err != nil {
		return nil, err
	}
	return fromModel(&row), nil
}

func (r *repository) Create(ctx context.Context, input *entity.CreateItemInput) (*entity.Item, error) {
	row := &model.Item{ID: uuid.NewString(), Name: input.Name, Description: input.Description}
	if err := r.db.WithContext(ctx).Create(row).Error; err != nil {
		return nil, err
	}
	return fromModel(row), nil
}

func fromModel(row *model.Item) *entity.Item {
	return &entity.Item{ID: row.ID, Name: row.Name, Description: row.Description, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}
}
