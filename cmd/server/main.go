package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/krunalchavhan26/go-graphqlserver-mongodb/internal/categories"
	"github.com/krunalchavhan26/go-graphqlserver-mongodb/internal/config"
	"github.com/krunalchavhan26/go-graphqlserver-mongodb/internal/db"
	"github.com/krunalchavhan26/go-graphqlserver-mongodb/internal/graph"
	"github.com/krunalchavhan26/go-graphqlserver-mongodb/internal/graph/generated"
	"github.com/krunalchavhan26/go-graphqlserver-mongodb/internal/middleware"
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
			log.Println("Failed to disconnect from MongoDB:", err)
		}
	}()

	database := client.Database(cfg.Database_Name)

	// Repositories
	userRepo := users.NewUserRepository(database)
	categoryRepo := categories.NewCategoryRepository(database)
	productRepo := products.NewProductRepository(database)
	orderRepo := orders.NewOrderRepository(database)

	// Services (order matters: products needs categories, orders needs users and products)
	userService := users.NewUserService(userRepo)
	categoryService := categories.NewCategoryService(categoryRepo)
	productService := products.NewProductService(productRepo, categoryService)
	orderService := orders.NewOrderService(orderRepo, userService, productService)

	resolver := &graph.Resolver{
		UserService:     userService,
		CategoryService: categoryService,
		ProductService:  productService,
		OrderService:    orderService,
	}

	graphqlServer := handler.NewDefaultServer(generated.NewExecutableSchema(generated.Config{
		Resolvers: resolver,
	}))
	graphqlServer.AroundResponses(middleware.LogOperation)

	mux := http.NewServeMux()

	mux.Handle("GET /{$}", playground.Handler("GraphQL playground", "/query"))
	mux.Handle("/query", graphqlServer)

	srv := http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      mux,
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 30,
		IdleTimeout:  time.Second * 60,
	}

	log.Printf("Server is listening on %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		// Printf + return (not Fatalf) so the deferred Disconnect still runs.
		log.Printf("server failed: %v", err)
		return
	}
}
