package auth_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/auth"
)

type fakeResolver struct {
	calls int
	got   auth.OIDCIdentity
	p     auth.Principal
	err   error
}

func (f *fakeResolver) Resolve(_ context.Context, id auth.OIDCIdentity) (auth.Principal, error) {
	f.calls++
	f.got = id
	return f.p, f.err
}

func oidcFixture(t *testing.T) (*auth.OIDCVerifier, func() string) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	jwks := jwksServer(t, key, testKid)
	v := auth.NewOIDCVerifier(testIssuer, testClientID, jwks.URL)
	token := func() string {
		return signRS256(t, key, testKid, map[string]any{
			"iss": testIssuer, "aud": testClientID, "token_use": "id",
			"sub": "abc-123", "email": "asha@example.com", "email_verified": true,
			"identities": []map[string]any{{"providerName": "Google", "userId": "1099"}},
			"iat":        time.Now().Unix(), "exp": time.Now().Add(time.Hour).Unix(),
		})
	}
	return v, token
}

func bearer(token string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	return r
}

func TestOIDCAuthenticatorResolvesVerifiedIdentity(t *testing.T) {
	v, token := oidcFixture(t)
	want := auth.Principal{UserID: "u-1", TenantID: "t-1", Email: "asha@example.com", Role: auth.RoleClient}
	res := &fakeResolver{p: want}

	got, err := auth.NewOIDC(v, res).Authenticate(bearer(token()))
	if err != nil {
		t.Fatalf("Authenticate: %v", err)
	}
	if got != want {
		t.Fatalf("principal = %+v, want %+v", got, want)
	}
	wantID := auth.OIDCIdentity{Issuer: testIssuer, Subject: "abc-123", Provider: "Google", Email: "asha@example.com", EmailVerified: true}
	if res.calls != 1 || res.got != wantID {
		t.Fatalf("resolver calls=%d identity=%+v, want 1 call with %+v", res.calls, res.got, wantID)
	}
}

func TestOIDCAuthenticatorRejectsBadOrMissingTokenWithoutResolving(t *testing.T) {
	v, _ := oidcFixture(t)
	for name, r := range map[string]*http.Request{
		"missing header": bearer(""),
		"garbage token":  bearer("not-a-jwt"),
	} {
		t.Run(name, func(t *testing.T) {
			res := &fakeResolver{}
			_, err := auth.NewOIDC(v, res).Authenticate(r)
			if apperr.CodeOf(err) != apperr.Unauthenticated {
				t.Fatalf("code = %q, want unauthenticated (err %v)", apperr.CodeOf(err), err)
			}
			if err.Error() != "unauthenticated: authentication required" {
				t.Fatalf("error leaks reason: %q", err.Error())
			}
			if res.calls != 0 {
				t.Fatalf("resolver called %d times", res.calls)
			}
		})
	}
}

func TestOIDCAuthenticatorReturnsResolverErrorUnchanged(t *testing.T) {
	v, token := oidcFixture(t)
	want := apperr.New(apperr.EmailRequired, "email required")
	res := &fakeResolver{err: want}

	_, err := auth.NewOIDC(v, res).Authenticate(bearer(token()))
	if err != error(want) {
		t.Fatalf("err = %v, want the resolver's error unchanged", err)
	}
}

type countingAuth struct {
	calls int
	p     auth.Principal
	err   error
}

func (c *countingAuth) Authenticate(*http.Request) (auth.Principal, error) {
	c.calls++
	return c.p, c.err
}

func TestChainUsesDevTokenWithoutCallingOIDC(t *testing.T) {
	second := &countingAuth{}
	got, err := auth.Chain(auth.NewDev(nil), second).Authenticate(bearer("dev-client"))
	if err != nil {
		t.Fatalf("Authenticate: %v", err)
	}
	if got.UserID != "u-dev-client" || second.calls != 0 {
		t.Fatalf("got %+v, second calls %d", got, second.calls)
	}
}

func TestChainFallsThroughToSecondOnUnauthenticated(t *testing.T) {
	v, token := oidcFixture(t)
	want := auth.Principal{UserID: "u-1", Email: "asha@example.com", Role: auth.RoleClient}
	res := &fakeResolver{p: want}

	got, err := auth.Chain(auth.NewDev(nil), auth.NewOIDC(v, res)).Authenticate(bearer(token()))
	if err != nil || got != want {
		t.Fatalf("got %+v, %v; want %+v", got, err, want)
	}
}

func TestChainReturnsOtherErrorFromFirstImmediately(t *testing.T) {
	boom := apperr.New(apperr.EmailRequired, "email required")
	second := &countingAuth{}
	_, err := auth.Chain(&countingAuth{err: boom}, second).Authenticate(bearer("x"))
	if err != error(boom) || second.calls != 0 {
		t.Fatalf("err = %v, second calls %d", err, second.calls)
	}
}
