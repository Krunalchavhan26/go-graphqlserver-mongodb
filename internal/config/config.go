package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Mongodb_Url   string
	Env           string
	Database_Name string
	Port          string
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	env := os.Getenv("ENV")
	if env == "" {
		panic("ENV is required")
	}

	mongodbUrl := os.Getenv("MONGODB_URL")
	if mongodbUrl == "" {
		panic("MONGODB_URL is required")
	}

	databaseName := os.Getenv("DATABASE_NAME")
	if databaseName == "" {
		panic("DATABASE_NAME is required")
	}

	port := os.Getenv("PORT")
	if port == "" {
		panic("PORT is required")
	}

	return &Config{
		Mongodb_Url:   mongodbUrl,
		Env:           env,
		Database_Name: databaseName,
		Port:          port,
	}

}
