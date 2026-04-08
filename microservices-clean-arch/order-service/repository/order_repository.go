package repository

import (
	"context"
	"order-service/domain"
)

type OrderRepository interface {
	Create(ctx context.Context, order *domain.Order) error
	GetByID(ctx context.Context, id string) (*domain.Order, error)
	UpdateStatus(ctx context.Context, id string, status domain.OrderStatus) error
	FindByCustomerID(ctx context.Context, customerID string) ([]*domain.Order, error)
}
