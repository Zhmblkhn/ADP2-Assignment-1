// Package usecase contains the application logic for the notification service.
package usecase

import (
	"fmt"
	"notification-service/domain"
	"sync"
)

// ErrPermanentFailure signals that the message must be dead-lettered (NACK,
// requeue=false). The consumer layer maps this error to a broker NACK.
var ErrPermanentFailure = fmt.Errorf("permanent processing failure – dead-letter this message")

// NotificationUsecase handles notification delivery with idempotency.
type NotificationUsecase struct {
	mu           sync.Mutex
	processedIDs map[string]struct{} // in-memory idempotency store
}

// NewNotificationUsecase creates a ready-to-use use-case instance.
func NewNotificationUsecase() *NotificationUsecase {
	return &NotificationUsecase{
		processedIDs: make(map[string]struct{}),
	}
}

// Handle processes a payment.completed event exactly once per message ID.
//
// Returns:
//   - (true,  nil)                  → new message, processed successfully → ACK
//   - (false, nil)                  → duplicate message, already processed  → ACK (skip)
//   - (false, ErrPermanentFailure)  → status=="FAILED_SIMULATION"          → NACK, no requeue → DLQ
func (u *NotificationUsecase) Handle(messageID string, event domain.PaymentCompletedEvent) (processed bool, err error) {
	// ------------------------------------------------------------------
	// BONUS – Simulate a permanent failure so the message goes to the DLQ
	// ------------------------------------------------------------------
	if event.Status == "FAILED_SIMULATION" {
		return false, ErrPermanentFailure
	}

	// ------------------------------------------------------------------
	// Idempotency check (thread-safe)
	// ------------------------------------------------------------------
	u.mu.Lock()
	defer u.mu.Unlock()

	if _, seen := u.processedIDs[messageID]; seen {
		// Duplicate – skip silently and ACK so the broker clears the message.
		return false, nil
	}

	// ------------------------------------------------------------------
	// Core notification logic
	// ------------------------------------------------------------------
	fmt.Printf("[Notification] Sent email to %s for Order #%s. Amount: $%d\n",
		event.CustomerEmail,
		event.OrderID,
		event.Amount,
	)

	// Mark as processed AFTER the side-effect so a crash during Printf
	// doesn't cause a silent skip on the next delivery attempt.
	u.processedIDs[messageID] = struct{}{}

	return true, nil
}
