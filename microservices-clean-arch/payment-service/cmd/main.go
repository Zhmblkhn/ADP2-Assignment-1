package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"payment-service/app"
	"payment-service/internal/config"
	postgresrepo "payment-service/internal/repository/postgres"
	"payment-service/messaging/rabbitmq"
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

	publisher, err := rabbitmq.NewPublisher(cfg.RabbitMQURL)
	if err != nil {
		log.Fatalf("connect rabbitmq: %v", err)
	}
	defer func() {
		log.Println("closing RabbitMQ connection …")
		if err := publisher.Close(); err != nil {
			log.Printf("rabbitmq close error: %v", err)
		}
	}()

	paymentRepo := postgresrepo.NewPaymentRepository(pool)
	paymentUsecase := usecase.NewPaymentUsecase(paymentRepo, publisher)
	handler := paymenthttp.NewHandler(paymentUsecase)
	router := app.NewRouter(handler)

	go runGRPCServer(cfg.GRPCPort, paymentUsecase)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("payment-service HTTP listening on :%s", cfg.AppPort)
		if err := router.Run(":" + cfg.AppPort); err != nil {
			log.Printf("HTTP server error: %v", err)
			quit <- syscall.SIGTERM // propagate to trigger shutdown
		}
	}()

	sig := <-quit
	log.Printf("received signal %v – shutting down payment-service …", sig)

	_, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	log.Println("payment-service stopped cleanly")
}
