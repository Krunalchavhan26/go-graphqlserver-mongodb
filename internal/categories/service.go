package categories

import (
	"context"
	"log"
	"strings"

	"github.com/krunalchavhan26/go-graphqlserver-mongodb/internal/apperr"
)

type CategoryService interface {
	Create(ctx context.Context, name string, description string) (*Category, error)
	GetByID(ctx context.Context, id string) (*Category, error)
	GetAll(ctx context.Context) ([]*Category, error)
	Update(ctx context.Context, id string, input *UpdateCategoryInput) (*Category, error)
	Delete(ctx context.Context, id string) error
}

type DefaultCategoryService struct {
	repo CategoryRepository
}

func NewCategoryService(repo CategoryRepository) *DefaultCategoryService {
	return &DefaultCategoryService{
		repo: repo,
	}
}

func (s *DefaultCategoryService) Create(ctx context.Context, name string, description string) (*Category, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, apperr.Invalid("name is required")
	}

	category, err := s.repo.Create(ctx, &Category{Name: name, Description: strings.TrimSpace(description)})
	if err != nil {
		log.Printf("category.service.create: %v", err)
		return nil, err
	}

	return category, nil
}

func (s *DefaultCategoryService) GetByID(ctx context.Context, id string) (*Category, error) {
	category, err := s.repo.GetByID(ctx, id)
	if err != nil {
		log.Printf("category.service.getbyid: %v", err)
		return nil, apperr.NotFound(err)
	}
	if category == nil {
		return nil, apperr.ErrNotFound
	}

	return category, nil
}

func (s *DefaultCategoryService) GetAll(ctx context.Context) ([]*Category, error) {
	categories, err := s.repo.GetAll(ctx)
	if err != nil {
		log.Printf("category.service.getall: %v", err)
		return nil, err
	}
	if categories == nil {
		categories = []*Category{}
	}

	return categories, nil
}

func (s *DefaultCategoryService) Update(ctx context.Context, id string, input *UpdateCategoryInput) (*Category, error) {
	if input == nil || (input.Name == nil && input.Description == nil) {
		return nil, apperr.Invalid("nothing to update")
	}

	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, apperr.Invalid("name cannot be empty")
		}
		input.Name = &name
	}

	category, err := s.repo.Update(ctx, id, input)
	if err != nil {
		log.Printf("category.service.update: %v", err)
		return nil, apperr.NotFound(err)
	}

	return category, nil
}

func (s *DefaultCategoryService) Delete(ctx context.Context, id string) error {
	err := s.repo.Delete(ctx, id)
	if err != nil {
		log.Printf("category.service.delete: %v", err)
		return apperr.NotFound(err)
	}

	return nil
}
