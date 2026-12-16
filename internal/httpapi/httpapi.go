// Package httpapi — тестовый HTTP-фасад над тем же store, что и gRPC UserService.
// Браузер не умеет обычный gRPC, поэтому для живой связки фронт <-> users-service
// здесь REST поверх общего in-memory хранилища.
package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"

	usersv1 "github.com/nq-bank/proto-contracts/gen/users/v1"
	"github.com/nq-bank/users-service/internal/store"
)

type Handler struct {
	store *store.Memory
}

func New(s *store.Memory) *Handler {
	return &Handler{store: s}
}

// Routes возвращает mux с CORS (фронт ходит с другого origin).
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", h.healthz)
	mux.HandleFunc("GET /users", h.listUsers)
	mux.HandleFunc("POST /users", h.createUser)
	return cors(mux)
}

type userJSON struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

func toJSON(u *usersv1.User) userJSON {
	return userJSON{ID: u.GetId(), Email: u.GetEmail(), Name: u.GetName()}
}

func (h *Handler) healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) listUsers(w http.ResponseWriter, _ *http.Request) {
	users := h.store.List()
	out := make([]userJSON, 0, len(users))
	for _, u := range users {
		out = append(out, toJSON(u))
	}
	writeJSON(w, http.StatusOK, map[string]any{"users": out})
}

func (h *Handler) createUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
		Name  string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	if strings.TrimSpace(req.Email) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "email is required"})
		return
	}
	u := h.store.Create(req.Email, req.Name)
	writeJSON(w, http.StatusCreated, map[string]any{"user": toJSON(u)})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
