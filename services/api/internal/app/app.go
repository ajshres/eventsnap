// Package app is the composition root: it builds every module and hands them to httpapi.
package app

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
	"eventsnap/api/internal/httpapi"
	"eventsnap/api/internal/uploads"
	"eventsnap/api/internal/zips"
)

type lateCounter struct{ ev **events.Service }

func (l lateCounter) CountActive(ctx context.Context, tenantID string) (int, error) {
	return (*l.ev).CountActive(ctx, tenantID)
}

// Build builds every service on in-memory repositories and the S3
// storage, and returns the handler. Shared by cmd/server and cmd/lambda
// until the Mongo repositories arrive (T-047).
func Build(cfg config.Config) (http.Handler, error) {
	now := func() time.Time { return time.Now().UTC() }
	var evs *events.Service
	acc := accounts.New(accounts.NewMemoryRepo(), lateCounter{&evs}, now)
	evs = events.New(events.NewMemoryRepo(), acc, now, nil)
	gst := guests.New(guests.NewMemoryRepo(), evs, acc, now)
	store := uploads.NewS3Storage(cfg.Uploads)
	upl := uploads.New(store, uploads.NewMemoryRepo(), evs, gst, acc,
		uploads.GuestCounter{Guests: gst}, evs, now, randomID)
	var zp *zips.Service
	zp = zips.New(store, zips.NewMemoryRepo(), evs, upl,
		zips.NewInProcessRunner(func(ctx context.Context, id string) error { return zp.Build(ctx, id) }),
		now, randomID)
	return httpapi.New(httpapi.Deps{
		Config:   cfg,
		Auth:     auth.New(cfg.AppEnv, cfg.AdminEmails),
		Accounts: acc, Events: evs, Guests: gst, Uploads: upl, Zips: zp,
	}), nil
}

func randomID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
