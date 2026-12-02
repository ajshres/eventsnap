package auth

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	oidcClockSkew       = 60 * time.Second
	jwksRefetchInterval = 10 * time.Second
	jwksMaxBytes        = 1 << 20
)

// OIDCIdentity is the verified identity carried by an ID token.
type OIDCIdentity struct {
	Issuer        string
	Subject       string
	Provider      string
	Email         string
	EmailVerified bool
}

// Option configures an OIDCVerifier.
type Option func(*OIDCVerifier)

// WithHTTPClient sets the client used to fetch the JWKS.
func WithHTTPClient(c *http.Client) Option {
	return func(v *OIDCVerifier) { v.client = c }
}

// WithClock sets the time source used for exp/nbf checks.
func WithClock(now func() time.Time) Option {
	return func(v *OIDCVerifier) { v.now = now }
}

// OIDCVerifier verifies RS256 ID tokens against a JWKS.
type OIDCVerifier struct {
	issuer, clientID, jwksURL string
	client                    *http.Client
	now                       func() time.Time

	mu        sync.Mutex
	keys      map[string]*rsa.PublicKey
	fetchedAt time.Time // time of the last fetch attempt, failed or not
	flight    *jwksFlight
}

func NewOIDCVerifier(issuer, clientID, jwksURL string, opts ...Option) *OIDCVerifier {
	v := &OIDCVerifier{
		issuer: issuer, clientID: clientID, jwksURL: jwksURL,
		client: &http.Client{Timeout: 5 * time.Second},
		now:    time.Now,
	}
	for _, o := range opts {
		o(v)
	}
	return v
}

var errInvalidToken = errors.New("invalid id token")

func invalid(why string) error { return fmt.Errorf("%w: %s", errInvalidToken, why) }

type jwtHeader struct {
	Alg string `json:"alg"`
	Kid string `json:"kid"`
}

type audience []string

func (a *audience) UnmarshalJSON(b []byte) error {
	var one string
	if json.Unmarshal(b, &one) == nil {
		*a = audience{one}
		return nil
	}
	var many []string
	if err := json.Unmarshal(b, &many); err != nil {
		return err
	}
	*a = many
	return nil
}

// lenientBool is true only for JSON boolean true or the string "true".
// Any other value (including non-booleans) is false and never an error.
type lenientBool bool

func (l *lenientBool) UnmarshalJSON(b []byte) error {
	var v any
	if json.Unmarshal(b, &v) != nil {
		return nil
	}
	switch t := v.(type) {
	case bool:
		*l = lenientBool(t)
	case string:
		*l = t == "true"
	}
	return nil
}

type idClaims struct {
	Iss           string      `json:"iss"`
	Sub           string      `json:"sub"`
	Aud           audience    `json:"aud"`
	TokenUse      string      `json:"token_use"`
	Exp           *int64      `json:"exp"`
	Nbf           *int64      `json:"nbf"`
	Email         string      `json:"email"`
	EmailVerified lenientBool `json:"email_verified"`
	Identities    []struct {
		ProviderName string `json:"providerName"`
	} `json:"identities"`
}

// Verify checks the token's signature and claims and maps it to an identity.
func (v *OIDCVerifier) Verify(ctx context.Context, rawIDToken string) (OIDCIdentity, error) {
	parts := strings.Split(rawIDToken, ".")
	if len(parts) != 3 {
		return OIDCIdentity{}, invalid("malformed")
	}
	var hdr jwtHeader
	if err := decodeSegment(parts[0], &hdr); err != nil {
		return OIDCIdentity{}, invalid("header")
	}
	if hdr.Alg != "RS256" {
		return OIDCIdentity{}, invalid("alg")
	}
	key, err := v.key(ctx, hdr.Kid)
	if err != nil {
		return OIDCIdentity{}, err
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return OIDCIdentity{}, invalid("signature")
	}
	sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if err := rsa.VerifyPKCS1v15(key, crypto.SHA256, sum[:], sig); err != nil {
		return OIDCIdentity{}, invalid("signature")
	}

	var c idClaims
	if err := decodeSegment(parts[1], &c); err != nil {
		return OIDCIdentity{}, invalid("claims")
	}
	if c.Iss != v.issuer {
		return OIDCIdentity{}, invalid("iss")
	}
	if !contains(c.Aud, v.clientID) {
		return OIDCIdentity{}, invalid("aud")
	}
	if c.TokenUse != "id" {
		return OIDCIdentity{}, invalid("token_use")
	}
	if c.Sub == "" {
		return OIDCIdentity{}, invalid("sub")
	}
	now := v.now()
	if c.Exp == nil || !now.Before(time.Unix(*c.Exp, 0).Add(oidcClockSkew)) {
		return OIDCIdentity{}, invalid("expired")
	}
	if c.Nbf != nil && now.Add(oidcClockSkew).Before(time.Unix(*c.Nbf, 0)) {
		return OIDCIdentity{}, invalid("not yet valid")
	}

	id := OIDCIdentity{Issuer: c.Iss, Subject: c.Sub, Email: c.Email, EmailVerified: bool(c.EmailVerified)}
	if len(c.Identities) > 0 {
		id.Provider = c.Identities[0].ProviderName
	}
	return id, nil
}

func decodeSegment(seg string, out any) error {
	b, err := base64.RawURLEncoding.DecodeString(seg)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, out)
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

type jwk struct {
	Kty string `json:"kty"`
	Kid string `json:"kid"`
	N   string `json:"n"`
	E   string `json:"e"`
}

// jwksFlight is one in-flight JWKS fetch shared by every caller that needs it.
type jwksFlight struct {
	done chan struct{}
	err  error
}

// key returns the RSA key for kid from the cached JWKS. A fetch is attempted
// only when kid is not cached and the last attempt (successful or not) is at
// least jwksRefetchInterval old. At most one fetch is in flight; concurrent
// callers share its result. A failed fetch leaves the cached key set intact.
func (v *OIDCVerifier) key(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	v.mu.Lock()
	if k, ok := v.keys[kid]; ok {
		v.mu.Unlock()
		return k, nil
	}
	f := v.flight
	if f == nil {
		if !v.fetchedAt.IsZero() && v.now().Sub(v.fetchedAt) < jwksRefetchInterval {
			v.mu.Unlock()
			return nil, invalid("unknown kid")
		}
		f = &jwksFlight{done: make(chan struct{})}
		v.flight = f
		v.fetchedAt = v.now()
		fetchCtx := context.WithoutCancel(ctx)
		go func() {
			keys, err := v.fetchKeys(fetchCtx)
			v.mu.Lock()
			if err == nil {
				v.keys = keys
			}
			f.err = err
			v.flight = nil
			v.mu.Unlock()
			close(f.done)
		}()
	}
	v.mu.Unlock()

	select {
	case <-f.done:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if f.err != nil {
		return nil, f.err
	}
	v.mu.Lock()
	k, ok := v.keys[kid]
	v.mu.Unlock()
	if ok {
		return k, nil
	}
	return nil, invalid("unknown kid")
}

func (v *OIDCVerifier) fetchKeys(ctx context.Context) (map[string]*rsa.PublicKey, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, v.jwksURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := v.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch jwks: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch jwks: status %d", resp.StatusCode)
	}
	var set struct {
		Keys []jwk `json:"keys"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, jwksMaxBytes)).Decode(&set); err != nil {
		return nil, fmt.Errorf("decode jwks: %w", err)
	}
	keys := make(map[string]*rsa.PublicKey, len(set.Keys))
	for _, k := range set.Keys {
		if k.Kty != "RSA" {
			continue
		}
		n, err1 := base64.RawURLEncoding.DecodeString(k.N)
		e, err2 := base64.RawURLEncoding.DecodeString(k.E)
		if err1 != nil || err2 != nil {
			continue
		}
		keys[k.Kid] = &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: int(new(big.Int).SetBytes(e).Int64())}
	}
	return keys, nil
}
