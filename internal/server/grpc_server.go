package server

import (
	"fmt"
	"google.golang.org/grpc"
	"log"
	"net"
)

type GrpcServer struct {
	grpcServer *grpc.Server
	host       string
}

func NewGrpcServer(host string) *GrpcServer {
	return &GrpcServer{host: host}
}

func (s *GrpcServer) Run() error {
	lis, err := net.Listen("tcp", s.host)
	if err != nil {
		return fmt.Errorf("failed to listen: %v", err)
	}
	defer lis.Close()

	log.Printf("Starting gRPC server on host %s", s.host)

	s.grpcServer = grpc.NewServer()

	serviceRegister := NewServiceRegister(s.grpcServer)
	serviceRegister.Register()

	if err = s.grpcServer.Serve(lis); err != nil {
		return fmt.Errorf("failed to serve: %v", err)
	}

	return nil
}
