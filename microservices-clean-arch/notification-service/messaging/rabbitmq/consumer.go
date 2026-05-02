// Package rabbitmq provides the RabbitMQ consumer for the notification service.
// It is pure infrastructure – business logic lives in the usecase package.
package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"notification-service/domain"
	"notification-service/usecase"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	// Main exchange where payment-service publishes events.
	exchangeName = "payment.events"
	routingKey   = "payment.completed"

	// Durable queue the notification service consumes from.
	queueName = "payment.completed"

	// Dead-Letter Exchange – messages NACKed with requeue=false land here.
	dlxName = "payment.events.dlx"
	dlqName = "payment.completed.dlq"
)

// Consumer wraps an AMQP connection and exposes a blocking Consume loop.
type Consumer struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	uc      *usecase.NotificationUsecase
}

// NewConsumer dials RabbitMQ, declares the full topology (exchange, DLX, queues,
// bindings) and returns a ready-to-use Consumer.
func NewConsumer(url string, uc *usecase.NotificationUsecase) (*Consumer, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("rabbitmq dial: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("open channel: %w", err)
	}

	// Limit unacknowledged messages to 1 so we process one at a time.
	// Increase prefetchCount for higher throughput if needed.
	if err := ch.Qos(1, 0, false); err != nil {
		ch.Close()
		conn.Close()
		return nil, fmt.Errorf("set QoS: %w", err)
	}

	if err := declareTopology(ch); err != nil {
		ch.Close()
		conn.Close()
		return nil, err
	}

	log.Printf("[RabbitMQ] consumer topology ready – queue=%q dlq=%q", queueName, dlqName)
	return &Consumer{conn: conn, channel: ch, uc: uc}, nil
}

// declareTopology creates all exchanges, queues and bindings idempotently.
// Re-running against an already-configured broker is safe.
func declareTopology(ch *amqp.Channel) error {
	// 1. Main topic exchange
	if err := ch.ExchangeDeclare(exchangeName, "topic", true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare exchange %q: %w", exchangeName, err)
	}

	// 2. Dead-Letter Exchange (fanout – all dead-lettered messages go to DLQ)
	if err := ch.ExchangeDeclare(dlxName, "fanout", true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare DLX %q: %w", dlxName, err)
	}

	// 3. Main durable queue with DLX configured via x-arguments.
	//    Messages that are NACKed with requeue=false are forwarded to dlxName.
	_, err := ch.QueueDeclare(
		queueName,
		true,  // durable  – survives broker restart
		false, // auto-delete
		false, // exclusive
		false, // no-wait
		amqp.Table{
			// BONUS: Dead-Letter Exchange configuration
			"x-dead-letter-exchange": dlxName,
		},
	)
	if err != nil {
		return fmt.Errorf("declare queue %q: %w", queueName, err)
	}

	// 4. Bind the main queue to the topic exchange using the routing key.
	if err := ch.QueueBind(queueName, routingKey, exchangeName, false, nil); err != nil {
		return fmt.Errorf("bind queue %q: %w", queueName, err)
	}

	// 5. Dead-Letter Queue – receives messages forwarded by the DLX.
	_, err = ch.QueueDeclare(dlqName, true, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("declare DLQ %q: %w", dlqName, err)
	}

	// 6. Bind the DLQ to the DLX (fanout – no routing key needed).
	if err := ch.QueueBind(dlqName, "", dlxName, false, nil); err != nil {
		return fmt.Errorf("bind DLQ %q: %w", dlqName, err)
	}

	return nil
}

// Consume starts a blocking loop that processes messages until ctx is cancelled.
// It implements manual ACK, idempotency via the use-case, and DLQ routing via NACK.
func (c *Consumer) Consume(ctx context.Context) error {
	// autoAck=false → we control ACK/NACK manually.
	deliveries, err := c.channel.ConsumeWithContext(
		ctx,
		queueName,
		"notification-service", // consumer tag
		false,                  // autoAck = DISABLED (manual ACK required)
		false,                  // exclusive
		false,                  // no-local
		false,                  // no-wait
		nil,
	)
	if err != nil {
		return fmt.Errorf("start consuming: %w", err)
	}

	log.Printf("[Notification] waiting for messages on queue %q …", queueName)

	for {
		select {
		case <-ctx.Done():
			log.Println("[Notification] context cancelled – stopping consumer")
			return nil

		case delivery, ok := <-deliveries:
			if !ok {
				log.Println("[Notification] delivery channel closed – stopping consumer")
				return nil
			}

			c.handleDelivery(delivery)
		}
	}
}

// handleDelivery decodes one AMQP delivery and delegates to the use-case.
// It is responsible for all ACK / NACK decisions.
func (c *Consumer) handleDelivery(d amqp.Delivery) {
	// Use the AMQP MessageId header for idempotency; fall back to DeliveryTag.
	messageID := d.MessageId
	if messageID == "" {
		messageID = fmt.Sprintf("delivery-%d", d.DeliveryTag)
		log.Printf("[WARN] message missing MessageId – using delivery tag as fallback: %s", messageID)
	}

	// Decode payload
	var event domain.PaymentCompletedEvent
	if err := json.Unmarshal(d.Body, &event); err != nil {
		log.Printf("[ERROR] malformed message body (tag=%d): %v – NACKing to DLQ", d.DeliveryTag, err)
		// Un-parseable messages cannot be retried; send to DLQ.
		_ = d.Nack(false, false) // requeue=false → goes to DLX → DLQ
		return
	}

	// Delegate to use-case
	processed, err := c.uc.Handle(messageID, event)

	switch {
	case err == usecase.ErrPermanentFailure:
		// BONUS: status=="FAILED_SIMULATION" → NACK with requeue=false → DLQ
		log.Printf("[Notification] permanent failure for order=%s – NACKing to DLQ", event.OrderID)
		_ = d.Nack(false, false) // requeue=false

	case err != nil:
		// Transient error – requeue so another worker can retry.
		log.Printf("[ERROR] transient error processing order=%s: %v – requeuing", event.OrderID, err)
		_ = d.Nack(false, true) // requeue=true

	case !processed:
		// Duplicate message – ACK without processing to clear from queue.
		log.Printf("[Notification] duplicate message_id=%s – skipping and ACKing", messageID)
		_ = d.Ack(false)

	default:
		// Successfully processed – ACK AFTER the side-effect (log + store).
		_ = d.Ack(false)
	}
}

// Close releases the channel and connection.
func (c *Consumer) Close() error {
	if err := c.channel.Close(); err != nil {
		return fmt.Errorf("close channel: %w", err)
	}
	if err := c.conn.Close(); err != nil {
		return fmt.Errorf("close connection: %w", err)
	}
	return nil
}
