package main

import (
	"context"
	"log"
	"order-service/app"
	"order-service/internal/client"
	"order-service/internal/config"
	postgresrepo "order-service/internal/repository/postgres"
	orderhttp "order-service/transport/http"
	"order-service/usecase"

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

	orderRepo := postgresrepo.NewOrderRepository(pool)

	paymentGateway, err := client.NewPaymentClient(cfg.PaymentGRPCAddress)
	if err != nil {
		log.Fatalf("create payment grpc client: %v", err)
	}

	orderUsecase := usecase.NewOrderUsecase(orderRepo, paymentGateway)
	handler := orderhttp.NewHandler(orderUsecase)
	router := app.NewRouter(handler)

	log.Printf("order-service listening on :%s", cfg.AppPort)
	if err := router.Run(":" + cfg.AppPort); err != nil {
		log.Fatal(err)
	}
}
