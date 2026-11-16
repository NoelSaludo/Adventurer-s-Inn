package main

import (
	"testing"

	reservationpb "adventurers-inn.com/m/internal/proto/reservation"
	id "adventurers-inn.com/m/internal/utils/Id"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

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
