package main

import (
	"context"
	"log"
	"net"

	pb "adventurers-inn.com/m/internal/proto"

	"google.golang.org/grpc"
)

type healthServer struct {
	pb.UnimplementedCheckHealthServer
}

func (s *healthServer) Get(ctx context.Context, in *pb.StatusID) (*pb.Status, error) {
	return &pb.Status{Status: "OK"}, nil
}
func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("listen: %v", err)
	}
	var opts []grpc.ServerOption // e.g. grpc.Creds(...) for TLS
	srv := grpc.NewServer(opts...)
	pb.RegisterCheckHealthServer(srv, &healthServer{})
	log.Fatal(srv.Serve(lis)) // blocks
}
