package app

import (
	"context"
	"strings"

	"eventsnap/api/internal/accounts"
	"eventsnap/api/internal/auth"
	"eventsnap/api/internal/config"
)

// identityResolver adapts the accounts service to auth.IdentityResolver.
type identityResolver struct{ acc *accounts.Service }

func (r identityResolver) Resolve(ctx context.Context, id auth.OIDCIdentity) (auth.Principal, error) {
	return r.acc.ResolveIdentity(ctx, accounts.Identity{
		Issuer: id.Issuer, Subject: id.Subject, Provider: id.Provider,
		Email: id.Email, EmailVerified: id.EmailVerified,
	})
}

// authenticator builds the request authenticator. The dev adapter is chained
// in only for APP_ENV=local; dev and prod accept OIDC ID tokens alone.
// Without OIDC settings, local keeps the dev adapter only.
func authenticator(cfg config.Config, acc *accounts.Service) auth.Authenticator {
	dev := auth.New(cfg.AppEnv, cfg.AdminEmails)
	if cfg.OIDCIssuer == "" || cfg.OIDCClientID == "" {
		return dev
	}
	jwksURL := cfg.OIDCJWKSURL
	if jwksURL == "" {
		jwksURL = strings.TrimRight(cfg.OIDCIssuer, "/") + "/.well-known/jwks.json"
	}
	oidc := auth.NewOIDC(auth.NewOIDCVerifier(cfg.OIDCIssuer, cfg.OIDCClientID, jwksURL), identityResolver{acc})
	if cfg.AppEnv == "local" {
		return auth.Chain(dev, oidc)
	}
	return oidc
}
