package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"

	"eventsnap/api/internal/accounts"
	"eventsnap/api/internal/auth"
	"eventsnap/api/internal/config"
	"eventsnap/api/internal/events"
	"eventsnap/api/internal/guests"
	"eventsnap/api/internal/uploads"
)

type lateCounter struct{ ev **events.Service }

func (l lateCounter) CountActive(ctx context.Context, tenantID string) (int, error) {
	return (*l.ev).CountActive(ctx, tenantID)
}

// NewFromConfig builds every service on in-memory repositories and the S3
// storage, and returns the handler. Shared by cmd/server and cmd/lambda
// until the Mongo repositories arrive (T-047).
func NewFromConfig(cfg config.Config) http.Handler {
	now := func() time.Time { return time.Now().UTC() }
	var evs *events.Service
	acc := accounts.New(accounts.NewMemoryRepo(), lateCounter{&evs}, now)
	evs = events.New(events.NewMemoryRepo(), acc, now, nil)
	gst := guests.New(guests.NewMemoryRepo(), evs, acc, now)
	upl := uploads.New(uploads.NewS3Storage(cfg.Uploads), uploads.NewMemoryRepo(), evs, gst, acc,
		uploads.GuestCounter{Guests: gst}, evs, now, randomID)
	return New(Deps{
		Config:   cfg,
		Auth:     auth.New(cfg.AppEnv, cfg.AdminEmails),
		Accounts: acc, Events: evs, Guests: gst, Uploads: upl,
	})
}

func randomID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
