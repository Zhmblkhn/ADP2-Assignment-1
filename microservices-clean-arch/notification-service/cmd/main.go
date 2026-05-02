package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"notification-service/messaging/rabbitmq"
	"notification-service/usecase"
)

func main() {
	rabbitURL := getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/")

	// -----------------------------------------------------------------------
	// Wire the application
	// -----------------------------------------------------------------------
	notificationUC := usecase.NewNotificationUsecase()

	consumer, err := rabbitmq.NewConsumer(rabbitURL, notificationUC)
	if err != nil {
		log.Fatalf("init RabbitMQ consumer: %v", err)
	}
	defer func() {
		log.Println("[Notification] closing RabbitMQ connection …")
		if err := consumer.Close(); err != nil {
			log.Printf("[Notification] close error: %v", err)
		}
	}()

	// -----------------------------------------------------------------------
	// Graceful shutdown: cancel the consumer context on SIGINT / SIGTERM
	// -----------------------------------------------------------------------
	ctx, cancel := context.WithCancel(context.Background())

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		sig := <-quit
		log.Printf("[Notification] received signal %v – initiating shutdown …", sig)
		cancel() // signals Consume() to exit its loop
	}()

	// -----------------------------------------------------------------------
	// Block in the consumer loop until the context is cancelled
	// -----------------------------------------------------------------------
	if err := consumer.Consume(ctx); err != nil {
		log.Printf("[Notification] consumer exited with error: %v", err)
	}

	log.Println("[Notification] service stopped cleanly")
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
