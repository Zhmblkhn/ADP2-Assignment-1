// Package messaging defines the outbound messaging port for the payment service.
// All concrete broker implementations (RabbitMQ, Kafka, …) must satisfy this
// interface so that the UseCase layer stays broker-agnostic.
package messaging

import "context"

// PaymentEvent is the canonical payload published after a payment is recorded.
// It maps 1-to-1 to the JSON body placed on the broker.
type PaymentEvent struct {
	OrderID       string `json:"order_id"`
	Amount        int64  `json:"amount"`
	CustomerEmail string `json:"customer_email"`
	Status        string `json:"status"`
}

// EventPublisher is the outbound port every UseCase uses to emit events.
// Implementations live in the infrastructure layer (e.g. messaging/rabbitmq).
type EventPublisher interface {
	// PublishPaymentCompleted sends a payment.completed event.
	// Callers are responsible for providing a context with an appropriate
	// deadline; the method must honour context cancellation.
	PublishPaymentCompleted(ctx context.Context, event PaymentEvent) error

	// Close releases the underlying broker connection gracefully.
	// Should be called once during application shutdown.
	Close() error
}
