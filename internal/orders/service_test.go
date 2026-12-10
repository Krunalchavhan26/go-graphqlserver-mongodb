package orders

import (
	"context"
	"errors"
	"testing"

	"github.com/krunalchavhan26/go-graphqlserver-mongodb/internal/apperr"
	"github.com/krunalchavhan26/go-graphqlserver-mongodb/internal/products"
	"github.com/krunalchavhan26/go-graphqlserver-mongodb/internal/users"
)

type fakeUsers struct{ exists bool }

func (f fakeUsers) GetByID(ctx context.Context, id string) (*users.User, error) {
	if !f.exists {
		return nil, apperr.ErrNotFound
	}
	return &users.User{ID: id}, nil
}

type fakeProducts struct{ items map[string]*products.Product }

func (f fakeProducts) GetByIDs(ctx context.Context, ids []string) ([]*products.Product, error) {
	var out []*products.Product
	for _, id := range ids {
		if p, ok := f.items[id]; ok {
			out = append(out, p)
		}
	}
	return out, nil
}

func (f fakeProducts) DecrementStock(ctx context.Context, id string, qty int) error {
	p, ok := f.items[id]
	if !ok || p.Stock < qty {
		return apperr.ErrInsufficientStock
	}
	p.Stock -= qty
	return nil
}

func (f fakeProducts) IncrementStock(ctx context.Context, id string, qty int) error {
	if p, ok := f.items[id]; ok {
		p.Stock += qty
	}
	return nil
}

type fakeRepo struct{ OrderRepository }

func (fakeRepo) Create(ctx context.Context, o *Order) (*Order, error) { return o, nil }

func newTestService(userExists bool) *DefaultOrderService {
	return NewOrderService(
		fakeRepo{},
		fakeUsers{exists: userExists},
		fakeProducts{items: map[string]*products.Product{
			"p1": {ID: "p1", Price: 10, Stock: 5},
			"p2": {ID: "p2", Price: 2.5, Stock: 1},
		}},
	)
}

func TestCreate(t *testing.T) {
	ctx := context.Background()

	t.Run("sums totals and counts duplicates as quantity", func(t *testing.T) {
		order, err := newTestService(true).Create(ctx, "u1", []string{"p1", "p1", "p2"})
		if err != nil {
			t.Fatal(err)
		}
		if order.Total != 22.5 {
			t.Errorf("total = %v, want 22.5", order.Total)
		}
		if order.Status != StatusPending {
			t.Errorf("status = %q, want %q", order.Status, StatusPending)
		}
	})

	tests := []struct {
		name       string
		userExists bool
		ids        []string
		want       error
	}{
		{"no products", true, nil, apperr.ErrInvalidInput},
		{"unknown user", false, []string{"p1"}, apperr.ErrNotFound},
		{"unknown product", true, []string{"p1", "nope"}, apperr.ErrNotFound},
		{"not enough stock", true, []string{"p2", "p2"}, apperr.ErrInsufficientStock},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := newTestService(tt.userExists).Create(ctx, "u1", tt.ids)
			if !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestUpdateRejectsInvalidStatus(t *testing.T) {
	bad := Status("banana")
	tests := []struct {
		name  string
		input *UpdateOrderInput
	}{
		{"nil input", nil},
		{"no status", &UpdateOrderInput{}},
		{"unknown status", &UpdateOrderInput{Status: &bad}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := newTestService(true).Update(context.Background(), "o1", tt.input)
			if !errors.Is(err, apperr.ErrInvalidInput) {
				t.Errorf("err = %v, want ErrInvalidInput", err)
			}
		})
	}
}
