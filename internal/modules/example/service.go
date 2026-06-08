package example

import (
	"errors"
	"nama_proyek/internal/entity"
)

type ExampleService struct {
	repo *exampleRepo
}

func NewExampleService(repo *exampleRepo) *ExampleService {
	return &ExampleService{repo: repo}
}

func (s *ExampleService) Create(example *entity.Example) error {
	if example.Name == "" {
		return errors.New("name is required")
	}
  
	if example.Name == "" {
		return errors.New("name is required")
	}

	// Menggunakan nama baru 'newExample' agar tidak bentrok
	newExample := &entity.Example{
		Name: example.Name, // Mengambil data dari input
	}

	return s.repo.Create(newExample)
}
