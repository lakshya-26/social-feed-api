package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	MongoURI   string
	ServerPort string
	JWTSecret  string
}

func Load() (*Config, error) {
	godotenv.Load()

	return &Config{
		MongoURI:   os.Getenv("MONGODB_URI"),
		ServerPort: os.Getenv("SERVER_PORT"),
		JWTSecret:  os.Getenv("JWT_SECRET"),
	}, nil
}