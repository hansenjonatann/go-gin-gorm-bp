package example

import (
	"nama_proyek/internal/entity"

	"gorm.io/gorm"
)

type ExampleRepoInterface interface {
	Create(example *entity.Example) error 
}

type exampleRepo struct {
	db *gorm.DB
}

func NewExampleRepo(db *gorm.DB) *exampleRepo {
	return &exampleRepo{db: db}
}

func (r *exampleRepo) Create(example *entity.Example) error {
	return r.db.Create(example).Error
}
