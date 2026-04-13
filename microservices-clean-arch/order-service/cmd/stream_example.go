package main

import (
	"context"
	"log"
	"order-service/internal/client"
	"time"
)

func exampleSubscribe() {
	pg, err := client.NewPaymentClient("localhost:50051")
	if err != nil {
		log.Printf("grpc client error: %v", err)
		return
	}

	paymentClient, ok := pg.(*client.PaymentClient)
	if !ok {
		log.Printf("type assertion failed")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	updatesCh, errCh := paymentClient.SubscribeToOrderUpdates(ctx, "your-order-id")

	for {
		select {
		case upd, ok := <-updatesCh:
			if !ok {
				updatesCh = nil
				continue
			}
			log.Printf("STREAM UPDATE: order=%s status=%s message=%s",
				upd.OrderID, upd.Status, upd.Message)

		case err, ok := <-errCh:
			if ok && err != nil {
				log.Printf("stream error: %v", err)
			}
			return
		}
	}
}
