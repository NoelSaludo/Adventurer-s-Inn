package main

import (
	"time"

	pb "adventurers-inn.com/m/internal/proto/property"
	supabase "adventurers-inn.com/m/internal/proto/supabase"
	id "adventurers-inn.com/m/internal/utils/Id"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func propertyFromCreate(req *pb.CreatePropertyRequest) (*pb.Property, error) {
	if err := validateProperty(req.GetId(), req.GetManagerId(), req.GetTitle(), req.GetAddress(), req.GetRate()); err != nil {
		return nil, err
	}
	return &pb.Property{
		Id:           req.GetId(),
		ManagerId:    req.GetManagerId(),
		Title:        req.GetTitle(),
		Description:  req.GetDescription(),
		Address:      req.GetAddress(),
		Rate:         req.GetRate(),
		Amenities:    req.GetAmenities(),
		Availability: req.GetAvailability(),
		Occupancy:    req.GetOccupancy(),
		TpReference:  req.GetTpReference(),
		ImageUrls:    req.GetImageUrls(),
		CreatedAt:    time.Now().UTC().Format(time.RFC3339),
	}, nil
}

func propertyFromUpdate(req *pb.UpdatePropertyRequest) (*pb.Property, error) {
	if err := validateProperty(req.GetId(), req.GetManagerId(), req.GetTitle(), req.GetAddress(), req.GetRate()); err != nil {
		return nil, err
	}
	return &pb.Property{
		Id:           req.GetId(),
		ManagerId:    req.GetManagerId(),
		Title:        req.GetTitle(),
		Description:  req.GetDescription(),
		Address:      req.GetAddress(),
		Rate:         req.GetRate(),
		Amenities:    req.GetAmenities(),
		Availability: req.GetAvailability(),
		Occupancy:    req.GetOccupancy(),
		TpReference:  req.GetTpReference(),
		ImageUrls:    req.GetImageUrls(),
	}, nil
}

func validateProperty(propertyID string, managerID int32, title, address string, rate float32) error {
	if err := validatePropertyID(propertyID); err != nil {
		return err
	}
	if managerID <= 0 {
		return status.Error(codes.InvalidArgument, "manager_id is required")
	}
	if title == "" {
		return status.Error(codes.InvalidArgument, "title is required")
	}
	if address == "" {
		return status.Error(codes.InvalidArgument, "address is required")
	}
	if rate < 0 {
		return status.Error(codes.InvalidArgument, "rate must not be negative")
	}
	return nil
}

func validatePropertyID(propertyID string) error {
	if err := id.ValidateID(propertyID); err != nil {
		return status.Error(codes.InvalidArgument, "property id must be a UUID")
	}
	return nil
}

func toSupabaseProperty(property *pb.Property) *supabase.Property {
	return &supabase.Property{
		Uuid:         property.GetId(),
		ManagerId:    property.GetManagerId(),
		Title:        property.GetTitle(),
		Description:  property.GetDescription(),
		Address:      property.GetAddress(),
		Rate:         property.GetRate(),
		Amenities:    property.GetAmenities(),
		Availability: property.GetAvailability(),
		Occupancy:    property.GetOccupancy(),
		TPReference:  property.GetTpReference(),
		ImagesURL:    property.GetImageUrls(),
		CreatedAt:    property.GetCreatedAt(),
	}
}

func mutationResponse(httpStatus int32, message, propertyID string) *pb.PropertyMutationResponse {
	return &pb.PropertyMutationResponse{
		Status: &pb.Status{HttpStatus: httpStatus, HttpMessage: message},
		Id:     propertyID,
	}
}

func mutationNotFound(propertyID string) (*pb.PropertyMutationResponse, error) {
	return nil, status.Errorf(codes.NotFound, "property %s not found", propertyID)
}

func requireStatus(response *supabase.Status, expected int32, operation string) error {
	if response == nil {
		return status.Errorf(codes.Unavailable, "supabase returned no status for %s", operation)
	}
	if response.GetHttpStatus() != expected {
		return status.Errorf(codes.FailedPrecondition, "supabase failed to %s: %d", operation, response.GetHttpStatus())
	}
	return nil
}

func downstreamError(err error) error {
	return status.Errorf(codes.Unavailable, "supabase property request failed: %v", err)
}
