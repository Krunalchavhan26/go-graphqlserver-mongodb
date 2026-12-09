package main

import (
	"context"
	"log"

	"github.com/krunalchavhan26/go-graphqlserver-mongodb/internal/categories"
	"github.com/krunalchavhan26/go-graphqlserver-mongodb/internal/config"
	"github.com/krunalchavhan26/go-graphqlserver-mongodb/internal/db"
	"github.com/krunalchavhan26/go-graphqlserver-mongodb/internal/orders"
	"github.com/krunalchavhan26/go-graphqlserver-mongodb/internal/products"
	"github.com/krunalchavhan26/go-graphqlserver-mongodb/internal/users"
)

func main() {
	cfg := config.LoadConfig()

	client, err := db.Connect(cfg.Mongodb_Url)
	if err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}

	defer func() {
		if err := client.Disconnect(context.Background()); err != nil {
			log.Fatal("Failed to disconnect from MongoDB:", err)
		}
	}()

	db := client.Database(cfg.Database_Name)

	// Repositories
	userRepo := users.NewUserRepository(db)
	categoryRepo := categories.NewCategoryRepository(db)
	productRepo := products.NewProductRepository(db)
	orderRepo := orders.NewOrderRepository(db)

	// Services (order matters: products needs categories, orders needs users and products)
	userService := users.NewUserService(userRepo)
	categoryService := categories.NewCategoryService(categoryRepo)
	productService := products.NewProductService(productRepo, categoryService)
	orderService := orders.NewOrderService(orderRepo, userService, productService)

	// TODO: pass these to graph.Resolver when the GraphQL server is set up
	_ = orderService

	log.Println("Application started!")
}
