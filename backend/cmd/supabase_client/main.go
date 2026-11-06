package main

import (
	"context"
	"log"
	"net"
	"os"

	pb "adventurers-inn.com/m/internal/proto/supabase"
	"github.com/joho/godotenv"
	sp "github.com/supabase-community/supabase-go"
	"google.golang.org/grpc"
)

type SupabaseServer struct {
	pb.UnimplementedSupabaseServiceServer
}

func (s *SupabaseServer) GetTraveler(ctx context.Context, req *pb.TravelerID) (*pb.Traveler, error) {
	log.Printf("GetTraveler(%s) Called ", req.GetVal())
	return nil, nil
}

func main() {
	err := godotenv.Load(".env.local")
	if err != nil {
		log.Fatalf("Failed to load .env.local file: %v", err)
	}

	supabaseURL := os.Getenv("SUPABASE_URL")
	supabaseKey := os.Getenv("SUPABASE_KEY")

	client, err := sp.NewClient(supabaseURL, supabaseKey, nil)
	if err != nil {
		log.Fatalf("Failed to create Supabase client: %v", err)
	}

	log.Printf("Supabase client created successfully: %v", client)
	if client == nil {
		log.Fatalf("Failed to create Supabase client")
	}

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("listen: %v", err)
	}
	var opts []grpc.ServerOption
	srv := grpc.NewServer(opts...)
	pb.RegisterSupabaseServiceServer(srv, &SupabaseServer{})
	log.Fatal(srv.Serve(lis))

	log.Printf("Supabase gRPC server is running on port 50051")
}
