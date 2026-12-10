package accounts

import (
	"context"
	"errors"
	"sort"
	"strings"
	"sync"

	"eventsnap/api/internal/apperr"
)

type memoryRepo struct {
	mu      sync.Mutex
	tenants map[string]Tenant
	users   map[string]User
	// identities maps issuer+"\x00"+subject to a user ID.
	identities map[string]string
}

// NewMemoryRepo returns an in-memory Repo, safe for concurrent use.
// Values are copied in and out.
func NewMemoryRepo() Repo {
	return &memoryRepo{tenants: map[string]Tenant{}, users: map[string]User{}, identities: map[string]string{}}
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
	if cur, ok := m.userByEmail(u.Email); ok {
		return cur, nil
	}
	m.users[u.ID] = u
	return u, nil
}

// userByEmail finds a user by email, ignoring case; the caller holds mu.
func (m *memoryRepo) userByEmail(email string) (User, bool) {
	email = normalizeEmail(email)
	if email == "" {
		return User{}, false
	}
	for _, u := range m.users {
		if normalizeEmail(u.Email) == email {
			return u, true
		}
	}
	return User{}, false
}

func identityKey(issuer, subject string) string { return issuer + "\x00" + subject }

func (m *memoryRepo) UserByIdentity(_ context.Context, issuer, subject string) (User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if u, ok := m.users[m.identities[identityKey(issuer, subject)]]; ok {
		return u, nil
	}
	return User{}, apperr.New(apperr.NotFound, "user not found")
}

func (m *memoryRepo) UserByEmail(_ context.Context, email string) (User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if u, ok := m.userByEmail(email); ok {
		return u, nil
	}
	return User{}, apperr.New(apperr.NotFound, "user not found")
}

func (m *memoryRepo) AddIdentity(_ context.Context, userID string, id Identity) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.users[userID]; !ok {
		return apperr.New(apperr.NotFound, "user not found")
	}
	key := identityKey(id.Issuer, id.Subject)
	if cur, ok := m.identities[key]; ok && cur != userID {
		return errors.New("accounts: identity already linked to another user")
	}
	m.identities[key] = userID
	return nil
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

func (m *memoryRepo) SearchTenants(_ context.Context, q TenantQuery) ([]Tenant, int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	needle := strings.ToLower(q.Q)
	type row struct {
		t     Tenant
		email string
	}
	rows := []row{}
	for _, t := range m.tenants {
		if t.Type != "personal" {
			continue
		}
		owner := m.users[t.OwnerUserID]
		email := strings.ToLower(owner.Email)
		if needle != "" && !strings.Contains(email, needle) && !strings.Contains(strings.ToLower(owner.DisplayName), needle) {
			continue
		}
		rows = append(rows, row{t, email})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].email != rows[j].email {
			return rows[i].email < rows[j].email
		}
		return rows[i].t.ID < rows[j].t.ID
	})
	total := len(rows)
	start := (q.Page - 1) * q.PageSize
	if start > total {
		start = total
	}
	end := start + q.PageSize
	if end > total {
		end = total
	}
	out := make([]Tenant, 0, end-start)
	for _, r := range rows[start:end] {
		out = append(out, r.t)
	}
	return out, total, nil
}
