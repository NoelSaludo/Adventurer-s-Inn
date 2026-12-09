package main

import (
	"context"
	"testing"

	reservationpb "adventurers-inn.com/m/internal/proto/reservation"
	supabasepb "adventurers-inn.com/m/internal/proto/supabase"
	id "adventurers-inn.com/m/internal/utils/Id"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type reservationSupabaseStub struct {
	supabasepb.SupabaseServiceClient
	reservationResponse *supabasepb.GetRentedPropResponse
	requestResponse     *supabasepb.GetReservationRequestsResponse
	requestedRowID      int64
	reservationAuth     []string
	requestAuth         []string
}

func (s *reservationSupabaseStub) GetRentedProp(
	ctx context.Context,
	_ *supabasepb.RentedPropID,
	_ ...grpc.CallOption,
) (*supabasepb.GetRentedPropResponse, error) {
	if outgoing, ok := metadata.FromOutgoingContext(ctx); ok {
		s.reservationAuth = outgoing.Get("authorization")
	}
	return s.reservationResponse, nil
}

func (s *reservationSupabaseStub) GetReservationRequests(
	ctx context.Context,
	request *supabasepb.ReservationRequestsQuery,
	_ ...grpc.CallOption,
) (*supabasepb.GetReservationRequestsResponse, error) {
	s.requestedRowID = request.GetReservationId()
	if outgoing, ok := metadata.FromOutgoingContext(ctx); ok {
		s.requestAuth = outgoing.Get("authorization")
	}
	return s.requestResponse, nil
}

func TestReservationFromCreate(t *testing.T) {
	request := &reservationpb.CreateReservationRequest{
		Id:         "123e4567-e89b-12d3-a456-426614174000",
		PropertyId: 7,
		TravelerId: 11,
		CheckInAt:  "2026-11-17T10:00:00Z",
		CheckOutAt: "2026-11-20T10:00:00Z",
	}

	reservation, err := reservationFromCreate(request)
	if err != nil {
		t.Fatalf("reservationFromCreate() error = %v", err)
	}
	if reservation.GetPropertyId() != request.GetPropertyId() || reservation.GetTravelerId() != request.GetTravelerId() {
		t.Fatalf("reservation did not preserve foreign keys: %#v", reservation)
	}
	if reservation.GetRentedAt() == "" || reservation.GetCreatedAt() == "" {
		t.Fatal("reservation timestamps were not populated")
	}
}

func TestReservationFromUpdateRejectsInvalidSchedule(t *testing.T) {
	_, err := reservationFromUpdate(&reservationpb.UpdateReservationRequest{
		Id:         "123e4567-e89b-12d3-a456-426614174000",
		CheckInAt:  "2026-11-20T10:00:00Z",
		CheckOutAt: "2026-11-17T10:00:00Z",
	})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("status.Code() = %v, want %v", status.Code(err), codes.InvalidArgument)
	}
}

func TestValidateIDRejectsMalformedUUID(t *testing.T) {
	if status.Code(id.ValidateID("not-a-uuid")) != codes.InvalidArgument {
		t.Fatal("validateID accepted a malformed UUID")
	}
}

func TestGetReservationRequestsResolvesReservationAndMapsRequests(t *testing.T) {
	const reservationID = "123e4567-e89b-12d3-a456-426614174000"
	supabase := &reservationSupabaseStub{
		reservationResponse: &supabasepb.GetRentedPropResponse{
			Status: &supabasepb.Status{HttpStatus: 200},
			RentedProps: []*supabasepb.RentedProp{{
				Uuid:       reservationID,
				DatabaseId: 42,
			}},
		},
		requestResponse: &supabasepb.GetReservationRequestsResponse{
			Status: &supabasepb.Status{HttpStatus: 200},
			Requests: []*supabasepb.ReservationRequest{{
				Id:                8,
				ReservationId:     42,
				Source:            "Booking.com",
				ExternalRequestId: "external-8",
				RequestText:       "Late check-in",
				CreatedAt:         "2026-12-08T10:00:00Z",
			}},
		},
	}

	ctx := metadata.NewIncomingContext(
		context.Background(),
		metadata.Pairs("authorization", "Bearer manager-token"),
	)
	response, err := newReservationServer(supabase).GetReservationRequests(
		ctx,
		&reservationpb.GetReservationRequestsRequest{ReservationId: reservationID},
	)
	if err != nil {
		t.Fatalf("GetReservationRequests() error = %v", err)
	}
	if supabase.requestedRowID != 42 {
		t.Fatalf("request query reservation_id = %d, want 42", supabase.requestedRowID)
	}
	if len(supabase.reservationAuth) != 1 || supabase.reservationAuth[0] != "Bearer manager-token" ||
		len(supabase.requestAuth) != 1 || supabase.requestAuth[0] != "Bearer manager-token" {
		t.Fatalf("Supabase calls did not receive authorization: reservation=%v requests=%v",
			supabase.reservationAuth, supabase.requestAuth)
	}
	if len(response.GetRequests()) != 1 ||
		response.GetRequests()[0].GetRequestText() != "Late check-in" ||
		response.GetRequests()[0].GetSource() != "Booking.com" {
		t.Fatalf("unexpected request response: %#v", response.GetRequests())
	}
}

func TestGetReservationRequestsRejectsMalformedReservationID(t *testing.T) {
	_, err := newReservationServer(&reservationSupabaseStub{}).GetReservationRequests(
		context.Background(),
		&reservationpb.GetReservationRequestsRequest{ReservationId: "not-a-uuid"},
	)
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("status.Code() = %v, want %v", status.Code(err), codes.InvalidArgument)
	}
}
