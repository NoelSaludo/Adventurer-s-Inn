package main

import (
	"context"
	"time"

	reservationpb "adventurers-inn.com/m/internal/proto/reservation"
	supabasepb "adventurers-inn.com/m/internal/proto/supabase"
	id "adventurers-inn.com/m/internal/utils/Id"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func withSupabaseAuthorization(ctx context.Context) context.Context {
	incoming, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ctx
	}
	authorization := incoming.Get("authorization")
	if len(authorization) == 0 {
		return ctx
	}
	return metadata.AppendToOutgoingContext(ctx, "authorization", authorization[0])
}

func reservationFromCreate(req *reservationpb.CreateReservationRequest) (
	*reservationpb.Reservation,
	error) {
	if err := id.ValidateID(req.GetId()); err != nil {
		return nil, err
	}
	checkIn, checkOut, err := parseSchedule(req.GetCheckInAt(), req.GetCheckOutAt())
	if err != nil {
		return nil, err
	}
	return &reservationpb.Reservation{
		Id:         req.GetId(),
		PropertyId: req.GetPropertyId(),
		TravelerId: req.GetTravelerId(),
		RentedAt:   time.Now().UTC().Format(time.RFC3339),
		CheckInAt:  checkIn.Format(time.RFC3339),
		CheckOutAt: checkOut.Format(time.RFC3339),
		CreatedAt:  time.Now().UTC().Format(time.RFC3339),
	}, nil
}

func reservationFromUpdate(req *reservationpb.UpdateReservationRequest) (
	*reservationpb.Reservation,
	error) {
	if err := id.ValidateID(req.GetId()); err != nil {
		return nil, err
	}
	checkIn, checkOut, err := parseSchedule(req.GetCheckInAt(), req.GetCheckOutAt())
	if err != nil {
		return nil, err
	}
	return &reservationpb.Reservation{
		Id:         req.GetId(),
		PropertyId: req.GetPropertyId(),
		TravelerId: req.GetTravelerId(),
		CheckInAt:  checkIn.Format(time.RFC3339),
		CheckOutAt: checkOut.Format(time.RFC3339),
	}, nil
}

func parseSchedule(checkInValue, checkOutValue string) (time.Time, time.Time, error) {
	checkIn, err := time.Parse(time.RFC3339, checkInValue)
	if err != nil {
		return time.Time{}, time.Time{}, status.Errorf(
			codes.InvalidArgument,
			"invalid check_in_at: %v", err)
	}
	checkOut, err := time.Parse(time.RFC3339, checkOutValue)
	if err != nil {
		return time.Time{}, time.Time{}, status.Errorf(
			codes.InvalidArgument,
			"invalid check_out_at: %v", err)
	}
	if !checkOut.After(checkIn) {
		return time.Time{}, time.Time{}, status.Error(
			codes.InvalidArgument,
			"check_out_at must be after check_in_at")
	}
	return checkIn, checkOut, nil
}

func toRentedProp(reservation *reservationpb.Reservation) *supabasepb.RentedProp {
	return &supabasepb.RentedProp{
		Uuid:       reservation.GetId(),
		PropertyID: reservation.GetPropertyId(),
		TravelerID: reservation.GetTravelerId(),
		RentedAt:   reservation.GetRentedAt(),
		CheckInAt:  reservation.GetCheckInAt(),
		CheckOutAt: reservation.GetCheckOutAt(),
		CreatedAt:  reservation.GetCreatedAt(),
	}
}

func toReservation(rented *supabasepb.RentedProp) *reservationpb.Reservation {
	return &reservationpb.Reservation{
		Id:         rented.GetUuid(),
		PropertyId: rented.GetPropertyID(),
		TravelerId: rented.GetTravelerID(),
		RentedAt:   rented.GetRentedAt(),
		CheckInAt:  rented.GetCheckInAt(),
		CheckOutAt: rented.GetCheckOutAt(),
		CreatedAt:  rented.GetCreatedAt(),
	}
}

func mutationResponse(
	httpStatus int32,
	message,
	id string) *reservationpb.ReservationMutationResponse {
	return &reservationpb.ReservationMutationResponse{
		Status: &reservationpb.Status{HttpStatus: httpStatus, HttpMessage: message},
		Id:     id,
	}
}

func requireStatus(response *supabasepb.Status, expected int32, operation string) error {
	if response == nil {
		return status.Errorf(codes.Unavailable, "supabase returned no status for %s", operation)
	}
	if response.GetHttpStatus() != expected {
		return status.Errorf(
			codes.FailedPrecondition,
			"supabase failed to %s: %d",
			operation,
			response.GetHttpStatus())
	}
	return nil
}

func downstreamError(err error) error {
	return status.Errorf(
		codes.Unavailable,
		"supabase reservation request failed: %v",
		err)
}
