package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"

	pb "adventurers-inn.com/m/internal/proto/property"
	supabase "adventurers-inn.com/m/internal/proto/supabase"
	"google.golang.org/grpc"
)

const (
	defaultPropertyAddr = ":50054"
	defaultSupabaseAddr = "localhost:50051"
)

type PropertyService struct {
	pb.UnimplementedPropertyServiceServer
	SupabaseClient supabase.SupabaseServiceClient
}

func (s *PropertyService) CreateProperty(ctx context.Context, req *pb.CreatePropertyRequest) (*pb.PropertyMutationResponse, error) {
	property, err := propertyFromCreate(req)
	if err != nil {
		return nil, err
	}

	res, err := s.SupabaseClient.CreateProperty(ctx, toSupabaseProperty(property))
	if err != nil {
		return nil, downstreamError(err)
	}
	if err := requireStatus(res.GetStatus(), 201, "create property"); err != nil {
		return nil, err
	}
	return mutationResponse(201, "Property created successfully", property.GetId()), nil
}

func (s *PropertyService) UpdateProperty(ctx context.Context, req *pb.UpdatePropertyRequest) (*pb.PropertyMutationResponse, error) {
	property, err := propertyFromUpdate(req)
	if err != nil {
		return nil, err
	}

	res, err := s.SupabaseClient.UpdateProperty(ctx, toSupabaseProperty(property))
	if err != nil {
		return nil, downstreamError(err)
	}
	if err := requireStatus(res.GetStatus(), 200, "update property"); err != nil {
		return nil, err
	}
	return mutationResponse(200, "Property updated successfully", property.GetId()), nil
}

func (s *PropertyService) RemoveProperty(ctx context.Context, req *pb.RemovePropertyRequest) (*pb.PropertyMutationResponse, error) {
	if err := validatePropertyID(req.GetId()); err != nil {
		return nil, err
	}

	res, err := s.SupabaseClient.DeleteProperty(ctx, &supabase.PropertyID{Val: req.GetId()})
	if err != nil {
		return nil, downstreamError(err)
	}
	if err := requireStatus(res.GetStatus(), 200, "remove property"); err != nil {
		return nil, err
	}
	return mutationResponse(200, "Property removed successfully", req.GetId()), nil
}

func (s *PropertyService) CloseProperty(ctx context.Context, req *pb.PropertyAvailabilityRequest) (*pb.PropertyMutationResponse, error) {
	return s.setAvailability(ctx, req.GetId(), false)
}

func (s *PropertyService) OpenProperty(ctx context.Context, req *pb.PropertyAvailabilityRequest) (*pb.PropertyMutationResponse, error) {
	return s.setAvailability(ctx, req.GetId(), true)
}

func (s *PropertyService) setAvailability(ctx context.Context, propertyID string, availability bool) (*pb.PropertyMutationResponse, error) {
	if err := validatePropertyID(propertyID); err != nil {
		return nil, err
	}

	res, err := s.SupabaseClient.GetProperty(ctx, &supabase.PropertyID{Val: propertyID})
	if err != nil {
		return nil, downstreamError(err)
	}
	if res.GetStatus() == nil || res.GetStatus().GetHttpStatus() < 200 || res.GetStatus().GetHttpStatus() >= 300 || len(res.GetProperties()) == 0 {
		return mutationNotFound(propertyID)
	}

	property := res.GetProperties()[0]
	property.Availability = availability
	updated, err := s.SupabaseClient.UpdateProperty(ctx, property)
	if err != nil {
		return nil, downstreamError(err)
	}
	operation := "close property"
	message := "Property closed successfully"
	if availability {
		operation = "open property"
		message = "Property opened successfully"
	}
	if err := requireStatus(updated.GetStatus(), 200, operation); err != nil {
		return nil, err
	}
	return mutationResponse(200, message, propertyID), nil
}

func main() {
	propertyAddr := envOrDefault("PROPERTY_ADDR", defaultPropertyAddr)
	supabaseAddr := envOrDefault("SUPABASE_ADDR", defaultSupabaseAddr)

	conn, err := grpc.NewClient(supabaseAddr, grpc.WithInsecure())
	if err != nil {
		log.Fatalf("supabase connection: %v", err)
	}
	defer conn.Close()

	lis, err := net.Listen("tcp", propertyAddr)
	if err != nil {
		log.Fatalf("property listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterPropertyServiceServer(s, &PropertyService{SupabaseClient: supabase.NewSupabaseServiceClient(conn)})
	log.Printf("property gRPC server listening on %s", propertyAddr)
	if err := s.Serve(lis); err != nil {
		log.Fatal(fmt.Errorf("property server: %w", err))
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
