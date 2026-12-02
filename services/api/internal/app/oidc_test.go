package app_test

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"eventsnap/api/internal/app"
	"eventsnap/api/internal/config"
)

const (
	oidcIssuer   = "https://cognito-idp.example.com/pool"
	oidcClientID = "client-123"
	oidcKid      = "kid-1"
)

type oidcFixture struct {
	key *rsa.PrivateKey
	cfg config.Config
}

func newOIDCFixture(t *testing.T) *oidcFixture {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	b64 := base64.RawURLEncoding.EncodeToString
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{
			"kty": "RSA", "alg": "RS256", "use": "sig", "kid": oidcKid,
			"n": b64(key.N.Bytes()), "e": b64(big.NewInt(int64(key.E)).Bytes()),
		}}})
	}))
	t.Cleanup(jwks.Close)
	return &oidcFixture{key: key, cfg: config.Config{
		AppEnv: "local", OIDCIssuer: oidcIssuer, OIDCClientID: oidcClientID, OIDCJWKSURL: jwks.URL,
		AdminEmails: []string{"boss@example.com"},
	}}
}

func (f *oidcFixture) token(t *testing.T, sub, email, provider string) string {
	t.Helper()
	b64 := base64.RawURLEncoding.EncodeToString
	claims := map[string]any{
		"iss": oidcIssuer, "aud": oidcClientID, "token_use": "id", "sub": sub,
		"identities": []map[string]any{{"providerName": provider, "userId": sub}},
		"iat":        time.Now().Unix(), "exp": time.Now().Add(time.Hour).Unix(),
	}
	if email != "" {
		claims["email"], claims["email_verified"] = email, true
	}
	hdr, _ := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT", "kid": oidcKid})
	pl, _ := json.Marshal(claims)
	signing := b64(hdr) + "." + b64(pl)
	sum := sha256.Sum256([]byte(signing))
	sig, err := rsa.SignPKCS1v15(rand.Reader, f.key, crypto.SHA256, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	return signing + "." + b64(sig)
}

func get(h http.Handler, path, bearer string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", path, strings.NewReader(""))
	req.Header.Set("Authorization", "Bearer "+bearer)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

type meBody struct {
	User struct {
		ID    string `json:"id"`
		Email string `json:"email"`
		Role  string `json:"role"`
	} `json:"user"`
}

func (f *oidcFixture) build(t *testing.T) http.Handler {
	t.Helper()
	h, err := app.Build(f.cfg)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestBuildOIDCSignInResolvesTheSameUserOnEveryRequest(t *testing.T) {
	f := newOIDCFixture(t)
	h := f.build(t)
	tok := f.token(t, "abc-123", "asha@example.com", "Google")

	var ids [2]string
	for i := range ids {
		rec := get(h, "/api/me", tok)
		if rec.Code != 200 {
			t.Fatalf("request %d: GET /api/me = %d: %s", i+1, rec.Code, rec.Body)
		}
		var me meBody
		if err := json.Unmarshal(rec.Body.Bytes(), &me); err != nil {
			t.Fatal(err)
		}
		if me.User.Email != "asha@example.com" || me.User.ID == "" {
			t.Fatalf("user = %+v, want email asha@example.com and an id", me.User)
		}
		ids[i] = me.User.ID
	}
	if ids[0] != ids[1] {
		t.Fatalf("user ids differ across requests: %q vs %q", ids[0], ids[1])
	}
}

func TestBuildOIDCStillAcceptsTheDevTokenInLocal(t *testing.T) {
	f := newOIDCFixture(t)
	if rec := get(f.build(t), "/api/me", "dev-client"); rec.Code != 200 {
		t.Fatalf("dev-client = %d: %s", rec.Code, rec.Body)
	}
}

func TestBuildOIDCSignInOfAnAdminEmailGetsTheAdminRole(t *testing.T) {
	f := newOIDCFixture(t)
	h := f.build(t)
	rec := get(h, "/api/me", f.token(t, "boss-1", "boss@example.com", "Google"))
	if rec.Code != 200 {
		t.Fatalf("GET /api/me = %d: %s", rec.Code, rec.Body)
	}
	var me meBody
	_ = json.Unmarshal(rec.Body.Bytes(), &me)
	if me.User.Role != "admin" {
		t.Fatalf("role = %q, want admin", me.User.Role)
	}
}

func TestBuildOIDCSignInWithoutEmailAnswersEmailRequired(t *testing.T) {
	f := newOIDCFixture(t)
	rec := get(f.build(t), "/api/me", f.token(t, "fb-1", "", "Facebook"))
	if rec.Code != 403 {
		t.Fatalf("status = %d, want 403: %s", rec.Code, rec.Body)
	}
	var body struct {
		Code string `json:"code"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if body.Code != "email_required" {
		t.Fatalf("code = %q, want email_required", body.Code)
	}
}

func TestBuildOIDCRejectsAGarbageBearer(t *testing.T) {
	f := newOIDCFixture(t)
	if rec := get(f.build(t), "/api/me", "not-a-jwt"); rec.Code != 401 {
		t.Fatalf("garbage bearer = %d, want 401: %s", rec.Code, rec.Body)
	}
}

func TestBuildOIDCFetchesKeysFromTheIssuerWellKnownPathByDefault(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	b64 := base64.RawURLEncoding.EncodeToString
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/.well-known/jwks.json" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{
			"kty": "RSA", "alg": "RS256", "use": "sig", "kid": oidcKid,
			"n": b64(key.N.Bytes()), "e": b64(big.NewInt(int64(key.E)).Bytes()),
		}}})
	}))
	t.Cleanup(srv.Close)

	hdr, _ := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT", "kid": oidcKid})
	pl, _ := json.Marshal(map[string]any{
		"iss": srv.URL, "aud": oidcClientID, "token_use": "id", "sub": "abc-9",
		"email": "asha@example.com", "email_verified": true,
		"identities": []map[string]any{{"providerName": "Google", "userId": "9"}},
		"iat":        time.Now().Unix(), "exp": time.Now().Add(time.Hour).Unix(),
	})
	signing := b64(hdr) + "." + b64(pl)
	sum := sha256.Sum256([]byte(signing))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		t.Fatal(err)
	}

	h, err := app.Build(config.Config{AppEnv: "local", OIDCIssuer: srv.URL, OIDCClientID: oidcClientID})
	if err != nil {
		t.Fatal(err)
	}
	if rec := get(h, "/api/me", signing+"."+b64(sig)); rec.Code != 200 {
		t.Fatalf("GET /api/me = %d: %s", rec.Code, rec.Body)
	}
}

func TestBuildOIDCOutsideLocalRefusesTheDevToken(t *testing.T) {
	f := newOIDCFixture(t)
	f.cfg.AppEnv = "dev"
	h, err := app.Build(f.cfg)
	if err != nil {
		t.Fatal(err)
	}
	if rec := get(h, "/api/me", "dev-client"); rec.Code != 401 {
		t.Fatalf("dev-client in dev = %d, want 401: %s", rec.Code, rec.Body)
	}
}
