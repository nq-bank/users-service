package handler

import (
	"context"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	usersv1 "github.com/nq-bank/proto-contracts/gen/users/v1"
	"github.com/nq-bank/users-service/internal/store"
)

type Handler struct {
	usersv1.UnimplementedUserServiceServer
	store *store.Memory
}

func New(s *store.Memory) *Handler {
	return &Handler{store: s}
}

func (h *Handler) CreateUser(_ context.Context, req *usersv1.CreateUserRequest) (*usersv1.CreateUserResponse, error) {
	if strings.TrimSpace(req.GetEmail()) == "" {
		return nil, status.Error(codes.InvalidArgument, "email is required")
	}
	u := h.store.Create(req.GetEmail(), req.GetName())
	return &usersv1.CreateUserResponse{User: u}, nil
}

func (h *Handler) GetUser(_ context.Context, req *usersv1.GetUserRequest) (*usersv1.GetUserResponse, error) {
	u, ok := h.store.Get(req.GetId())
	if !ok {
		return nil, status.Error(codes.NotFound, "user not found")
	}
	return &usersv1.GetUserResponse{User: u}, nil
}

func (h *Handler) ListUsers(_ context.Context, _ *usersv1.ListUsersRequest) (*usersv1.ListUsersResponse, error) {
	return &usersv1.ListUsersResponse{Users: h.store.List()}, nil
}
