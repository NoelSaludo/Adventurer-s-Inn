package main

import (
	"testing"

	pb "adventurers-inn.com/m/internal/proto/property"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestPropertyFromCreate(t *testing.T) {
	req := &pb.CreatePropertyRequest{
		Id:           "123e4567-e89b-12d3-a456-426614174000",
		ManagerId:    7,
		Title:        "Seaside Cabin",
		Description:  "Cabin near the beach",
		Address:      "1 Beach Road",
		Rate:         125.5,
		Amenities:    []string{"Wi-Fi"},
		Availability: true,
		Occupancy:    4,
		TpReference:  "TP-123",
		ImageUrls:    []string{"https://example.com/cabin.jpg"},
	}

	property, err := propertyFromCreate(req)
	if err != nil {
		t.Fatalf("propertyFromCreate() error = %v", err)
	}
	if property.GetManagerId() != req.GetManagerId() || property.GetTitle() != req.GetTitle() {
		t.Fatalf("property data was not preserved: %#v", property)
	}
	if property.GetCreatedAt() == "" {
		t.Fatal("property created_at was not populated")
	}
}

func TestPropertyFromUpdateRejectsMalformedID(t *testing.T) {
	_, err := propertyFromUpdate(&pb.UpdatePropertyRequest{
		Id:        "not-a-uuid",
		ManagerId: 7,
		Title:     "Seaside Cabin",
		Address:   "1 Beach Road",
	})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("status.Code() = %v, want %v", status.Code(err), codes.InvalidArgument)
	}
}
