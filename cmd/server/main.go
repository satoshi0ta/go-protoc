package main

import (
	"log"
	"net"

	"github.com/satoshi0ta/go-protoc/internal/server"
	pb "github.com/satoshi0ta/go-protoc/api/protos"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()

	userService := server.NewUserServiceServer()
	pb.RegisterUserServiceServer(s, userService)

	reflection.Register(s)

	log.Println("gRPC server listening on :50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}