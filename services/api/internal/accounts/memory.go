package accounts

import (
	"context"
	"sort"
	"sync"

	"eventsnap/api/internal/apperr"
)

type memoryRepo struct {
	mu      sync.Mutex
	tenants map[string]Tenant
	users   map[string]User
}

// NewMemoryRepo returns an in-memory Repo, safe for concurrent use.
// Values are copied in and out.
func NewMemoryRepo() Repo {
	return &memoryRepo{tenants: map[string]Tenant{}, users: map[string]User{}}
}

func (m *memoryRepo) GetTenant(_ context.Context, id string) (Tenant, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	t, ok := m.tenants[id]
	if !ok {
		return Tenant{}, apperr.New(apperr.NotFound, "tenant not found")
	}
	return t, nil
}

func (m *memoryRepo) PutTenant(_ context.Context, t Tenant) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tenants[t.ID] = t
	return nil
}

func (m *memoryRepo) GetUser(_ context.Context, id string) (User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[id]
	if !ok {
		return User{}, apperr.New(apperr.NotFound, "user not found")
	}
	return u, nil
}

func (m *memoryRepo) PutUser(_ context.Context, u User) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.users[u.ID] = u
	return nil
}

func (m *memoryRepo) EnsureTenant(_ context.Context, t Tenant) (Tenant, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if cur, ok := m.tenants[t.ID]; ok {
		return cur, nil
	}
	m.tenants[t.ID] = t
	return t, nil
}

func (m *memoryRepo) EnsureUser(_ context.Context, u User) (User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if cur, ok := m.users[u.ID]; ok {
		return cur, nil
	}
	m.users[u.ID] = u
	return u, nil
}

func (m *memoryRepo) ListTenants(_ context.Context) ([]Tenant, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []Tenant{}
	for _, t := range m.tenants {
		if t.Type == "personal" {
			out = append(out, t)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}
