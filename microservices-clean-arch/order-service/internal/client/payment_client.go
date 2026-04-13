package client

import (
	"context"
	"fmt"
	"io"
	"order-service/repository"
	"time"

	paymentpb "order-service/proto/paymentpb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type PaymentClient struct {
	conn   *grpc.ClientConn
	client paymentpb.PaymentServiceClient
}

func NewPaymentClient(grpcAddress string) (repository.PaymentGateway, error) {
	conn, err := grpc.Dial(
		grpcAddress,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("connect to payment grpc server: %w", err)
	}

	return &PaymentClient{
		conn:   conn,
		client: paymentpb.NewPaymentServiceClient(conn),
	}, nil
}

func (p *PaymentClient) CreatePayment(
	ctx context.Context,
	req repository.CreatePaymentRequest,
) (*repository.PaymentResult, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	resp, err := p.client.CreatePayment(ctx, &paymentpb.CreatePaymentRequest{
		OrderId: req.OrderID,
		Amount:  req.Amount,
	})
	if err != nil {
		return nil, err
	}

	return &repository.PaymentResult{
		ID:            resp.GetId(),
		OrderID:       resp.GetOrderId(),
		TransactionID: resp.GetTransactionId(),
		Amount:        resp.GetAmount(),
		Status:        resp.GetStatus(),
	}, nil
}

func (p *PaymentClient) Close() error {
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}

type OrderStatusUpdate struct {
	OrderID       string
	PaymentID     string
	TransactionID string
	Status        string
	Amount        int64
	Message       string
	UpdatedAt     string
}

func (p *PaymentClient) SubscribeToOrderUpdates(
	ctx context.Context,
	orderID string,
) (<-chan OrderStatusUpdate, <-chan error) {
	updatesCh := make(chan OrderStatusUpdate)
	errCh := make(chan error, 1)

	stream, err := p.client.SubscribeToOrderUpdates(ctx, &paymentpb.OrderRequest{
		OrderId: orderID,
	})
	if err != nil {
		errCh <- err
		close(updatesCh)
		close(errCh)
		return updatesCh, errCh
	}

	go func() {
		defer close(updatesCh)
		defer close(errCh)

		for {
			resp, err := stream.Recv()
			if err == io.EOF {
				return
			}
			if err != nil {
				errCh <- err
				return
			}

			updatesCh <- OrderStatusUpdate{
				OrderID:       resp.GetOrderId(),
				PaymentID:     resp.GetPaymentId(),
				TransactionID: resp.GetTransactionId(),
				Status:        resp.GetStatus(),
				Amount:        resp.GetAmount(),
				Message:       resp.GetMessage(),
				UpdatedAt:     resp.GetUpdatedAt(),
			}
		}
	}()

	return updatesCh, errCh
}
