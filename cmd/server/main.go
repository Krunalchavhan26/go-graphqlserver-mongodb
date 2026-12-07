package main

import (
	"context"
	"log"

	"github.com/krunalchavhan26/go-graphqlserver-mongodb/internal/config"
	"github.com/krunalchavhan26/go-graphqlserver-mongodb/internal/db"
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

	log.Println("Application started!")
}
