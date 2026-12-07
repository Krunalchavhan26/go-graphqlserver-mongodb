package db

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

func Connect(mongodbUrl string) (*mongo.Client, error) {

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(mongodbUrl))
	if err != nil {
		log.Printf("db.Connect: %v", err)
		return nil, err
	}

	// Test the connection
	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		log.Printf("db.Ping: %v", err)
		return nil, err
	}

	log.Println("Connected to MongoDB!")
	return client, nil
}
