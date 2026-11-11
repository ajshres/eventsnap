package auth_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/auth"
)

func req(header string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	if header != "" {
		r.Header.Set("Authorization", header)
	}
	return r
}

func TestDevAdapterYieldsFixedPrincipals(t *testing.T) {
	a := auth.New("local", []string{"admin@eventsnap.local"})
	cases := []struct {
		token string
		want  auth.Principal
	}{
		{"dev-admin", auth.Principal{UserID: "u-dev-admin", TenantID: "t-platform", Email: "admin@eventsnap.local", Role: auth.RoleAdmin}},
		{"dev-client", auth.Principal{UserID: "u-dev-client", TenantID: "t-dev-client", Email: "client@eventsnap.local", Role: auth.RoleClient}},
		{"dev-client-2", auth.Principal{UserID: "u-dev-client-2", TenantID: "t-dev-client-2", Email: "client2@eventsnap.local", Role: auth.RoleClient}},
	}
	for _, c := range cases {
		got, err := a.Authenticate(req("Bearer " + c.token))
		if err != nil {
			t.Fatalf("%s: unexpected error %v", c.token, err)
		}
		if got != c.want {
			t.Errorf("%s: got %+v, want %+v", c.token, got, c.want)
		}
	}
}

func TestAdminRoleComesOnlyFromAllowlist(t *testing.T) {
	got, err := auth.NewDev(nil).Authenticate(req("Bearer dev-admin"))
	if err != nil {
		t.Fatal(err)
	}
	if got.Role != auth.RoleClient {
		t.Fatalf("role = %q, want client without allowlist", got.Role)
	}
}

func TestDevAdapterRejectsBadCredentials(t *testing.T) {
	a := auth.New("local", []string{"admin@eventsnap.local"})
	cases := map[string]string{
		"missing header": "",
		"wrong scheme":   "Basic dev-admin",
		"unknown token":  "Bearer nope",
	}
	for name, h := range cases {
		_, err := a.Authenticate(req(h))
		if apperr.CodeOf(err) != apperr.Unauthenticated {
			t.Errorf("%s: code = %q (err %v), want unauthenticated", name, apperr.CodeOf(err), err)
		}
	}
}

func TestDevTokensRejectedOutsideLocal(t *testing.T) {
	for _, env := range []string{"prod", ""} {
		a := auth.New(env, []string{"admin@eventsnap.local"})
		for _, tok := range []string{"dev-admin", "dev-client", "dev-client-2"} {
			_, err := a.Authenticate(req("Bearer " + tok))
			if apperr.CodeOf(err) != apperr.Unauthenticated {
				t.Errorf("env %q token %s: code = %q, want unauthenticated", env, tok, apperr.CodeOf(err))
			}
		}
	}
}

func TestPrincipalContextRoundTrip(t *testing.T) {
	p := auth.Principal{UserID: "u1", TenantID: "t1", Email: "a@b.c", Role: auth.RoleClient}
	got, ok := auth.FromContext(auth.WithPrincipal(context.Background(), p))
	if !ok || got != p {
		t.Fatalf("got %+v ok=%v, want %+v", got, ok, p)
	}
}

func TestFromContextEmpty(t *testing.T) {
	if _, ok := auth.FromContext(context.Background()); ok {
		t.Fatal("ok = true on empty context")
	}
}
