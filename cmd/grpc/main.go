package main

import (
	"github.com/marvini86/car-financial-service/internal/config"
	"github.com/marvini86/car-financial-service/internal/db"
	"github.com/marvini86/car-financial-service/internal/server"
	"log"
	"os"
)

func main() {
	if err := config.LoadEnv(); err != nil {
		log.Fatalf("failed to load environment variables: %v", err)
	}

	if err := db.InitDB(); err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}

	server := server.NewGrpcServer(os.Getenv("GRPC_HOST"))
	if err := server.Run(); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
