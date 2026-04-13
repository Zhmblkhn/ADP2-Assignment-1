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

	// REST API
	handler := paymenthttp.NewHandler(paymentUsecase)
	router := app.NewRouter(handler)

	// gRPC server запускаем параллельно
	go runGRPCServer(cfg.GRPCPort, paymentUsecase)

	log.Printf("payment-service HTTP listening on :%s", cfg.AppPort)
	if err := router.Run(":" + cfg.AppPort); err != nil {
		log.Fatal(err)
	}
}
