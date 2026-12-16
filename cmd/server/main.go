package main

import (
	"log/slog"
	"net"
	"net/http"
	"os"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	usersv1 "github.com/nq-bank/proto-contracts/gen/users/v1"
	"github.com/nq-bank/users-service/internal/handler"
	"github.com/nq-bank/users-service/internal/httpapi"
	"github.com/nq-bank/users-service/internal/store"
)

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	grpcPort := envOr("GRPC_PORT", "50051")
	httpPort := envOr("HTTP_PORT", "8081")

	st := store.NewMemory()

	lis, err := net.Listen("tcp", ":"+grpcPort)
	if err != nil {
		slog.Error("listen grpc", "err", err)
		os.Exit(1)
	}

	srv := grpc.NewServer()
	usersv1.RegisterUserServiceServer(srv, handler.New(st))
	reflection.Register(srv)

	go func() {
		slog.Info("users-service gRPC listening", "port", grpcPort)
		if err := srv.Serve(lis); err != nil {
			slog.Error("serve grpc", "err", err)
			os.Exit(1)
		}
	}()

	// HTTP-фасад поверх того же store — для браузерного фронта.
	slog.Info("users-service HTTP listening", "port", httpPort)
	if err := http.ListenAndServe(":"+httpPort, httpapi.New(st).Routes()); err != nil {
		slog.Error("serve http", "err", err)
		os.Exit(1)
	}
}
