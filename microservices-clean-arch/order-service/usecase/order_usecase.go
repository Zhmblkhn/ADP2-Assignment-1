package usecase

import (
	"context"
	"errors"
	"fmt"
	"order-service/domain"
	"order-service/repository"
	"time"

	"github.com/google/uuid"
)

var (
	ErrOrderNotFound      = errors.New("order not found")
	ErrOnlyPendingCancel  = errors.New("only pending orders can be cancelled")
	ErrPaidOrderNoCancel  = errors.New("paid orders cannot be cancelled")
	ErrPaymentUnavailable = errors.New("payment service unavailable")
)

type OrderUsecase struct {
	orderRepo      repository.OrderRepository
	paymentGateway repository.PaymentGateway
}

func NewOrderUsecase(orderRepo repository.OrderRepository, paymentGateway repository.PaymentGateway) *OrderUsecase {
	return &OrderUsecase{orderRepo: orderRepo, paymentGateway: paymentGateway}
}

type CreateOrderInput struct {
	CustomerID string
	ItemName   string
	Amount     int64
}

func (u *OrderUsecase) CreateOrder(ctx context.Context, input CreateOrderInput) (*domain.Order, error) {
	order := &domain.Order{
		ID:         uuid.NewString(),
		CustomerID: input.CustomerID,
		ItemName:   input.ItemName,
		Amount:     input.Amount,
		Status:     domain.OrderStatusPending,
		CreatedAt:  time.Now().UTC(),
	}

	if err := u.orderRepo.Create(ctx, order); err != nil {
		return nil, fmt.Errorf("create order: %w", err)
	}

	paymentResult, err := u.paymentGateway.CreatePayment(ctx, repository.CreatePaymentRequest{
		OrderID: order.ID,
		Amount:  order.Amount,
	})
	if err != nil {
		_ = u.orderRepo.UpdateStatus(ctx, order.ID, domain.OrderStatusFailed)
		order.Status = domain.OrderStatusFailed
		return order, ErrPaymentUnavailable
	}

	switch paymentResult.Status {
	case "Authorized":
		order.Status = domain.OrderStatusPaid
	case "Declined":
		order.Status = domain.OrderStatusFailed
	default:
		order.Status = domain.OrderStatusFailed
	}

	if err := u.orderRepo.UpdateStatus(ctx, order.ID, order.Status); err != nil {
		return nil, fmt.Errorf("update order status: %w", err)
	}

	return order, nil
}

func (u *OrderUsecase) GetOrder(ctx context.Context, id string) (*domain.Order, error) {
	order, err := u.orderRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, ErrOrderNotFound
	}
	return order, nil
}

func (u *OrderUsecase) CancelOrder(ctx context.Context, id string) (*domain.Order, error) {
	order, err := u.orderRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, ErrOrderNotFound
	}

	if order.Status == domain.OrderStatusPaid {
		return nil, ErrPaidOrderNoCancel
	}
	if order.Status != domain.OrderStatusPending {
		return nil, ErrOnlyPendingCancel
	}

	if err := u.orderRepo.UpdateStatus(ctx, id, domain.OrderStatusCancelled); err != nil {
		return nil, err
	}
	order.Status = domain.OrderStatusCancelled
	return order, nil
}

func (u *OrderUsecase) GetOrdersByCustomerID(ctx context.Context, customerID string) ([]*domain.Order, error) {
	return u.orderRepo.FindByCustomerID(ctx, customerID)
}
