package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"

	"github.com/vadim/taskgrpc/internal"
	"github.com/vadim/taskgrpc/internal/storage"
	pb "github.com/vadim/taskgrpc/proto"
)

func main() {
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		dbURL = "postgres://taskgrpc:taskgrpc@localhost:5432/taskgrpc?sslmode=disable"
	}

	port := os.Getenv("GRPC_PORT")
	if port == "" {
		port = "50051"
	}

	pool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		log.Fatalf("db ping: %v", err)
	}
	log.Println("connected to db")

	store := storage.NewTaskStore(pool)
	srv := internal.NewServer(store)

	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterTaskServiceServer(grpcServer, srv)

	fmt.Printf("grpc server on :%s\n", port)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
