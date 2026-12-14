package handler

import (
	"context"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	usersv1 "github.com/nq-bank/proto-contracts/gen/users/v1"
	"github.com/nq-bank/users-service/internal/store"
)

func TestCreateGetList(t *testing.T) {
	h := New(store.NewMemory())
	ctx := context.Background()

	if _, err := h.CreateUser(ctx, &usersv1.CreateUserRequest{Name: "no-email"}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("empty email: got %v, want InvalidArgument", err)
	}

	created, err := h.CreateUser(ctx, &usersv1.CreateUserRequest{Email: "a@b.c", Name: "Test"})
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	if created.GetUser().GetId() == "" {
		t.Fatal("CreateUser returned empty id")
	}

	got, err := h.GetUser(ctx, &usersv1.GetUserRequest{Id: created.GetUser().GetId()})
	if err != nil {
		t.Fatalf("GetUser: %v", err)
	}
	if got.GetUser().GetEmail() != "a@b.c" {
		t.Fatalf("GetUser email = %q, want a@b.c", got.GetUser().GetEmail())
	}

	if _, err := h.GetUser(ctx, &usersv1.GetUserRequest{Id: "missing"}); status.Code(err) != codes.NotFound {
		t.Fatalf("missing user: got %v, want NotFound", err)
	}

	list, err := h.ListUsers(ctx, &usersv1.ListUsersRequest{})
	if err != nil {
		t.Fatalf("ListUsers: %v", err)
	}
	if len(list.GetUsers()) != 1 {
		t.Fatalf("ListUsers len = %d, want 1", len(list.GetUsers()))
	}
}
