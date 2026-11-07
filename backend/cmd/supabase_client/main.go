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
	pb "adventurers-inn.com/m/internal/proto/supabase"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"
)

// TODO: Allow the gateway to notify about request status from the database,
// so that the gateway can return appropriate HTTP status codes to the client.
type TravelerDB struct {
	id              string
	uuid            string
	firstName       string
	lastName        string
	physicalAddress string
	phoneNumber     string
	createdAt       time.Time
}

type ManagerDB struct {
	id        string
	uuid      string
	firstName string
	lastName  string
	createdAt time.Time
}

type SupabaseServer struct {
	pb.UnimplementedSupabaseServiceServer
	repository travelerRepository
}

// travelerRepository defines the interface for interacting with the Supabase database.
type travelerRepository interface {
	GetTraveler(string) (*TravelerDB, error)
	CreateTraveler(TravelerDB) (string, error)
	UpdateTraveler(TravelerDB) (string, error)
	DeleteTraveler(string) (string, error)
	GetManager(string) (*ManagerDB, error)
	CreateManager(ManagerDB) (string, error)
	UpdateManager(ManagerDB) (string, error)
	DeleteManager(string) (string, error)
}

// NewSupabaseServer creates a new instance of SupabaseServer with the provided repository.
func NewSupabaseServer(repository travelerRepository) *SupabaseServer {
	return &SupabaseServer{repository: repository}
}

func (s *SupabaseServer) GetTraveler(ctx context.Context, req *pb.TravelerID) (*pb.Traveler, error) {
	traveler, err := s.repository.GetTraveler(req.GetVal())
	if err != nil {
		return nil, err
	}
	if traveler == nil {
		return nil, nil
	}
	log.Printf("GetTraveler(%s) Called ", req.GetVal())
	return &pb.Traveler{
		Uuid:            &pb.TravelerID{Val: traveler.uuid},
		FirstName:       traveler.firstName,
		LastName:        traveler.lastName,
		PhysicalAddress: traveler.physicalAddress,
		PhoneNumber:     traveler.phoneNumber,
		CreatedAt:       traveler.createdAt.Format(time.RFC3339),
	}, nil
}
func (s *SupabaseServer) CreateTraveler(ctx context.Context, req *pb.Traveler) (*pb.TravelerID, error) {
	temp := TravelerDB{
		uuid:            req.GetUuid().GetVal(),
		firstName:       req.GetFirstName(),
		lastName:        req.GetLastName(),
		physicalAddress: req.GetPhysicalAddress(),
		phoneNumber:     req.GetPhoneNumber(),
	}

	res, err := s.repository.CreateTraveler(temp)
	if err != nil {
		return nil, err
	}
	if string(res) != "201" {
		return nil, fmt.Errorf("failed to create traveler: %s", res)
	}

	log.Printf("CreateTraveler(%s) Called ", req.GetUuid())
	return &pb.TravelerID{Val: req.GetUuid().Val}, nil
}
func (s *SupabaseServer) UpdateTraveler(ctx context.Context, req *pb.Traveler) (*pb.TravelerID, error) {
	temp := TravelerDB{
		uuid:            req.GetUuid().GetVal(),
		firstName:       req.GetFirstName(),
		lastName:        req.GetLastName(),
		physicalAddress: req.GetPhysicalAddress(),
		phoneNumber:     req.GetPhoneNumber(),
	}

	res, err := s.repository.UpdateTraveler(temp)
	if err != nil {
		return nil, err
	}
	if string(res) != "200" {
		return nil, fmt.Errorf("failed to update traveler: %s", res)
	}

	log.Printf("UpdateTraveler(%s) Called ", req.GetUuid())
	return nil, nil
}
func (s *SupabaseServer) DeleteTraveler(ctx context.Context, req *pb.TravelerID) (*pb.TravelerID, error) {
	res, err := s.repository.DeleteTraveler(req.GetVal())
	if err != nil {
		return nil, err
	}
	if string(res) != "200" {
		return nil, fmt.Errorf("failed to delete traveler: %s", res)
	}

	log.Printf("DeleteTraveler(%s) Called ", req.GetVal())
	return nil, nil
}

func (s *SupabaseServer) GetManager(ctx context.Context, req *pb.ManagerID) (*pb.Manager, error) {
	manager, err := s.repository.GetManager(req.GetVal())
	if err != nil {
		return nil, err
	}
	if manager == nil {
		return nil, nil
	}
	log.Printf("GetManager(%s) Called ", req.GetVal())
	return &pb.Manager{
		Uuid:      &pb.ManagerID{Val: manager.uuid},
		FirstName: manager.firstName,
		LastName:  manager.lastName,
		CreatedAt: manager.createdAt.Format(time.RFC3339),
	}, nil
}
func (s *SupabaseServer) CreateManager(ctx context.Context, req *pb.Manager) (*pb.ManagerID, error) {
	temp := ManagerDB{
		uuid:      req.GetUuid().GetVal(),
		firstName: req.GetFirstName(),
		lastName:  req.GetLastName(),
	}

	res, err := s.repository.CreateManager(temp)
	if err != nil {
		return nil, err
	}
	if string(res) != "201" {
		return nil, fmt.Errorf("failed to create manager: %s", res)
	}

	log.Printf("CreateManager(%s) Called ", req.GetUuid())
	return &pb.ManagerID{Val: temp.uuid}, nil
}
func (s *SupabaseServer) UpdateManager(ctx context.Context, req *pb.Manager) (*pb.ManagerID, error) {
	temp := ManagerDB{
		uuid:      req.GetUuid().GetVal(),
		firstName: req.GetFirstName(),
		lastName:  req.GetLastName(),
	}

	res, err := s.repository.UpdateManager(temp)
	if err != nil {
		return nil, err
	}
	if string(res) != "200" {
		return nil, fmt.Errorf("failed to update manager: %s", res)
	}

	log.Printf("UpdateManager(%s) Called ", req.GetUuid())
	return &pb.ManagerID{Val: temp.uuid}, nil
}
func (s *SupabaseServer) DeleteManager(ctx context.Context, req *pb.ManagerID) (*pb.ManagerID, error) {
	res, err := s.repository.DeleteManager(req.GetVal())
	if err != nil {
		return nil, err
	}
	if string(res) != "200" {
		return nil, fmt.Errorf("failed to delete manager: %s", res)
	}

	log.Printf("DeleteManager(%s) Called ", req.GetVal())
	return nil, nil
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
