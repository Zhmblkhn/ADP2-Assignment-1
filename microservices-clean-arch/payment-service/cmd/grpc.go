package main

import (
	"log"
	"net"
	grpcTransport "payment-service/transport/grpc"
	"payment-service/usecase"

	paymentpb "payment-service/proto/paymentpb"

	"google.golang.org/grpc"
)

func runGRPCServer(port string, paymentUsecase *usecase.PaymentUsecase) {
	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("failed to listen grpc: %v", err)
	}

	grpcServer := grpc.NewServer()
	paymentpb.RegisterPaymentServiceServer(
		grpcServer,
		grpcTransport.NewPaymentGRPCServer(paymentUsecase),
	)

	log.Printf("payment-service gRPC listening on :%s", port)

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve grpc: %v", err)
	}
}
