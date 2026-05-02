package config

import (
	"log"
	"os"
)

type Config struct {
	AppPort     string
	GRPCPort    string
	DatabaseURL string
	RabbitMQURL string
}

func Load() Config {
	cfg := Config{
		AppPort:     getEnv("APP_PORT", "8081"),
		GRPCPort:    getEnv("GRPC_PORT", "50051"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://postgres:Zhmblkhn2627@localhost:5432/payment_db?sslmode=disable"),
		RabbitMQURL: getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
	}

	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	return cfg
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
