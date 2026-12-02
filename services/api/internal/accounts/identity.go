package accounts

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"strings"

	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/auth"
)

// Identity is one sign-in identity as the OIDC adapter reads it from a
// verified ID token (ADR 0019). Issuer and Subject identify it; Provider is
// Cognito's provider name ("Google", "Facebook", "Outlook").
type Identity struct {
	Issuer, Subject, Provider, Email string
	EmailVerified                    bool
}

// platformTenantID is the one tenant every admin belongs to.
const platformTenantID = "t-platform"

// Option configures a Service.
type Option func(*Service)

// WithAdmins sets the admin allowlist, matched case-insensitively on the
// trusted email at first sign-in.
func WithAdmins(emails []string) Option {
	return func(s *Service) {
		for _, e := range emails {
			if e = normalizeEmail(e); e != "" {
				s.admins[e] = true
			}
		}
	}
}

// WithIDs sets the generator of new user and tenant IDs. It must be safe
// for concurrent use.
func WithIDs(gen func() string) Option {
	return func(s *Service) { s.newID = gen }
}

func randomID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func normalizeEmail(e string) string { return strings.ToLower(strings.TrimSpace(e)) }

// trustedEmail returns the identity's email when its provider vouches for it.
// ok is false for an unknown provider.
func trustedEmail(id Identity) (email string, ok bool) {
	email = normalizeEmail(id.Email)
	switch id.Provider {
	case "Google":
		if !id.EmailVerified {
			return "", true
		}
		return email, true
	case "Facebook", "Outlook":
		return email, true
	}
	return "", false
}

func principalOf(u User) auth.Principal {
	return auth.Principal{UserID: u.ID, TenantID: u.TenantID, Email: u.Email, Role: u.Role}
}

// ResolveIdentity maps a sign-in identity to its principal (ADR 0019, MT-1):
// a known identity resolves to its user; else a trusted email matching a
// user links the identity to that user; else a new user and tenant are
// created. Linking happens only through a trusted email.
func (s *Service) ResolveIdentity(ctx context.Context, id Identity) (auth.Principal, error) {
	email, known := trustedEmail(id)
	if !known {
		return auth.Principal{}, apperr.New(apperr.Unauthenticated, "sign-in provider not accepted")
	}
	if u, err := s.repo.UserByIdentity(ctx, id.Issuer, id.Subject); err == nil {
		return principalOf(u), nil
	} else if !isNotFound(err) {
		return auth.Principal{}, err
	}
	if email == "" {
		return auth.Principal{}, apperr.New(apperr.EmailRequired, "a verified email is required to sign in")
	}

	u, err := s.repo.UserByEmail(ctx, email)
	if isNotFound(err) {
		u, err = s.repo.EnsureUser(ctx, s.newUser(email))
	}
	if err != nil {
		return auth.Principal{}, err
	}
	// The tenant is ensured for whichever user is stored (ours, or the winner
	// of a concurrent first sign-in), before the identity is linked: a linked
	// identity always has a tenant, and no tenant is made for a user that lost.
	p := principalOf(u)
	if _, err := s.repo.EnsureTenant(ctx, newTenant(p)); err != nil {
		return auth.Principal{}, err
	}
	if err := s.repo.AddIdentity(ctx, u.ID, Identity{Issuer: id.Issuer, Subject: id.Subject, Provider: id.Provider}); err != nil {
		return auth.Principal{}, err
	}
	return p, nil
}

func (s *Service) newUser(email string) User {
	u := User{ID: "u-" + s.newID(), TenantID: "t-" + s.newID(), Email: email, Role: auth.RoleClient, CreatedAt: s.now()}
	if s.admins[email] {
		u.TenantID, u.Role = platformTenantID, auth.RoleAdmin
	}
	return u
}
