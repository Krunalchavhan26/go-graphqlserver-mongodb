package orders

import (
	"context"

	"github.com/krunalchavhan26/go-graphqlserver-mongodb/internal/apperr"
	"github.com/krunalchavhan26/go-graphqlserver-mongodb/internal/products"
	"github.com/krunalchavhan26/go-graphqlserver-mongodb/internal/users"
)

type OrderService interface {
	Create(ctx context.Context, userID string, productIDs []string) (*Order, error)
	GetByID(ctx context.Context, id string) (*Order, error)
	GetAll(ctx context.Context) ([]*Order, error)
	GetByUserID(ctx context.Context, id string) ([]*Order, error)
	Update(ctx context.Context, id string, input *UpdateOrderInput) (*Order, error)
	Delete(ctx context.Context, id string) error
}

// Narrow views of the other modules.
// users.DefaultUserService and products.DefaultProductService satisfy them.
type UserGetter interface {
	GetByID(ctx context.Context, id string) (*users.User, error)
}

type ProductGetter interface {
	GetByIDs(ctx context.Context, ids []string) ([]*products.Product, error)
	DecrementStock(ctx context.Context, id string, qty int) error
	IncrementStock(ctx context.Context, id string, qty int) error
}

type DefaultOrderService struct {
	repo          OrderRepository
	userGetter    UserGetter
	productGetter ProductGetter
}

func NewOrderService(repo OrderRepository, userGetter UserGetter, productGetter ProductGetter) *DefaultOrderService {
	return &DefaultOrderService{
		repo:          repo,
		userGetter:    userGetter,
		productGetter: productGetter,
	}
}

// Create places an order. A product ID that appears more than once counts as
// that quantity. Stock is removed for each product; if any step fails, the
// stock already removed is put back.
func (s *DefaultOrderService) Create(ctx context.Context, userID string, productIDs []string) (*Order, error) {
	if len(productIDs) == 0 {
		return nil, apperr.Invalid("an order needs at least one product")
	}

	if _, err := s.userGetter.GetByID(ctx, userID); err != nil {
		return nil, apperr.NotFoundAs(err, "user")
	}

	quantity := make(map[string]int, len(productIDs))
	unique := make([]string, 0, len(productIDs))
	for _, id := range productIDs {
		if quantity[id] == 0 {
			unique = append(unique, id)
		}
		quantity[id]++
	}

	found, err := s.productGetter.GetByIDs(ctx, unique)
	if err != nil {
		return nil, err
	}
	if len(found) != len(unique) {
		return nil, apperr.NotFoundAs(apperr.ErrNotFound, "product")
	}

	var total float64
	for _, product := range found {
		qty := quantity[product.ID]
		if product.Stock < qty {
			return nil, apperr.ErrInsufficientStock
		}
		total += product.Price * float64(qty)
	}

	// Remove stock one product at a time. Remember what was removed so it
	// can be put back if a later product or the order insert fails.
	decremented := make([]string, 0, len(unique))
	restore := func() {
		for _, id := range decremented {
			_ = s.productGetter.IncrementStock(ctx, id, quantity[id])
		}
	}

	for _, id := range unique {
		if err := s.productGetter.DecrementStock(ctx, id, quantity[id]); err != nil {
			restore()
			return nil, err
		}
		decremented = append(decremented, id)
	}

	order, err := s.repo.Create(ctx, &Order{
		UserID:     userID,
		ProductIDs: productIDs,
		Total:      total,
		Status:     StatusPending,
	})
	if err != nil {
		restore()
		return nil, err
	}

	return order, nil
}

func (s *DefaultOrderService) GetByID(ctx context.Context, id string) (*Order, error) {
	order, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, apperr.NotFound(err)
	}
	if order == nil {
		return nil, apperr.ErrNotFound
	}

	return order, nil
}

func (s *DefaultOrderService) GetAll(ctx context.Context) ([]*Order, error) {
	orders, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	if orders == nil {
		orders = []*Order{}
	}

	return orders, nil
}

func (s *DefaultOrderService) GetByUserID(ctx context.Context, id string) ([]*Order, error) {
	orders, err := s.repo.GetByUserID(ctx, id)
	if err != nil {
		return nil, err
	}
	if orders == nil {
		orders = []*Order{}
	}

	return orders, nil
}

func (s *DefaultOrderService) Update(ctx context.Context, id string, input *UpdateOrderInput) (*Order, error) {
	if input == nil || input.Status == nil {
		return nil, apperr.Invalid("nothing to update")
	}

	switch *input.Status {
	case StatusPending, StatusShipped, StatusDelivered, StatusCancelled:
	default:
		return nil, apperr.Invalid("status must be one of PENDING, SHIPPED, DELIVERED, CANCELLED")
	}

	order, err := s.repo.Update(ctx, id, input)
	if err != nil {
		return nil, apperr.NotFound(err)
	}

	return order, nil
}

func (s *DefaultOrderService) Delete(ctx context.Context, id string) error {
	err := s.repo.Delete(ctx, id)
	if err != nil {
		return apperr.NotFound(err)
	}

	return nil
}
