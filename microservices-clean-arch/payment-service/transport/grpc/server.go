package grpc

import (
	"context"
	"io"
	"log"
	"payment-service/usecase"
	"time"

	paymentpb "payment-service/proto/paymentpb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type PaymentGRPCServer struct {
	paymentpb.UnimplementedPaymentServiceServer
	paymentUsecase *usecase.PaymentUsecase
}

func NewPaymentGRPCServer(paymentUsecase *usecase.PaymentUsecase) *PaymentGRPCServer {
	return &PaymentGRPCServer{
		paymentUsecase: paymentUsecase,
	}
}

func (s *PaymentGRPCServer) CreatePayment(
	ctx context.Context,
	req *paymentpb.CreatePaymentRequest,
) (*paymentpb.PaymentResponse, error) {
	if req.GetOrderId() == "" {
		return nil, status.Error(codes.InvalidArgument, "order_id is required")
	}

	payment, err := s.paymentUsecase.CreatePayment(ctx, usecase.CreatePaymentInput{
		OrderID: req.GetOrderId(),
		Amount:  req.GetAmount(),
	})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "create payment: %v", err)
	}

	return &paymentpb.PaymentResponse{
		Id:            payment.ID,
		OrderId:       payment.OrderID,
		TransactionId: payment.TransactionID,
		Amount:        payment.Amount,
		Status:        string(payment.Status),
	}, nil
}

func (s *PaymentGRPCServer) GetPaymentByOrderID(
	ctx context.Context,
	req *paymentpb.GetPaymentByOrderIDRequest,
) (*paymentpb.PaymentResponse, error) {
	if req.GetOrderId() == "" {
		return nil, status.Error(codes.InvalidArgument, "order_id is required")
	}

	payment, err := s.paymentUsecase.GetPaymentByOrderID(ctx, req.GetOrderId())
	if err != nil {
		if err == usecase.ErrPaymentNotFound {
			return nil, status.Error(codes.NotFound, "payment not found")
		}
		return nil, status.Errorf(codes.Internal, "get payment by order id: %v", err)
	}

	return &paymentpb.PaymentResponse{
		Id:            payment.ID,
		OrderId:       payment.OrderID,
		TransactionId: payment.TransactionID,
		Amount:        payment.Amount,
		Status:        string(payment.Status),
	}, nil
}

func (s *PaymentGRPCServer) SubscribeToOrderUpdates(
	req *paymentpb.OrderRequest,
	stream paymentpb.PaymentService_SubscribeToOrderUpdatesServer,
) error {
	if req.GetOrderId() == "" {
		return status.Error(codes.InvalidArgument, "order_id is required")
	}

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	var lastStatus string

	for {
		select {
		case <-stream.Context().Done():
			log.Printf("stream closed for order_id=%s", req.GetOrderId())
			return nil

		case <-ticker.C:
			payment, err := s.paymentUsecase.GetPaymentByOrderID(stream.Context(), req.GetOrderId())
			if err != nil {
				if err == usecase.ErrPaymentNotFound {
					update := &paymentpb.OrderStatusUpdate{
						OrderId:   req.GetOrderId(),
						Status:    "PENDING",
						Message:   "payment not created yet",
						UpdatedAt: time.Now().UTC().Format(time.RFC3339),
					}

					if err := stream.Send(update); err != nil {
						if err == io.EOF {
							return nil
						}
						return status.Errorf(codes.Internal, "send stream update: %v", err)
					}
					continue
				}

				return status.Errorf(codes.Internal, "get payment for stream: %v", err)
			}

			currentStatus := string(payment.Status)

			// Отправляем только если статус поменялся
			if currentStatus != lastStatus {
				update := &paymentpb.OrderStatusUpdate{
					OrderId:       payment.OrderID,
					PaymentId:     payment.ID,
					TransactionId: payment.TransactionID,
					Status:        currentStatus,
					Amount:        payment.Amount,
					Message:       "payment status updated",
					UpdatedAt:     time.Now().UTC().Format(time.RFC3339),
				}

				if err := stream.Send(update); err != nil {
					if err == io.EOF {
						return nil
					}
					return status.Errorf(codes.Internal, "send stream update: %v", err)
				}

				lastStatus = currentStatus
			}
		}
	}
}
