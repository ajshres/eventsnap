package config_test

import (
	"strings"
	"testing"

	"eventsnap/api/internal/config"
)

func TestLoadOIDC(t *testing.T) {
	cases := []struct {
		name         string
		appEnv       string
		issuer, cid  string
		jwks         string
		wantErrNamed string // empty means no error
	}{
		{"dev missing issuer", "dev", "", "client-1", "", "OIDC_ISSUER"},
		{"dev missing client id", "dev", "https://issuer.example", "", "", "OIDC_CLIENT_ID"},
		{"prod missing issuer", "prod", "", "client-1", "", "OIDC_ISSUER"},
		{"prod missing client id", "prod", "https://issuer.example", "", "", "OIDC_CLIENT_ID"},
		{"dev with both set", "dev", "https://issuer.example", "client-1", "", ""},
		{"prod with both and jwks url", "prod", "https://issuer.example", "client-1", "https://issuer.example/keys", ""},
		{"local with neither", "local", "", "", "", ""},
		{"local with values", "local", "http://localhost:9000", "local-client", "http://localhost:9000/jwks", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("APP_ENV", c.appEnv)
			t.Setenv("MONGO_URI", "mongodb://x/y")
			t.Setenv("OIDC_ISSUER", c.issuer)
			t.Setenv("OIDC_CLIENT_ID", c.cid)
			t.Setenv("OIDC_JWKS_URL", c.jwks)
			cfg, err := config.Load()
			if c.wantErrNamed != "" {
				if err == nil || !strings.Contains(err.Error(), c.wantErrNamed) {
					t.Fatalf("err = %v, want an error naming %s", err, c.wantErrNamed)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if cfg.OIDCIssuer != c.issuer || cfg.OIDCClientID != c.cid || cfg.OIDCJWKSURL != c.jwks {
				t.Errorf("got %q %q %q, want %q %q %q", cfg.OIDCIssuer, cfg.OIDCClientID, cfg.OIDCJWKSURL, c.issuer, c.cid, c.jwks)
			}
		})
	}
}
