package store

import (
	"fmt"
	"sort"
	"sync"

	usersv1 "github.com/nq-bank/proto-contracts/gen/users/v1"
)

// Memory — in-memory хранилище пользователей (тестовое, не для прода).
type Memory struct {
	mu     sync.RWMutex
	users  map[string]*usersv1.User
	nextID int64
}

func NewMemory() *Memory {
	return &Memory{users: make(map[string]*usersv1.User), nextID: 1}
}

func (m *Memory) Create(email, name string) *usersv1.User {
	m.mu.Lock()
	defer m.mu.Unlock()

	id := fmt.Sprintf("%d", m.nextID)
	m.nextID++

	u := &usersv1.User{Id: id, Email: email, Name: name}
	m.users[id] = u
	return u
}

func (m *Memory) Get(id string) (*usersv1.User, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	u, ok := m.users[id]
	return u, ok
}

func (m *Memory) List() []*usersv1.User {
	m.mu.RLock()
	defer m.mu.RUnlock()

	out := make([]*usersv1.User, 0, len(m.users))
	for _, u := range m.users {
		out = append(out, u)
	}
	// Стабильный порядок для тестов/отладки.
	sort.Slice(out, func(i, j int) bool { return out[i].Id < out[j].Id })
	return out
}
