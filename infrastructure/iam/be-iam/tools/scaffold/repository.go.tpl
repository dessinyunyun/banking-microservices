package {{MODULE_NAME}}

import "gorm.io/gorm"

const ID_EQUAL_CONDITION = "id = ?"

type Repository interface {
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}