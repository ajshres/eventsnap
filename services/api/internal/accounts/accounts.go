// Package accounts owns tenants, users and entitlements.
//
// Every user belongs to exactly one tenant, created on the user's first
// authenticated call (MT-1): a personal tenant for clients, a platform
// tenant for admins. A tenant carries its own entitlements record, copied
// from the plan seed at creation and never re-read from the plan afterwards,
// so an admin can edit one tenant's limits (MT-5). Other modules read limits
// through Service.Entitlements.
package accounts

import (
	"context"
	"errors"
	"time"

	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/auth"
)

// Entitlements are a tenant's limits. Zero MaxEvents and LiveWallMax mean unlimited.
type Entitlements struct {
	MaxEvents                      int
	PhotosPerGuest, VideosPerGuest int
	PhotoMaxMB, VideoMaxMB         int
	EventCapGB                     int
	RetentionDays, WindowDays      int
	LiveWallMax                    int
}

// Flags are per-tenant switches.
type Flags struct {
	BypassCompression bool
}

// Tenant is the unit that owns all user content.
type Tenant struct {
	ID          string
	Type        string // "personal" | "platform"
	OwnerUserID string
	Plan        string // "free" | "pro" | "premium" | "custom" | "platform"
	Entitlements
	Flags
}

// User is an authenticated person belonging to one tenant.
type User struct {
	ID, TenantID, Email, DisplayName string
	Role                             auth.Role
	CreatedAt                        time.Time
}

// Me is the caller's user, tenant and current usage.
type Me struct {
	User
	Tenant
	EventsUsed int
}

// TenantQuery is a search and a page request over client tenants.
type TenantQuery struct {
	Q        string
	Page     int
	PageSize int
}

// TenantPage is one page of tenant summaries and the total number of matches.
type TenantPage struct {
	Items    []TenantSummary
	Total    int
	Page     int
	PageSize int
}

// Repo is the storage port for tenants and users. Not found is apperr.NotFound.
type Repo interface {
	GetTenant(ctx context.Context, id string) (Tenant, error)
	PutTenant(ctx context.Context, t Tenant) error
	GetUser(ctx context.Context, id string) (User, error)
	PutUser(ctx context.Context, u User) error
	// EnsureTenant stores t if absent and returns the stored record; an existing one is never overwritten.
	EnsureTenant(ctx context.Context, t Tenant) (Tenant, error)
	// EnsureUser stores u if absent and returns the stored record; an existing one is never overwritten.
	// One email, one user: when another user already holds u's email (any case), nothing is stored and
	// that user is returned. Safe under concurrent calls.
	EnsureUser(ctx context.Context, u User) (User, error)
	// ListTenants returns every personal (client) tenant, sorted by ID.
	ListTenants(ctx context.Context) ([]Tenant, error)
	// SearchTenants returns one page of personal tenants whose owner's email or display name contains
	// q (case-insensitive, literal), ordered by owner email (case-insensitive) then tenant ID, plus the
	// total number of matches. Page is 1-based; Page and PageSize must already be valid.
	SearchTenants(ctx context.Context, q TenantQuery) ([]Tenant, int, error)
	// UserByIdentity returns the user holding the sign-in identity (issuer, subject).
	UserByIdentity(ctx context.Context, issuer, subject string) (User, error)
	// UserByEmail returns the user with this email, compared case-insensitively.
	UserByEmail(ctx context.Context, email string) (User, error)
	// AddIdentity links a sign-in identity to a user; linking it again is a no-op.
	AddIdentity(ctx context.Context, userID string, id Identity) error
}

// EventCounter reports how many active events a tenant has.
type EventCounter interface {
	CountActive(ctx context.Context, tenantID string) (int, error)
}

// Service is the accounts module.
type Service struct {
	repo    Repo
	counter EventCounter
	now     func() time.Time
	admins  map[string]bool
	newID   func() string
}

// New returns a Service. By default no one is an admin through
// ResolveIdentity and new IDs are random hex.
func New(repo Repo, counter EventCounter, now func() time.Time, opts ...Option) *Service {
	s := &Service{repo: repo, counter: counter, now: now, admins: map[string]bool{}, newID: randomID}
	for _, o := range opts {
		o(s)
	}
	return s
}

func isNotFound(err error) bool { return apperr.CodeOf(err) == apperr.NotFound }

// Ensure creates the caller's tenant and user on first call and returns them.
// Existing records are never overwritten.
func (s *Service) Ensure(ctx context.Context, p auth.Principal) (Me, error) {
	tenant, err := s.repo.EnsureTenant(ctx, newTenant(p))
	if err != nil {
		return Me{}, err
	}
	user, err := s.repo.EnsureUser(ctx, User{ID: p.UserID, TenantID: p.TenantID, Email: p.Email, Role: p.Role, CreatedAt: s.now()})
	if err != nil {
		return Me{}, err
	}
	return Me{User: user, Tenant: tenant}, nil
}

// Me returns the caller's records and usage, creating them if needed.
// Admins bypass compression (TR-16); this is computed, never stored.
func (s *Service) Me(ctx context.Context, p auth.Principal) (Me, error) {
	me, err := s.Ensure(ctx, p)
	if err != nil {
		return Me{}, err
	}
	used, err := s.counter.CountActive(ctx, me.Tenant.ID)
	if err != nil {
		return Me{}, err
	}
	me.EventsUsed = used
	if me.User.Role == auth.RoleAdmin {
		me.Tenant.Flags.BypassCompression = true
	}
	return me, nil
}

// Entitlements returns a tenant's stored limits.
func (s *Service) Entitlements(ctx context.Context, tenantID string) (Entitlements, error) {
	t, err := s.repo.GetTenant(ctx, tenantID)
	if err != nil {
		return Entitlements{}, err
	}
	return t.Entitlements, nil
}

// Compression returns "bypass" for flagged tenants and the platform tenant
// (TR-16, computed in code), else "standard".
func (s *Service) Compression(ctx context.Context, tenantID string) (string, error) {
	t, err := s.repo.GetTenant(ctx, tenantID)
	if err != nil {
		return "", err
	}
	if t.Flags.BypassCompression || t.Type == "platform" {
		return "bypass", nil
	}
	return "standard", nil
}

// OwnerEmail returns the email of the tenant's owner.
func (s *Service) OwnerEmail(ctx context.Context, tenantID string) (string, error) {
	t, err := s.repo.GetTenant(ctx, tenantID)
	if err != nil {
		return "", err
	}
	u, err := s.repo.GetUser(ctx, t.OwnerUserID)
	if err != nil {
		return "", err
	}
	if u.Email == "" {
		return "", errors.New("accounts: owner has no email")
	}
	return u.Email, nil
}
