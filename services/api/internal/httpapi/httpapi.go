// Package httpapi is the HTTP adapter: routing, request decoding, and mapping module errors to status codes.
// It holds no business rules. The same handler runs as a plain server locally and behind a Lambda Function URL in AWS.
package httpapi

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/url"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"eventsnap/api/internal/config"
	"eventsnap/api/internal/uploads"
)

type server struct {
	cfg     config.Config
	storage uploads.Storage
}

// New returns the router.
func New(cfg config.Config, storage uploads.Storage) http.Handler {
	s := &server{cfg: cfg, storage: storage}

	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.Recoverer)
	r.Get("/api/healthz", s.healthz)

	return r
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func tcpCheck(addr string) string {
	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		return "down: " + err.Error()
	}
	_ = conn.Close()
	return "ok"
}

func (s *server) healthz(w http.ResponseWriter, r *http.Request) {
	checks := map[string]string{}

	if u, err := url.Parse(s.cfg.MongoURI); err == nil && u.Host != "" {
		checks["mongo"] = tcpCheck(u.Host)
	} else {
		checks["mongo"] = "down: bad MONGO_URI"
	}
	checks["smtp"] = tcpCheck(s.cfg.SMTPAddr)

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	if err := s.storage.Ping(ctx); err != nil {
		checks["s3"] = "down: " + err.Error()
	} else {
		checks["s3"] = "ok"
	}

	status := http.StatusOK
	for _, v := range checks {
		if v != "ok" {
			status = http.StatusServiceUnavailable
		}
	}
	writeJSON(w, status, map[string]any{"env": s.cfg.AppEnv, "checks": checks})
}
