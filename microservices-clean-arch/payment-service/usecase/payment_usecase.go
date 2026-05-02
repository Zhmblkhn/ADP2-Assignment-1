package usecase

import (
	"context"
	"errors"
	"fmt"
	"payment-service/domain"
	"payment-service/messaging"
	"payment-service/repository"

	"github.com/google/uuid"
)

var ErrPaymentNotFound = errors.New("payment not found")

type PaymentUsecase struct {
	paymentRepo    repository.PaymentRepository
	eventPublisher messaging.EventPublisher // outbound messaging port
}

func NewPaymentUsecase(paymentRepo repository.PaymentRepository, eventPublisher messaging.EventPublisher) *PaymentUsecase {
	return &PaymentUsecase{
		paymentRepo:    paymentRepo,
		eventPublisher: eventPublisher,
	}
}

type CreatePaymentInput struct {
	OrderID       string
	Amount        int64
	CustomerEmail string // forwarded in the domain event
}

func (u *PaymentUsecase) CreatePayment(ctx context.Context, input CreatePaymentInput) (*domain.Payment, error) {
	status := domain.PaymentStatusAuthorized
	if input.Amount > 100_000 {
		status = domain.PaymentStatusDeclined
	}

	payment := &domain.Payment{
		ID:            uuid.NewString(),
		OrderID:       input.OrderID,
		TransactionID: "txn-" + uuid.NewString(),
		Amount:        input.Amount,
		Status:        status,
	}

	if err := u.paymentRepo.Create(ctx, payment); err != nil {
		return nil, fmt.Errorf("create payment in db: %w", err)
	}

	event := messaging.PaymentEvent{
		OrderID:       payment.OrderID,
		Amount:        payment.Amount,
		CustomerEmail: input.CustomerEmail,
		Status:        string(payment.Status),
	}

	if err := u.eventPublisher.PublishPaymentCompleted(ctx, event); err != nil {
		fmt.Printf("[WARN] failed to publish payment event for order %s: %v\n",
			payment.OrderID, err)
	}

	return payment, nil
}

func (u *PaymentUsecase) GetPaymentByOrderID(ctx context.Context, orderID string) (*domain.Payment, error) {
	payment, err := u.paymentRepo.GetByOrderID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if payment == nil {
		return nil, ErrPaymentNotFound
	}
	return payment, nil
}

func (u *PaymentUsecase) ListPayments(ctx context.Context, status string) ([]domain.Payment, error) {
	return u.paymentRepo.ListByStatus(ctx, status)
}

func (u *PaymentUsecase) GetAllPayments(ctx context.Context) ([]domain.Payment, error) {
	return u.paymentRepo.GetAllPayments(ctx)
}
