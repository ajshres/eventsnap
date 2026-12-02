package auth

import (
	"context"
	"net/http"
	"strings"

	"eventsnap/api/internal/apperr"
)

// IdentityResolver maps a verified OIDC identity to a Principal.
type IdentityResolver interface {
	Resolve(ctx context.Context, id OIDCIdentity) (Principal, error)
}

type oidcAuth struct {
	verifier *OIDCVerifier
	resolver IdentityResolver
}

// NewOIDC authenticates a Bearer ID token and resolves it to a Principal.
func NewOIDC(verifier *OIDCVerifier, resolver IdentityResolver) Authenticator {
	return &oidcAuth{verifier: verifier, resolver: resolver}
}

func (a *oidcAuth) Authenticate(r *http.Request) (Principal, error) {
	h := r.Header.Get("Authorization")
	token, ok := strings.CutPrefix(h, "Bearer ")
	if !ok || token == "" {
		return Principal{}, errUnauthenticated()
	}
	id, err := a.verifier.Verify(r.Context(), token)
	if err != nil {
		return Principal{}, errUnauthenticated()
	}
	return a.resolver.Resolve(r.Context(), id)
}

type chain struct{ first, second Authenticator }

// Chain tries first, then second when first answers unauthenticated.
func Chain(first, second Authenticator) Authenticator { return chain{first, second} }

func (c chain) Authenticate(r *http.Request) (Principal, error) {
	p, err := c.first.Authenticate(r)
	if err == nil {
		return p, nil
	}
	if apperr.CodeOf(err) != apperr.Unauthenticated {
		return Principal{}, err
	}
	return c.second.Authenticate(r)
}
