package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Mongodb_Url string
	Env         string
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

	return &Config{
		Mongodb_Url: mongodbUrl,
		Env:         env,
	}

}
