package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"

	reservationpb "adventurers-inn.com/m/internal/proto/reservation"
	supabasepb "adventurers-inn.com/m/internal/proto/supabase"
	id "adventurers-inn.com/m/internal/utils/Id"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	defaultReservationAddr = ":50052"
	defaultSupabaseAddr    = "localhost:50055"
)

type reservationServer struct {
	reservationpb.UnimplementedReservationServiceServer
	supabase supabasepb.SupabaseServiceClient
}

func newReservationServer(supabase supabasepb.SupabaseServiceClient) *reservationServer {
	return &reservationServer{supabase: supabase}
}

func (s *reservationServer) GetReservation(ctx context.Context,
	req *reservationpb.GetReservationRequest) (*reservationpb.ReservationResponse, error) {
	if err := id.ValidateID(req.GetId()); err != nil {
		return nil, err
	}

	res, err := s.supabase.GetRentedProp(withSupabaseAuthorization(ctx), &supabasepb.RentedPropID{Val: req.GetId()})
	if err != nil {
		return nil, downstreamError(err)
	}
	if res == nil || res.GetStatus() == nil || res.GetStatus().GetHttpStatus() < 200 || res.GetStatus().GetHttpStatus() >= 300 {
		return nil, status.Error(codes.NotFound, "reservation not found")
	}
	if len(res.GetRentedProps()) == 0 {
		return nil, status.Error(codes.NotFound, "reservation not found")
	}

	return &reservationpb.ReservationResponse{
		Status: &reservationpb.Status{
			HttpStatus:  200,
			HttpMessage: "Reservation retrieved successfully",
		},
		Reservation: toReservation(res.GetRentedProps()[0]),
	}, nil
}

func (s *reservationServer) GetReservationRequests(ctx context.Context,
	req *reservationpb.GetReservationRequestsRequest) (*reservationpb.GetReservationRequestsResponse, error) {
	if err := id.ValidateID(req.GetReservationId()); err != nil {
		return nil, err
	}
	supabaseCtx := withSupabaseAuthorization(ctx)

	reservation, err := s.supabase.GetRentedProp(
		supabaseCtx,
		&supabasepb.RentedPropID{Val: req.GetReservationId()},
	)
	if err != nil {
		return nil, downstreamError(err)
	}
	if reservation == nil || reservation.GetStatus() == nil {
		return nil, status.Error(codes.Unavailable, "supabase returned no reservation status")
	}
	if reservation.GetStatus().GetHttpStatus() < 200 || reservation.GetStatus().GetHttpStatus() >= 300 ||
		len(reservation.GetRentedProps()) == 0 {
		return nil, status.Error(codes.NotFound, "reservation not found")
	}

	reservationRowID := reservation.GetRentedProps()[0].GetDatabaseId()
	if reservationRowID <= 0 {
		return nil, status.Error(codes.FailedPrecondition, "reservation has no database row id")
	}

	response, err := s.supabase.GetReservationRequests(
		supabaseCtx,
		&supabasepb.ReservationRequestsQuery{ReservationId: reservationRowID},
	)
	if err != nil {
		return nil, downstreamError(err)
	}
	if response == nil {
		return nil, status.Error(codes.Unavailable, "supabase returned no reservation request response")
	}
	if err := requireStatus(response.GetStatus(), 200, "list reservation requests"); err != nil {
		return nil, err
	}

	requests := make([]*reservationpb.ReservationRequest, 0, len(response.GetRequests()))
	for _, request := range response.GetRequests() {
		requests = append(requests, &reservationpb.ReservationRequest{
			Id:                request.GetId(),
			ReservationId:     request.GetReservationId(),
			Source:            request.GetSource(),
			ExternalRequestId: request.GetExternalRequestId(),
			RequestText:       request.GetRequestText(),
			CreatedAt:         request.GetCreatedAt(),
		})
	}

	return &reservationpb.GetReservationRequestsResponse{
		Status:   &reservationpb.Status{HttpStatus: 200, HttpMessage: "Reservation requests retrieved successfully"},
		Requests: requests,
	}, nil
}

func (s *reservationServer) CreateReservation(
	ctx context.Context,
	req *reservationpb.CreateReservationRequest) (
	*reservationpb.ReservationMutationResponse, error) {
	reservation, err := reservationFromCreate(req)
	if err != nil {
		return nil, err
	}

	res, err := s.supabase.CreateRentedProp(ctx, toRentedProp(reservation))
	if err != nil {
		return nil, downstreamError(err)
	}
	if err := requireStatus(res.GetStatus(), 201, "create reservation"); err != nil {
		return nil, err
	}

	return mutationResponse(201, "Reservation created successfully", reservation.GetId()), nil
}

func (s *reservationServer) UpdateReservation(
	ctx context.Context,
	req *reservationpb.UpdateReservationRequest) (
	*reservationpb.ReservationMutationResponse, error) {
	reservation, err := reservationFromUpdate(req)
	if err != nil {
		return nil, err
	}

	res, err := s.supabase.UpdateRentedProp(ctx, toRentedProp(reservation))
	if err != nil {
		return nil, downstreamError(err)
	}
	if err := requireStatus(res.GetStatus(), 200, "update reservation"); err != nil {
		return nil, err
	}

	return mutationResponse(200, "Reservation updated successfully", reservation.GetId()), nil
}

func (s *reservationServer) CancelReservation(ctx context.Context,
	req *reservationpb.CancelReservationRequest) (
	*reservationpb.ReservationMutationResponse, error) {
	if err := id.ValidateID(req.GetId()); err != nil {
		return nil, err
	}

	res, err := s.supabase.DeleteRentedProp(ctx, &supabasepb.RentedPropID{Val: req.GetId()})
	if err != nil {
		return nil, downstreamError(err)
	}
	if err := requireStatus(res.GetStatus(), 200, "cancel reservation"); err != nil {
		return nil, err
	}

	return mutationResponse(200, "Reservation cancelled successfully", req.GetId()), nil
}

func main() {
	reservationAddr := envOrDefault("RESERVATION_ADDR", defaultReservationAddr)
	supabaseAddr := envOrDefault("SUPABASE_ADDR", defaultSupabaseAddr)

	conn, err := grpc.NewClient(supabaseAddr, grpc.WithInsecure())
	if err != nil {
		log.Fatalf("supabase connection: %v", err)
	}
	defer conn.Close()

	lis, err := net.Listen("tcp", reservationAddr)
	if err != nil {
		log.Fatalf("reservation listen: %v", err)
	}

	server := grpc.NewServer()
	reservationpb.RegisterReservationServiceServer(
		server,
		newReservationServer(supabasepb.NewSupabaseServiceClient(conn)),
	)
	log.Printf("reservation gRPC server listening on %s", reservationAddr)
	if err := server.Serve(lis); err != nil {
		log.Fatal(fmt.Errorf("reservation server: %w", err))
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
