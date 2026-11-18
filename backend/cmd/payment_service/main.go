package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"

	paymentpb "adventurers-inn.com/m/internal/proto/payment"
	supabasepb "adventurers-inn.com/m/internal/proto/supabase"
	"google.golang.org/grpc"
)

const (
	defaultPaymentAddr  = ":50053"
	defaultSupabaseAddr = "localhost:50051"
)

type paymentServer struct {
	paymentpb.UnimplementedPaymentServiceServer
	supabase supabasepb.SupabaseServiceClient
}

func newPaymentServer(supabase supabasepb.SupabaseServiceClient) *paymentServer {
	return &paymentServer{supabase: supabase}
}

func (s *paymentServer) SavePayment(ctx context.Context, req *paymentpb.SavePaymentRequest) (*paymentpb.PaymentMutationResponse, error) {
	payment, err := paymentFromSave(req)
	if err != nil {
		return nil, err
	}

	res, err := s.supabase.CreatePayment(ctx, toSupabasePayment(payment))
	if err != nil {
		return nil, downstreamError(err)
	}
	if err := requireStatus(res.GetStatus(), 201, "save payment"); err != nil {
		return nil, err
	}

	return &paymentpb.PaymentMutationResponse{
		Status: &paymentpb.Status{HttpStatus: 201, HttpMessage: "Payment saved successfully"},
		Id:     payment.GetId(),
	}, nil
}

func (s *paymentServer) UpdatePayment(ctx context.Context, req *paymentpb.UpdatePaymentRequest) (*paymentpb.PaymentMutationResponse, error) {
	payment, err := paymentFromUpdate(req)
	if err != nil {
		return nil, err
	}

	res, err := s.supabase.UpdatePayment(ctx, toSupabasePayment(payment))
	if err != nil {
		return nil, downstreamError(err)
	}
	if err := requireStatus(res.GetStatus(), 200, "update payment"); err != nil {
		return nil, err
	}

	return &paymentpb.PaymentMutationResponse{
		Status: &paymentpb.Status{HttpStatus: 200, HttpMessage: "Payment updated successfully"},
		Id:     payment.GetId(),
	}, nil
}

func main() {
	paymentAddr := envOrDefault("PAYMENT_ADDR", defaultPaymentAddr)
	supabaseAddr := envOrDefault("SUPABASE_ADDR", defaultSupabaseAddr)

	conn, err := grpc.NewClient(supabaseAddr, grpc.WithInsecure())
	if err != nil {
		log.Fatalf("supabase connection: %v", err)
	}
	defer conn.Close()

	lis, err := net.Listen("tcp", paymentAddr)
	if err != nil {
		log.Fatalf("payment listen: %v", err)
	}

	server := grpc.NewServer()
	paymentpb.RegisterPaymentServiceServer(server, newPaymentServer(supabasepb.NewSupabaseServiceClient(conn)))
	log.Printf("payment gRPC server listening on %s", paymentAddr)
	if err := server.Serve(lis); err != nil {
		log.Fatal(fmt.Errorf("payment server: %w", err))
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
