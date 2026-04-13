package config

import (
	"log"
	"os"
)

type Config struct {
	AppPort            string
	DatabaseURL        string
	PaymentGRPCAddress string
}

func Load() Config {
	cfg := Config{
		AppPort:            getEnv("APP_PORT", "8080"),
		DatabaseURL:        getEnv("DATABASE_URL", "postgres://postgres:Zhmblkhn2627@localhost:5432/order_db?sslmode=disable"),
		PaymentGRPCAddress: getEnv("PAYMENT_GRPC_ADDRESS", "localhost:50051"),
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
