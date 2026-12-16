package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nq-bank/users-service/internal/store"
)

func TestUsersFlow(t *testing.T) {
	srv := httptest.NewServer(New(store.NewMemory()).Routes())
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/users", "application/json",
		strings.NewReader(`{"email":"a@b.c","name":"Test"}`))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create: status %d", resp.StatusCode)
	}
	resp.Body.Close()

	resp, err = http.Get(srv.URL + "/users")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list: status %d", resp.StatusCode)
	}
	var body struct {
		Users []struct {
			Email string `json:"email"`
		} `json:"users"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if len(body.Users) != 1 || body.Users[0].Email != "a@b.c" {
		t.Fatalf("unexpected users: %+v", body.Users)
	}
}
