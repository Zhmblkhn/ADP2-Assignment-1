package main

import (
	"context"
	"log"
	"payment-service/app"
	"payment-service/internal/config"
	postgresrepo "payment-service/internal/repository/postgres"
	paymenthttp "payment-service/transport/http"
	"payment-service/usecase"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	cfg := config.Load()

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	defer pool.Close()

	paymentRepo := postgresrepo.NewPaymentRepository(pool)
	paymentUsecase := usecase.NewPaymentUsecase(paymentRepo)
	handler := paymenthttp.NewHandler(paymentUsecase)
	router := app.NewRouter(handler)

	log.Printf("payment-service listening on :%s", cfg.AppPort)
	if err := router.Run(":" + cfg.AppPort); err != nil {
		log.Fatal(err)
	}
}
