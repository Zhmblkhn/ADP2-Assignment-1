// Package rabbitmq provides the RabbitMQ-backed implementation of the
// messaging.EventPublisher port defined in the payment-service domain.
package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"payment-service/messaging"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	exchangeName = "payment.events" // topic exchange
	routingKey   = "payment.completed"

	// Dead-Letter Exchange – queues declare this so un-routable / rejected
	// messages are forwarded automatically.
	dlxName = "payment.events.dlx"
)

// Publisher is the RabbitMQ concrete implementation of messaging.EventPublisher.
type Publisher struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

// NewPublisher dials RabbitMQ, declares the exchange topology once, and
// returns a ready-to-use Publisher.
// url example: "amqp://guest:guest@rabbitmq:5672/"
func NewPublisher(url string) (*Publisher, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("rabbitmq dial: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("rabbitmq open channel: %w", err)
	}

	// Declare the main topic exchange (idempotent).
	if err := ch.ExchangeDeclare(
		exchangeName,
		"topic", // type
		true,    // durable
		false,   // auto-delete
		false,   // internal
		false,   // no-wait
		nil,
	); err != nil {
		ch.Close()
		conn.Close()
		return nil, fmt.Errorf("declare exchange %q: %w", exchangeName, err)
	}

	// Declare the Dead-Letter Exchange so the consumer can route failed
	// messages there (BONUS requirement).
	if err := ch.ExchangeDeclare(
		dlxName,
		"fanout",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		ch.Close()
		conn.Close()
		return nil, fmt.Errorf("declare DLX %q: %w", dlxName, err)
	}

	log.Printf("[RabbitMQ] publisher ready – exchange=%q dlx=%q", exchangeName, dlxName)

	return &Publisher{conn: conn, channel: ch}, nil
}

// PublishPaymentCompleted serialises event to JSON and publishes it with
// mandatory=false (exchange is responsible for routing to bound queues).
// The method respects the provided context deadline.
func (p *Publisher) PublishPaymentCompleted(ctx context.Context, event messaging.PaymentEvent) error {
	body, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal payment event: %w", err)
	}

	msg := amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent, // survive broker restarts
		Timestamp:    time.Now().UTC(),
		Body:         body,
	}

	if err := p.channel.PublishWithContext(
		ctx,
		exchangeName,
		routingKey,
		false, // mandatory
		false, // immediate
		msg,
	); err != nil {
		return fmt.Errorf("publish payment.completed: %w", err)
	}

	log.Printf("[RabbitMQ] published payment.completed for order_id=%s status=%s",
		event.OrderID, event.Status)
	return nil
}

// Close closes the channel and connection in the correct order.
func (p *Publisher) Close() error {
	if err := p.channel.Close(); err != nil {
		return fmt.Errorf("close rabbitmq channel: %w", err)
	}
	if err := p.conn.Close(); err != nil {
		return fmt.Errorf("close rabbitmq connection: %w", err)
	}
	return nil
}
