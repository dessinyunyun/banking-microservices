package note

import (
	"context"

	"github.com/dessinyunyun/banking-microservices/services/example-service-b/pkg/entity"
	"github.com/dessinyunyun/banking-microservices/services/example-service-b/pkg/model"
	gormpagination "github.com/dessinyunyun/go-common/gormx/pagination"
	"github.com/dessinyunyun/go-common/pagination"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository interface {
	FindAll(context.Context, *entity.NoteFilter) (*pagination.Result[entity.Note], error)
	FindByID(context.Context, string) (*entity.Note, error)
	Create(context.Context, *entity.CreateNoteInput) (*entity.Note, error)
}

type repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) Repository { return &repository{db: db} }

func (r *repository) FindAll(ctx context.Context, filter *entity.NoteFilter) (*pagination.Result[entity.Note], error) {
	page, err := gormpagination.Paginate[*entity.NoteFilter, model.Note](ctx, func(_ *entity.NoteFilter) *gorm.DB {
		return r.db.WithContext(ctx).Model(&model.Note{})
	}, filter, gormpagination.Options{
		AllowedFields: []string{"id", "title", "content"},
		SearchFields:  []string{"title", "content"},
		DefaultSort:   gormpagination.Sort{Field: "id", Dir: "asc"},
		MaxPageSize:   100,
	})
	if err != nil {
		return nil, err
	}
	return pagination.Map(page, func(row model.Note) entity.Note { return *fromModel(&row) }), nil
}

func (r *repository) FindByID(ctx context.Context, id string) (*entity.Note, error) {
	var row model.Note
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&row).Error; err != nil {
		return nil, err
	}
	return fromModel(&row), nil
}

func (r *repository) Create(ctx context.Context, input *entity.CreateNoteInput) (*entity.Note, error) {
	row := &model.Note{ID: uuid.NewString(), Title: input.Title, Content: input.Content}
	if err := r.db.WithContext(ctx).Create(row).Error; err != nil {
		return nil, err
	}
	return fromModel(row), nil
}

func fromModel(row *model.Note) *entity.Note {
	return &entity.Note{ID: row.ID, Title: row.Title, Content: row.Content, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}
}
