package httpapi_test

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"eventsnap/api/internal/config"
	"eventsnap/api/internal/httpapi"
	"eventsnap/api/internal/uploads"
)

// healthz calls GET /api/healthz on a handler whose smtp and s3 checks pass.
// mongoURI points at a closed port, so only a client ping can make mongo ok.
func healthz(t *testing.T, mongoURI string, ping func(context.Context) error) (int, map[string]string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })

	upl := uploads.New(uploads.NewFakeStorage(), nil, nil, nil, nil, nil, nil, nil, nil)
	h := httpapi.New(httpapi.Deps{
		Config:    config.Config{AppEnv: "local", MongoURI: mongoURI, SMTPHost: "127.0.0.1", SMTPPort: ln.Addr().(*net.TCPAddr).Port},
		Uploads:   upl,
		MongoPing: ping,
	})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/healthz", nil))

	var body struct {
		Checks map[string]string `json:"checks"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not JSON: %v\n%s", err, rec.Body)
	}
	return rec.Code, body.Checks
}

func TestHealthz_NoDatabaseConfiguredReportsMemory(t *testing.T) {
	status, checks := healthz(t, "", nil)
	if checks["mongo"] != "memory" {
		t.Fatalf("mongo = %q, want memory", checks["mongo"])
	}
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200", status)
	}
}

func TestHealthz_ConfiguredDatabasePingsThroughClient(t *testing.T) {
	const uri = "mongodb://127.0.0.1:1/eventsnap" // nothing listens: a TCP dial would fail
	t.Run("ping succeeds", func(t *testing.T) {
		status, checks := healthz(t, uri, func(context.Context) error { return nil })
		if checks["mongo"] != "ok" {
			t.Fatalf("mongo = %q, want ok", checks["mongo"])
		}
		if status != http.StatusOK {
			t.Fatalf("status = %d, want 200", status)
		}
	})
	t.Run("ping fails", func(t *testing.T) {
		status, checks := healthz(t, uri, func(context.Context) error { return errors.New("boom") })
		if !strings.HasPrefix(checks["mongo"], "down: ") || !strings.Contains(checks["mongo"], "boom") {
			t.Fatalf("mongo = %q, want down: boom", checks["mongo"])
		}
		if status != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, want 503", status)
		}
	})
}
