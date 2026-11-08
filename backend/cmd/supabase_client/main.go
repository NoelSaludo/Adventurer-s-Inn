/**
 * [Supabase gRPC Server]
 * This is the main package for the Supabase gRPC server.
 * It implements the SupabaseServiceServer interface defined in the proto file
 * and provides methods to interact with the Supabase database for managing travelers and managers.
 *
 * Server settings
 * - Port : 50051
 * - Environment variables : SUPABASE_URL, SUPABASE_KEY
 */
package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"time"

	db "adventurers-inn.com/m/internal/database"
	model "adventurers-inn.com/m/internal/model"
	pb "adventurers-inn.com/m/internal/proto/supabase"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"
)

// TODO: Allow the gateway to notify about request status from the database,
// so that the gateway can return appropriate HTTP status codes to the client.

type SupabaseServer struct {
	pb.UnimplementedSupabaseServiceServer
	repository travelerRepository
}

// travelerRepository defines the interface for interacting with the Supabase database.
type travelerRepository interface {
	GetTraveler(string) (*model.TravelerDB, error)
	CreateTraveler(model.TravelerDB) (int32, error)
	UpdateTraveler(model.TravelerDB) (int32, error)
	DeleteTraveler(string) (int32, error)
	GetManager(string) (*model.ManagerDB, error)
	CreateManager(model.ManagerDB) (int32, error)
	UpdateManager(model.ManagerDB) (int32, error)
	DeleteManager(string) (int32, error)
}

// NewSupabaseServer creates a new instance of SupabaseServer with the provided repository.
func NewSupabaseServer(repository travelerRepository) *SupabaseServer {
	return &SupabaseServer{repository: repository}
}

func (s *SupabaseServer) GetTraveler(ctx context.Context, req *pb.TravelerID) (
	*pb.GetTravelerResponse, error) {
	traveler, err := s.repository.GetTraveler(req.GetVal())
	if err != nil {
		return nil, err
	}

	if traveler == nil {
		return nil, nil
	}

	log.Printf("GetTraveler(%s) Called ", req.GetVal())
	return &pb.GetTravelerResponse{
		Status: &pb.Status{HttpStatus: 200, HttpMessage: "Traveler retrieved successfully"},
		Traveler: &pb.Traveler{
			Uuid:            &pb.TravelerID{Val: traveler.GetUUID()},
			FirstName:       traveler.GetFirstName(),
			LastName:        traveler.GetLastName(),
			PhysicalAddress: traveler.GetPhysicalAddress(),
			PhoneNumber:     traveler.GetPhoneNumber(),
			CreatedAt:       traveler.GetCreatedAt().Format(time.RFC3339),
		},
	}, nil
}

func (s *SupabaseServer) CreateTraveler(ctx context.Context, req *pb.Traveler) (
	*pb.TravelerMutationResponse, error) {
	temp := model.TravelerDB{}
	temp.SetUUID(req.GetUuid().GetVal())
	temp.SetFirstName(req.GetFirstName())
	temp.SetLastName(req.GetLastName())
	temp.SetPhysicalAddress(req.GetPhysicalAddress())
	temp.SetPhoneNumber(req.GetPhoneNumber())

	res, err := s.repository.CreateTraveler(temp)
	if err != nil {
		return nil, err
	}
	if res != 201 {
		return nil, fmt.Errorf("failed to create traveler: %d", res)
	}

	status := &pb.Status{HttpStatus: res, HttpMessage: "Traveler created successfully"}
	log.Printf("CreateTraveler(%s) Called ", req.GetUuid().GetVal())
	return &pb.TravelerMutationResponse{
		Status: status,
		Uuid: &pb.TravelerID{
			Val: req.GetUuid().Val,
		},
	}, nil
}

func (s *SupabaseServer) UpdateTraveler(ctx context.Context, req *pb.Traveler) (
	*pb.TravelerMutationResponse, error) {
	temp := model.TravelerDB{}
	temp.SetUUID(req.GetUuid().GetVal())
	temp.SetFirstName(req.GetFirstName())
	temp.SetLastName(req.GetLastName())
	temp.SetPhysicalAddress(req.GetPhysicalAddress())
	temp.SetPhoneNumber(req.GetPhoneNumber())

	res, err := s.repository.UpdateTraveler(temp)
	if err != nil {
		return nil, err
	}
	if res != 200 {
		return nil, fmt.Errorf("failed to update traveler: %d", res)
	}

	status := &pb.Status{HttpStatus: res, HttpMessage: "Traveler updated successfully"}
	log.Printf("UpdateTraveler(%s) Called ", req.GetUuid().GetVal())
	return &pb.TravelerMutationResponse{
		Status: status,
		Uuid: &pb.TravelerID{
			Val: req.GetUuid().Val,
		},
	}, nil
}

func (s *SupabaseServer) DeleteTraveler(ctx context.Context, req *pb.TravelerID) (
	*pb.TravelerMutationResponse, error) {
	res, err := s.repository.DeleteTraveler(req.GetVal())
	if err != nil {
		return nil, err
	}
	if res != 200 {
		return nil, fmt.Errorf("failed to delete traveler: %d", res)
	}

	status := &pb.Status{HttpStatus: res, HttpMessage: "Traveler deleted successfully"}
	log.Printf("DeleteTraveler(%s) Called ", req.GetVal())
	return &pb.TravelerMutationResponse{Status: status}, nil
}

func (s *SupabaseServer) GetManager(ctx context.Context, req *pb.ManagerID) (
	*pb.GetManagerResponse, error) {
	manager, err := s.repository.GetManager(req.GetVal())
	if err != nil {
		return nil, err
	}

	if manager == nil {
		return &pb.GetManagerResponse{
				Status: &pb.Status{
					HttpStatus:  404,
					HttpMessage: "Manager not found",
				},
			},
			nil
	}

	log.Printf("GetManager(%s) Called ", req.GetVal())
	return &pb.GetManagerResponse{
		Status: &pb.Status{HttpStatus: 200, HttpMessage: "Manager retrieved successfully"},
		Manager: &pb.Manager{
			Uuid:      &pb.ManagerID{Val: manager.GetUUID()},
			FirstName: manager.GetFirstName(),
			LastName:  manager.GetLastName(),
			CreatedAt: manager.GetCreatedAt().Format(time.RFC3339),
		},
	}, nil
}

func (s *SupabaseServer) CreateManager(ctx context.Context, req *pb.Manager) (
	*pb.ManagerMutationResponse, error) {
	temp := model.ManagerDB{}
	temp.SetUUID(req.GetUuid().GetVal())
	temp.SetFirstName(req.GetFirstName())
	temp.SetLastName(req.GetLastName())

	res, err := s.repository.CreateManager(temp)
	if err != nil {
		return nil, err
	}
	if res != 201 {
		return nil, fmt.Errorf("failed to create manager: %d", res)
	}

	status := &pb.Status{HttpStatus: res, HttpMessage: "Manager created successfully"}
	log.Printf("CreateManager(%s) Called ", req.GetUuid().GetVal())
	return &pb.ManagerMutationResponse{
		Status: status,
		Uuid: &pb.ManagerID{
			Val: temp.GetUUID(),
		},
	}, nil
}

func (s *SupabaseServer) UpdateManager(ctx context.Context, req *pb.Manager) (
	*pb.ManagerMutationResponse, error) {
	temp := model.ManagerDB{}
	temp.SetUUID(req.GetUuid().GetVal())
	temp.SetFirstName(req.GetFirstName())
	temp.SetLastName(req.GetLastName())

	res, err := s.repository.UpdateManager(temp)
	if err != nil {
		return nil, err
	}
	if res != 200 {
		return nil, fmt.Errorf("failed to update manager: %d", res)
	}

	status := &pb.Status{HttpStatus: res, HttpMessage: "Manager updated successfully"}
	log.Printf("UpdateManager(%s) Called ", req.GetUuid().GetVal())
	return &pb.ManagerMutationResponse{
		Status: status,
		Uuid: &pb.ManagerID{
			Val: temp.GetUUID(),
		},
	}, nil
}

func (s *SupabaseServer) DeleteManager(ctx context.Context, req *pb.ManagerID) (
	*pb.ManagerMutationResponse, error) {
	res, err := s.repository.DeleteManager(req.GetVal())
	if err != nil {
		return nil, err
	}
	if res != 200 {
		return nil, fmt.Errorf("failed to delete manager: %d", res)
	}

	status := &pb.Status{HttpStatus: res, HttpMessage: "Manager deleted successfully"}
	log.Printf("DeleteManager(%s) Called ", req.GetVal())
	return &pb.ManagerMutationResponse{Status: status}, nil
}

func main() {
	log.New(os.Stdout, "[Supabase gRPC Server] ", log.LstdFlags|log.Lshortfile)

	err := godotenv.Load(".env.local")

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("listen: %v", err)
	}
	var opts []grpc.ServerOption
	srv := grpc.NewServer(opts...)
	client, err := db.NewClient()
	if err != nil {
		log.Fatalf("supabase client: %v", err)
	}
	pb.RegisterSupabaseServiceServer(srv, NewSupabaseServer(newSupabaseRepository(client)))
	log.Fatal(srv.Serve(lis))

	log.Printf("Supabase gRPC server is running on port 50051")
}
