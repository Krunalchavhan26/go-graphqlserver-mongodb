package products

import (
	"context"
	"errors"
	"strings"

	"github.com/krunalchavhan26/go-graphqlserver-mongodb/internal/apperr"
	"github.com/krunalchavhan26/go-graphqlserver-mongodb/internal/categories"
	"go.mongodb.org/mongo-driver/mongo"
)

type ProductService interface {
	Create(ctx context.Context, name string, price float64, categoryID string, stock int) (*Product, error)
	GetByID(ctx context.Context, id string) (*Product, error)
	GetByIDs(ctx context.Context, ids []string) ([]*Product, error)
	GetAll(ctx context.Context) ([]*Product, error)
	GetByCategoryID(ctx context.Context, id string) ([]*Product, error)
	Update(ctx context.Context, id string, input *UpdateProductInput) (*Product, error)
	DecrementStock(ctx context.Context, id string, qty int) error
	IncrementStock(ctx context.Context, id string, qty int) error
	Delete(ctx context.Context, id string) error
}

// CategoryGetter is the only thing products needs from the categories module.
// categories.DefaultCategoryService satisfies it.
type CategoryGetter interface {
	GetByID(ctx context.Context, id string) (*categories.Category, error)
}

type DefaultProductService struct {
	repo           ProductRepository
	categoryGetter CategoryGetter
}

func NewProductService(repo ProductRepository, categoryGetter CategoryGetter) *DefaultProductService {
	return &DefaultProductService{
		repo:           repo,
		categoryGetter: categoryGetter,
	}
}

func (s *DefaultProductService) Create(ctx context.Context, name string, price float64, categoryID string, stock int) (*Product, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, apperr.Invalid("name is required")
	}
	if price < 0 {
		return nil, apperr.Invalid("price cannot be negative")
	}
	if stock < 0 {
		return nil, apperr.Invalid("stock cannot be negative")
	}
	if _, err := s.categoryGetter.GetByID(ctx, categoryID); err != nil {
		return nil, apperr.NotFoundAs(err, "category")
	}

	product, err := s.repo.Create(ctx, &Product{
		Name:       name,
		Price:      price,
		CategoryID: categoryID,
		Stock:      stock,
	})
	if err != nil {
		return nil, err
	}

	return product, nil
}

func (s *DefaultProductService) GetByID(ctx context.Context, id string) (*Product, error) {
	product, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, apperr.NotFound(err)
	}
	if product == nil {
		return nil, apperr.ErrNotFound
	}

	return product, nil
}

// GetByIDs returns the products that exist. It does not fail on missing IDs,
// callers that need every ID to exist must compare the result themselves.
func (s *DefaultProductService) GetByIDs(ctx context.Context, ids []string) ([]*Product, error) {
	if len(ids) == 0 {
		return []*Product{}, nil
	}

	products, err := s.repo.GetByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	if products == nil {
		products = []*Product{}
	}

	return products, nil
}

func (s *DefaultProductService) GetAll(ctx context.Context) ([]*Product, error) {
	products, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	if products == nil {
		products = []*Product{}
	}

	return products, nil
}

func (s *DefaultProductService) GetByCategoryID(ctx context.Context, id string) ([]*Product, error) {
	products, err := s.repo.GetByCategoryID(ctx, id)
	if err != nil {
		return nil, err
	}
	if products == nil {
		products = []*Product{}
	}

	return products, nil
}

func (s *DefaultProductService) Update(ctx context.Context, id string, input *UpdateProductInput) (*Product, error) {
	if input == nil || (input.Name == nil && input.Price == nil && input.CategoryID == nil && input.Stock == nil) {
		return nil, apperr.Invalid("nothing to update")
	}

	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, apperr.Invalid("name cannot be empty")
		}
		input.Name = &name
	}
	if input.Price != nil && *input.Price < 0 {
		return nil, apperr.Invalid("price cannot be negative")
	}
	if input.Stock != nil && *input.Stock < 0 {
		return nil, apperr.Invalid("stock cannot be negative")
	}
	if input.CategoryID != nil {
		if _, err := s.categoryGetter.GetByID(ctx, *input.CategoryID); err != nil {
			return nil, apperr.NotFoundAs(err, "category")
		}
	}

	product, err := s.repo.Update(ctx, id, input)
	if err != nil {
		return nil, apperr.NotFound(err)
	}

	return product, nil
}

// DecrementStock removes qty from stock. It fails with ErrInsufficientStock
// if the product doesn't have enough (or doesn't exist).
func (s *DefaultProductService) DecrementStock(ctx context.Context, id string, qty int) error {
	if qty <= 0 {
		return apperr.Invalid("quantity must be greater than 0")
	}

	err := s.repo.AdjustStock(ctx, id, -qty)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return apperr.ErrInsufficientStock
	}
	return err
}

// IncrementStock puts qty back into stock.
func (s *DefaultProductService) IncrementStock(ctx context.Context, id string, qty int) error {
	if qty <= 0 {
		return apperr.Invalid("quantity must be greater than 0")
	}

	err := s.repo.AdjustStock(ctx, id, qty)
	if err != nil {
		return apperr.NotFound(err)
	}
	return nil
}

func (s *DefaultProductService) Delete(ctx context.Context, id string) error {
	err := s.repo.Delete(ctx, id)
	if err != nil {
		return apperr.NotFound(err)
	}

	return nil
}
