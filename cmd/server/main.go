package main

import (
	"log/slog"
	"net"
	"os"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	usersv1 "github.com/nq-bank/proto-contracts/gen/users/v1"
	"github.com/nq-bank/users-service/internal/handler"
	"github.com/nq-bank/users-service/internal/store"
)

func main() {
	port := os.Getenv("GRPC_PORT")
	if port == "" {
		port = "50051"
	}

	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		slog.Error("listen", "err", err)
		os.Exit(1)
	}

	srv := grpc.NewServer()
	usersv1.RegisterUserServiceServer(srv, handler.New(store.NewMemory()))
	reflection.Register(srv)

	slog.Info("users-service listening", "port", port)
	if err := srv.Serve(lis); err != nil {
		slog.Error("serve", "err", err)
		os.Exit(1)
	}
}
