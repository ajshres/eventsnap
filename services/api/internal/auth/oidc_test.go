package auth_test

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"eventsnap/api/internal/auth"
)

const (
	testIssuer   = "https://cognito-idp.eu-west-1.amazonaws.com/eu-west-1_TEST"
	testClientID = "eventsnap-web"
	testKid      = "key-1"
)

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

// signRS256 signs claims as a JWT with the given key, using only the stdlib.
func signRS256(t *testing.T, key *rsa.PrivateKey, kid string, claims map[string]any) string {
	t.Helper()
	return signWithHeader(t, key, map[string]string{"alg": "RS256", "typ": "JWT", "kid": kid}, claims)
}

// signWithHeader signs claims with an arbitrary JWT header.
func signWithHeader(t *testing.T, key *rsa.PrivateKey, hdr map[string]string, claims map[string]any) string {
	t.Helper()
	header, _ := json.Marshal(hdr)
	payload, err := json.Marshal(claims)
	if err != nil {
		t.Fatal(err)
	}
	signing := b64(header) + "." + b64(payload)
	sum := sha256.Sum256([]byte(signing))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	return signing + "." + b64(sig)
}

// jwksServer serves the public half of key as a JWKS under kid.
func jwksServer(t *testing.T, key *rsa.PrivateKey, kid string) *httptest.Server {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"keys": []map[string]string{{
		"kty": "RSA", "alg": "RS256", "use": "sig", "kid": kid,
		"n": b64(key.N.Bytes()),
		"e": b64(big.NewInt(int64(key.E)).Bytes()),
	}}})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestOIDCVerifierAcceptsValidIDTokenAndMapsClaims(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	jwks := jwksServer(t, key, testKid)
	v := auth.NewOIDCVerifier(testIssuer, testClientID, jwks.URL)

	token := signRS256(t, key, testKid, map[string]any{
		"iss":            testIssuer,
		"aud":            testClientID,
		"token_use":      "id",
		"sub":            "abc-123",
		"email":          "asha@example.com",
		"email_verified": true,
		"identities":     []map[string]any{{"providerName": "Google", "userId": "1099"}},
		"iat":            time.Now().Unix(),
		"exp":            time.Now().Add(time.Hour).Unix(),
	})

	got, err := v.Verify(context.Background(), token)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	want := auth.OIDCIdentity{
		Issuer:        testIssuer,
		Subject:       "abc-123",
		Provider:      "Google",
		Email:         "asha@example.com",
		EmailVerified: true,
	}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestOIDCVerifierRejectsBadTokensAndAcceptsEdgeInsideSkew(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	other, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	jwks := jwksServer(t, key, testKid)
	now := time.Unix(1_800_000_000, 0)
	v := auth.NewOIDCVerifier(testIssuer, testClientID, jwks.URL, auth.WithClock(func() time.Time { return now }))

	claims := func(mod func(map[string]any)) map[string]any {
		c := map[string]any{
			"iss": testIssuer, "aud": testClientID, "token_use": "id",
			"sub": "abc-123", "email": "asha@example.com", "email_verified": true,
			"iat": now.Unix(), "exp": now.Add(time.Hour).Unix(),
		}
		mod(c)
		return c
	}
	good := func(mod func(map[string]any)) string { return signRS256(t, key, testKid, claims(mod)) }
	hdr := func(alg, kid string) map[string]string {
		return map[string]string{"alg": alg, "typ": "JWT", "kid": kid}
	}

	cases := []struct {
		name    string
		token   string
		wantErr bool
	}{
		{"wrong iss", good(func(c map[string]any) { c["iss"] = "https://evil.example.com" }), true},
		{"wrong aud string", good(func(c map[string]any) { c["aud"] = "other-client" }), true},
		{"aud array without clientID", good(func(c map[string]any) { c["aud"] = []string{"a", "b"} }), true},
		{"token_use access", good(func(c map[string]any) { c["token_use"] = "access" }), true},
		{"expired beyond skew", good(func(c map[string]any) { c["exp"] = now.Add(-61 * time.Second).Unix() }), true},
		{"nbf in future beyond skew", good(func(c map[string]any) { c["nbf"] = now.Add(61 * time.Second).Unix() }), true},
		{"missing exp", good(func(c map[string]any) { delete(c, "exp") }), true},
		{"alg HS256", signWithHeader(t, key, hdr("HS256", testKid), claims(func(map[string]any) {})), true},
		{"alg none", signWithHeader(t, key, hdr("none", testKid), claims(func(map[string]any) {})), true},
		{"signed by a different key", signRS256(t, other, testKid, claims(func(map[string]any) {})), true},
		{"unknown kid", signRS256(t, key, "no-such-key", claims(func(map[string]any) {})), true},
		{"malformed token", "not-a-jwt", true},
		{"exp just inside skew", good(func(c map[string]any) { c["exp"] = now.Add(-59 * time.Second).Unix() }), false},
		{"nbf just inside skew", good(func(c map[string]any) { c["nbf"] = now.Add(59 * time.Second).Unix() }), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := v.Verify(context.Background(), tc.token)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("Verify accepted token, got %+v", got)
				}
				if got != (auth.OIDCIdentity{}) {
					t.Fatalf("identity returned with error: %+v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("Verify: %v", err)
			}
		})
	}
}

// jwksEntry is one public key served by countingJWKS.
type jwksEntry struct {
	key *rsa.PrivateKey
	kid string
}

// countingJWKS serves a swappable key set and counts how often it is fetched.
type countingJWKS struct {
	*httptest.Server
	fetches atomic.Int32
	mu      sync.Mutex
	body    []byte
}

func newCountingJWKS(t *testing.T, entries ...jwksEntry) *countingJWKS {
	t.Helper()
	c := &countingJWKS{}
	c.set(entries...)
	c.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		c.fetches.Add(1)
		c.mu.Lock()
		body := c.body
		c.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	t.Cleanup(c.Close)
	return c
}

func (c *countingJWKS) set(entries ...jwksEntry) {
	keys := []map[string]string{}
	for _, e := range entries {
		keys = append(keys, map[string]string{
			"kty": "RSA", "alg": "RS256", "use": "sig", "kid": e.kid,
			"n": b64(e.key.N.Bytes()),
			"e": b64(big.NewInt(int64(e.key.E)).Bytes()),
		})
	}
	body, _ := json.Marshal(map[string]any{"keys": keys})
	c.mu.Lock()
	c.body = body
	c.mu.Unlock()
}

func (c *countingJWKS) count() int { return int(c.fetches.Load()) }

// jwksCacheFixture builds a verifier with a controllable clock over a counting JWKS.
func jwksCacheFixture(t *testing.T, entries ...jwksEntry) (*auth.OIDCVerifier, *countingJWKS, func(string) string, func(time.Duration)) {
	t.Helper()
	jwks := newCountingJWKS(t, entries...)
	now := time.Unix(1_800_000_000, 0)
	v := auth.NewOIDCVerifier(testIssuer, testClientID, jwks.URL, auth.WithClock(func() time.Time { return now }))
	tokenFor := func(kid string) string {
		for _, e := range entries {
			if e.kid == kid {
				return signedBy(t, e.key, kid, now)
			}
		}
		stranger, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			t.Fatal(err)
		}
		return signedBy(t, stranger, kid, now)
	}
	return v, jwks, tokenFor, func(d time.Duration) { now = now.Add(d) }
}

func signedBy(t *testing.T, key *rsa.PrivateKey, kid string, now time.Time) string {
	t.Helper()
	return signRS256(t, key, kid, map[string]any{
		"iss": testIssuer, "aud": testClientID, "token_use": "id",
		"sub": "abc-123", "email": "asha@example.com", "email_verified": true,
		"iat": now.Unix(), "exp": now.Add(time.Hour).Unix(),
	})
}

func newKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func TestOIDCVerifierCachesJWKSAcrossVerifies(t *testing.T) {
	key := newKey(t)
	v, jwks, tokenFor, _ := jwksCacheFixture(t, jwksEntry{key, testKid})

	for i := 0; i < 3; i++ {
		if _, err := v.Verify(context.Background(), tokenFor(testKid)); err != nil {
			t.Fatalf("Verify #%d: %v", i+1, err)
		}
	}
	if got := jwks.count(); got != 1 {
		t.Fatalf("JWKS fetched %d times for 3 Verify calls with a known kid, want 1", got)
	}
}

func TestOIDCVerifierRefetchesJWKSWhenKidIsRotatedIn(t *testing.T) {
	oldKey, newK := newKey(t), newKey(t)
	v, jwks, tokenFor, advance := jwksCacheFixture(t, jwksEntry{oldKey, "key-1"}, jwksEntry{newK, "key-2"})
	// The server starts out publishing only key-1.
	jwks.set(jwksEntry{oldKey, "key-1"})

	if _, err := v.Verify(context.Background(), tokenFor("key-1")); err != nil {
		t.Fatalf("Verify key-1: %v", err)
	}
	// Rotation: key-2 appears, time passes beyond any refetch interval.
	jwks.set(jwksEntry{oldKey, "key-1"}, jwksEntry{newK, "key-2"})
	advance(time.Minute)

	if _, err := v.Verify(context.Background(), tokenFor("key-2")); err != nil {
		t.Fatalf("Verify rotated key-2: %v", err)
	}
	if got := jwks.count(); got != 2 {
		t.Fatalf("JWKS fetched %d times after rotation, want 2", got)
	}
	// Both keys are now cached.
	for _, kid := range []string{"key-1", "key-2"} {
		if _, err := v.Verify(context.Background(), tokenFor(kid)); err != nil {
			t.Fatalf("Verify %s after rotation: %v", kid, err)
		}
	}
	if got := jwks.count(); got != 2 {
		t.Fatalf("JWKS fetched %d times, want still 2 once both kids are cached", got)
	}
}

func TestOIDCVerifierLimitsJWKSRefetchesForUnknownKids(t *testing.T) {
	key := newKey(t)
	v, jwks, tokenFor, advance := jwksCacheFixture(t, jwksEntry{key, testKid})
	ctx := context.Background()

	if _, err := v.Verify(ctx, tokenFor("ghost-1")); err == nil {
		t.Fatal("Verify accepted a token with an unknown kid")
	}
	if got := jwks.count(); got != 1 {
		t.Fatalf("first unknown-kid Verify fetched JWKS %d times, want 1", got)
	}

	// Inside the minimum refetch interval (10 s): rejected without another fetch.
	advance(5 * time.Second)
	for _, kid := range []string{"ghost-2", "ghost-3"} {
		if _, err := v.Verify(ctx, tokenFor(kid)); err == nil {
			t.Fatalf("Verify accepted unknown kid %s", kid)
		}
	}
	if got := jwks.count(); got != 1 {
		t.Fatalf("JWKS fetched %d times for unknown kids inside the interval, want 1", got)
	}

	// After the interval: exactly one more refetch, still rejected.
	advance(6 * time.Second)
	if _, err := v.Verify(ctx, tokenFor("ghost-4")); err == nil {
		t.Fatal("Verify accepted unknown kid ghost-4")
	}
	if got := jwks.count(); got != 2 {
		t.Fatalf("JWKS fetched %d times after the interval elapsed, want 2", got)
	}
}

// flakyJWKS counts fetches and answers each with the given handler.
func flakyJWKS(t *testing.T, h http.HandlerFunc) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		h(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv, &n
}

func TestOIDCVerifierLimitsJWKSRefetchesWhenTheFetchFails(t *testing.T) {
	cases := map[string]http.HandlerFunc{
		"HTTP 500": func(w http.ResponseWriter, _ *http.Request) { http.Error(w, "boom", http.StatusInternalServerError) },
		"bad JSON": func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("{not json")) },
	}
	for name, h := range cases {
		t.Run(name, func(t *testing.T) {
			key := newKey(t)
			srv, fetches := flakyJWKS(t, h)
			now := time.Unix(1_800_000_000, 0)
			v := auth.NewOIDCVerifier(testIssuer, testClientID, srv.URL, auth.WithClock(func() time.Time { return now }))
			ctx := context.Background()
			token := signedBy(t, key, testKid, now)

			for i := 0; i < 5; i++ {
				if _, err := v.Verify(ctx, token); err == nil {
					t.Fatalf("Verify #%d succeeded although the JWKS fetch fails", i+1)
				}
				now = now.Add(time.Second)
			}
			if got := fetches.Load(); got != 1 {
				t.Fatalf("JWKS fetched %d times for 5 failing Verify calls inside the interval, want 1", got)
			}

			now = now.Add(10 * time.Second)
			if _, err := v.Verify(ctx, token); err == nil {
				t.Fatal("Verify succeeded although the JWKS fetch fails")
			}
			if got := fetches.Load(); got != 2 {
				t.Fatalf("JWKS fetched %d times after the interval elapsed, want 2", got)
			}
		})
	}
}

// slowJWKS serves key under kid after a short wait, so concurrent callers overlap.
func slowJWKS(t *testing.T, key *rsa.PrivateKey, kid string) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"keys": []map[string]string{{
		"kty": "RSA", "alg": "RS256", "use": "sig", "kid": kid,
		"n": b64(key.N.Bytes()), "e": b64(big.NewInt(int64(key.E)).Bytes()),
	}}})
	return flakyJWKS(t, func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	})
}

func TestOIDCVerifierFetchesJWKSOnceForConcurrentColdStartVerifies(t *testing.T) {
	const callers = 50
	key := newKey(t)
	srv, fetches := slowJWKS(t, key, testKid)
	now := time.Unix(1_800_000_000, 0)
	v := auth.NewOIDCVerifier(testIssuer, testClientID, srv.URL, auth.WithClock(func() time.Time { return now }))
	token := signedBy(t, key, testKid, now)

	var wg sync.WaitGroup
	errs := make(chan error, callers)
	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := v.Verify(context.Background(), token)
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent cold-start Verify failed: %v", err)
		}
	}
	if got := fetches.Load(); got != 1 {
		t.Fatalf("JWKS fetched %d times for %d concurrent cold-start Verify calls, want 1", got, callers)
	}
}

func TestOIDCVerifierFetchesJWKSAtMostOnceForConcurrentUnknownKids(t *testing.T) {
	const callers = 50
	key := newKey(t)
	srv, fetches := slowJWKS(t, key, testKid)
	now := time.Unix(1_800_000_000, 0)
	v := auth.NewOIDCVerifier(testIssuer, testClientID, srv.URL, auth.WithClock(func() time.Time { return now }))
	ctx := context.Background()

	if _, err := v.Verify(ctx, signedBy(t, key, testKid, now)); err != nil {
		t.Fatalf("warm-up Verify: %v", err)
	}
	now = now.Add(11 * time.Second)
	before := fetches.Load()

	stranger := newKey(t)
	tokens := make([]string, callers)
	for i := range tokens {
		tokens[i] = signedBy(t, stranger, "ghost-"+b64([]byte{byte(i)}), now)
	}

	var wg sync.WaitGroup
	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func(tok string) {
			defer wg.Done()
			if _, err := v.Verify(ctx, tok); err == nil {
				t.Error("Verify accepted an unknown kid")
			}
		}(tokens[i])
	}
	wg.Wait()
	if got := fetches.Load() - before; got > 1 {
		t.Fatalf("JWKS fetched %d times for %d concurrent unknown-kid Verify calls after the interval, want at most 1", got, callers)
	}
}

func TestOIDCVerifierRejectsATokenWithoutSubject(t *testing.T) {
	key := newKey(t)
	jwks := jwksServer(t, key, testKid)
	now := time.Unix(1_800_000_000, 0)
	v := auth.NewOIDCVerifier(testIssuer, testClientID, jwks.URL, auth.WithClock(func() time.Time { return now }))
	cases := map[string]func(map[string]any){
		"empty sub":   func(c map[string]any) { c["sub"] = "" },
		"missing sub": func(c map[string]any) { delete(c, "sub") },
	}
	for name, mod := range cases {
		t.Run(name, func(t *testing.T) {
			c := map[string]any{
				"iss": testIssuer, "aud": testClientID, "token_use": "id",
				"sub": "abc-123", "email": "asha@example.com", "email_verified": true,
				"iat": now.Unix(), "exp": now.Add(time.Hour).Unix(),
			}
			mod(c)
			got, err := v.Verify(context.Background(), signRS256(t, key, testKid, c))
			if err == nil {
				t.Fatalf("Verify accepted a token without a subject, got %+v", got)
			}
		})
	}
}

func TestOIDCVerifierReadsEmailVerifiedAsBooleanOrBooleanString(t *testing.T) {
	key := newKey(t)
	jwks := jwksServer(t, key, testKid)
	now := time.Unix(1_800_000_000, 0)
	v := auth.NewOIDCVerifier(testIssuer, testClientID, jwks.URL, auth.WithClock(func() time.Time { return now }))
	cases := []struct {
		name string
		val  any
		want bool
	}{
		{"string true", "true", true},
		{"string false", "false", false},
		{"string yes", "yes", false},
		{"number 1", 1, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tok := signRS256(t, key, testKid, map[string]any{
				"iss": testIssuer, "aud": testClientID, "token_use": "id",
				"sub": "abc-123", "email": "asha@example.com", "email_verified": tc.val,
				"iat": now.Unix(), "exp": now.Add(time.Hour).Unix(),
			})
			got, err := v.Verify(context.Background(), tok)
			if err != nil {
				t.Fatalf("Verify: %v", err)
			}
			if got.EmailVerified != tc.want {
				t.Fatalf("EmailVerified = %v for %v, want %v", got.EmailVerified, tc.val, tc.want)
			}
		})
	}
}
