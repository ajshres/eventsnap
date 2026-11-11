// Package httpapi is the HTTP adapter: routing, request decoding, and mapping module errors to status codes.
// It holds no business rules. The same handler runs as a plain server locally and behind a Lambda Function URL in AWS.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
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
	uploads *uploads.Service
}

// New returns the router.
func New(cfg config.Config, up *uploads.Service) http.Handler {
	s := &server{cfg: cfg, uploads: up}

	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.Recoverer)
	r.Get("/api/healthz", s.healthz)

	if cfg.AppEnv == "local" {
		// Local-only helpers to prove the upload path works end to end. They are not part of the product API.
		r.Post("/api/dev/presign", s.devPresign)
		r.Get("/api/dev/confirm", s.devConfirm)
	}
	return r
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, uploads.ErrInvalidTarget):
		status = http.StatusBadRequest
	case errors.Is(err, uploads.ErrNotUploaded):
		status = http.StatusNotFound
	case errors.Is(err, uploads.ErrTooLarge):
		status = http.StatusUnprocessableEntity
	}
	writeJSON(w, status, map[string]string{"error": err.Error()})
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
	if err := s.uploads.Ping(ctx); err != nil {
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

// devTarget is the fixed tenant and event the dev helpers upload into.
var devTarget = uploads.Target{TenantID: "dev", EventID: "dev"}

func (s *server) devPresign(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ContentType string `json:"contentType"`
	}
	_ = json.NewDecoder(r.Body).Decode(&in)

	tk, err := s.uploads.Begin(r.Context(), devTarget, in.ContentType)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"uploadId":  tk.UploadID,
		"url":       tk.URL,
		"fields":    tk.Fields,
		"maxBytes":  tk.MaxBytes,
		"expiresAt": tk.ExpiresAt.UTC().Format(time.RFC3339),
	})
}

func (s *server) devConfirm(w http.ResponseWriter, r *http.Request) {
	up, err := s.uploads.Confirm(r.Context(), devTarget, r.URL.Query().Get("uploadId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"uploadId": up.UploadID, "size": up.Size, "contentType": up.ContentType})
}
