package usecase

import (
	"context"
	"errors"
	"payment-service/domain"
	"payment-service/repository"

	"github.com/google/uuid"
)

var ErrPaymentNotFound = errors.New("payment not found")

type PaymentUsecase struct {
	paymentRepo repository.PaymentRepository
}

func NewPaymentUsecase(paymentRepo repository.PaymentRepository) *PaymentUsecase {
	return &PaymentUsecase{paymentRepo: paymentRepo}
}

type CreatePaymentInput struct {
	OrderID string
	Amount  int64
}

func (u *PaymentUsecase) CreatePayment(ctx context.Context, input CreatePaymentInput) (*domain.Payment, error) {
	status := domain.PaymentStatusAuthorized
	if input.Amount > 100000 {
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
		return nil, err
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
