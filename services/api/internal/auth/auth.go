// Package auth identifies the caller of a request as a Principal.
// Only a fixed-token dev adapter exists (local); Cognito arrives with T-082.
package auth

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"eventsnap/api/internal/apperr"
)

// Role is a caller's platform role.
type Role string

const (
	RoleClient Role = "client"
	RoleAdmin  Role = "admin"
)

// Principal is the authenticated caller.
type Principal struct {
	UserID, TenantID, Email string
	Role                    Role
}

// Authenticator turns a request into a Principal. Failures are
// *apperr.Error with code unauthenticated.
type Authenticator interface {
	Authenticate(r *http.Request) (Principal, error)
}

var devPrincipals = map[string]Principal{
	"dev-admin":    {UserID: "u-dev-admin", TenantID: "t-platform", Email: "admin@eventsnap.local"},
	"dev-client":   {UserID: "u-dev-client", TenantID: "t-dev-client", Email: "client@eventsnap.local"},
	"dev-client-2": {UserID: "u-dev-client-2", TenantID: "t-dev-client-2", Email: "client2@eventsnap.local"},
}

type dev struct{ adminEmails []string }

// NewDev returns the fixed-token adapter. Admin role comes only from adminEmails.
func NewDev(adminEmails []string) Authenticator { return dev{adminEmails: adminEmails} }

func (d dev) Authenticate(r *http.Request) (Principal, error) {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	p, found := devPrincipals[token]
	if !ok || !found {
		return Principal{}, errUnauthenticated()
	}
	p.Role = RoleClient
	if slices.Contains(d.adminEmails, p.Email) {
		p.Role = RoleAdmin
	}
	return p, nil
}

type disabled struct{}

// NewDisabled returns an adapter that rejects every request.
func NewDisabled() Authenticator { return disabled{} }

func (disabled) Authenticate(*http.Request) (Principal, error) {
	return Principal{}, errUnauthenticated()
}

// New returns the dev adapter when appEnv is "local", else the disabled one.
func New(appEnv string, adminEmails []string) Authenticator {
	if appEnv == "local" {
		return NewDev(adminEmails)
	}
	return NewDisabled()
}

func errUnauthenticated() error {
	return apperr.New(apperr.Unauthenticated, "authentication required")
}

type ctxKey struct{}

// WithPrincipal stores p in the context.
func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, ctxKey{}, p)
}

// FromContext returns the Principal stored by WithPrincipal.
func FromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(ctxKey{}).(Principal)
	return p, ok
}
