package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	DatabaseURL string
}

func Load() Config {
	loadDotEnv()

	port := getEnv("PORT", "8080")
	databaseURL := getEnv("DATABASE_URL", "postgres://petstore:petstore@localhost:5432/pet_store?sslmode=disable")

	return Config{
		Port:        port,
		DatabaseURL: databaseURL,
	}
}

func loadDotEnv() {
	// Works when running from backend/: go run server.go
	if err := godotenv.Load(".env"); err == nil {
		return
	}

	// Works if running from project root in the future.
	if err := godotenv.Load("backend/.env"); err == nil {
		return
	}

	log.Println("No .env file found. Falling back to process environment/defaults.")
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
