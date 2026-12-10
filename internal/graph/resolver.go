package graph

import (
	"github.com/krunalchavhan26/go-graphqlserver-mongodb/internal/categories"
	"github.com/krunalchavhan26/go-graphqlserver-mongodb/internal/orders"
	"github.com/krunalchavhan26/go-graphqlserver-mongodb/internal/products"
	"github.com/krunalchavhan26/go-graphqlserver-mongodb/internal/users"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require
// here.

type Resolver struct {
	UserService     users.UserService
	CategoryService categories.CategoryService
	ProductService  products.ProductService
	OrderService    orders.OrderService
}
