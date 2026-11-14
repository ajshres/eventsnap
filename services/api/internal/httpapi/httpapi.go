// Package httpapi is the HTTP adapter: routing, request decoding, and mapping module errors to status codes.
// It holds no business rules. The same handler runs as a plain server locally and behind a Lambda Function URL in AWS.
package httpapi

import (
	"context"
	"encoding/json"
	"log"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"eventsnap/api/internal/accounts"
	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/auth"
	"eventsnap/api/internal/config"
	"eventsnap/api/internal/events"
	"eventsnap/api/internal/guests"
	"eventsnap/api/internal/uploads"
	"eventsnap/api/internal/zips"
)

// Deps are the services the adapter routes to.
type Deps struct {
	Config    config.Config
	Auth      auth.Authenticator
	Accounts  *accounts.Service
	Events    *events.Service
	Guests    *guests.Service
	Uploads   *uploads.Service
	Zips      *zips.Service
	MongoPing func(context.Context) error // pings the MongoDB client; used by /api/healthz when MongoURI is set
}

type server struct {
	cfg       config.Config
	auth      auth.Authenticator
	accounts  *accounts.Service
	events    *events.Service
	guests    *guests.Service
	uploads   *uploads.Service
	zips      *zips.Service
	mongoPing func(context.Context) error
}

// New returns the router.
func New(d Deps) http.Handler {
	s := &server{cfg: d.Config, auth: d.Auth, accounts: d.Accounts, events: d.Events, guests: d.Guests, uploads: d.Uploads, zips: d.Zips, mongoPing: d.MongoPing}

	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.Recoverer, requestLog)
	r.Get("/api/healthz", s.healthz)
	r.Group(s.clientRoutes)
	r.Group(s.adminRoutes)
	r.Group(s.guestRoutes)
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		writeError(w, apperr.New(apperr.NotFound, "route not found"))
	})

	return r
}

// lifecycle runs a close/reopen/regenerate-link style operation on {eventId}.
func (s *server) lifecycle(w http.ResponseWriter, r *http.Request, op func(context.Context, auth.Principal, string) (events.Event, error)) {
	ev, err := op(r.Context(), principal(r), chi.URLParam(r, "eventId"))
	if err != nil {
		writeError(w, err)
		return
	}
	dto, err := s.eventDTO(r.Context(), ev)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto)
}

// requestLog records method, route pattern, status and duration only. It never
// sees headers or bodies, so credentials and PINs cannot leak (SEC-5).
func requestLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		status := ww.Status()
		if status == 0 {
			status = http.StatusOK
		}
		route := chi.RouteContext(r.Context()).RoutePattern()
		log.Printf("%s %s %d %s", r.Method, route, status, time.Since(start))
	})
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

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	switch {
	case s.cfg.MongoURI == "":
		checks["mongo"] = "memory" // memory repos: nothing to reach
	case s.mongoPing == nil:
		checks["mongo"] = "down: no MongoDB client"
	default:
		if err := s.mongoPing(ctx); err != nil {
			checks["mongo"] = "down: " + err.Error()
		} else {
			checks["mongo"] = "ok"
		}
	}
	checks["smtp"] = tcpCheck(net.JoinHostPort(s.cfg.SMTPHost, strconv.Itoa(s.cfg.SMTPPort)))

	if err := s.uploads.Ping(ctx); err != nil {
		checks["s3"] = "down: " + err.Error()
	} else {
		checks["s3"] = "ok"
	}

	status := http.StatusOK
	for _, v := range checks {
		if v != "ok" && v != "memory" {
			status = http.StatusServiceUnavailable
		}
	}
	writeJSON(w, status, map[string]any{"env": s.cfg.AppEnv, "checks": checks})
}
