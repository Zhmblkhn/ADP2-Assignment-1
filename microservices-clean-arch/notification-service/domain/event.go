// Package domain contains the core types for the notification service.
package domain

// PaymentCompletedEvent is the canonical in-process representation of a
// payment.completed message received from the broker.
type PaymentCompletedEvent struct {
	OrderID       string `json:"order_id"`
	Amount        int64  `json:"amount"`
	CustomerEmail string `json:"customer_email"`
	Status        string `json:"status"`
}
