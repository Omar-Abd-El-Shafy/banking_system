package main

import (
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	pb "github.com/omarabdelshafy/banking-microservices/service-b/proto"
	"github.com/omarabdelshafy/banking-microservices/service-b/repository"
	"github.com/omarabdelshafy/banking-microservices/service-b/server"
)

func main() {
	// MongoDB connection
	mongoURI := "mongodb://localhost:27017"
	dbName := "banking"

	log.Println("🔌 Connecting to MongoDB...")
	mongoClient, err := repository.NewMongoClient(mongoURI, dbName)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer mongoClient.Disconnect()

	// Create repository
	accountRepo := repository.NewAccountRepository(mongoClient.DB)
	log.Println("✅ Repository initialized")

	// Create TCP listener
	listener, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	// Create gRPC server
	grpcServer := grpc.NewServer()

	// Register our AccountService with repository
	accountServer := server.NewAccountServer(accountRepo)
	pb.RegisterAccountServiceServer(grpcServer, accountServer)

	// Enable reflection
	reflection.Register(grpcServer)

	log.Println("🚀 gRPC server starting on port 50051 with MongoDB integration...")

	// Graceful shutdown
	go func() {
		sigint := make(chan os.Signal, 1)
		signal.Notify(sigint, os.Interrupt, syscall.SIGTERM)
		<-sigint
		log.Println("⏹️  Shutting down server...")
		grpcServer.GracefulStop()
	}()

	// Start serving
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}