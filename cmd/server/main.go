package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"

	pb "github.com/jmaguero/greenstream/gen/sensor"
	"github.com/jmaguero/greenstream/internal/db"
	"github.com/jmaguero/greenstream/internal/mock"
	"github.com/jmaguero/greenstream/internal/server"
)

func main() {
	dsn := os.Getenv("DSN")
	if dsn == "" {
		dsn = "postgres://greenstream:greenstream@localhost:5432/greenstream?sslmode=disable"
	}
	addr := os.Getenv("GRPC_ADDR")
	if addr == "" {
		addr = ":50051"
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	database, err := db.New(ctx, dsn)
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}
	defer database.Close()
	log.Println("connected to TimescaleDB")

	// Start mock sensor for two greenhouses.
	for _, id := range []string{"gh-alpha", "gh-beta"} {
		gen := mock.NewGenerator(mock.Config{
			GreenhouseID: id,
			Interval:     2 * time.Second,
		}, database)
		go gen.Run(ctx)
		log.Printf("mock sensor started for %s", id)
	}

	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("listen %s: %v", addr, err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterSensorServiceServer(grpcServer, server.New(database))

	// Shutdown when context is cancelled.
	go func() {
		<-ctx.Done()
		log.Println("shutting down gRPC server...")
		grpcServer.GracefulStop()
	}()

	log.Printf("gRPC server listening on %s", addr)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
