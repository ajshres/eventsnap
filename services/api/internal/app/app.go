// Package app is the composition root: it builds every module and hands them to httpapi.
package app

import (
	"go.mongodb.org/mongo-driver/v2/x/mongo/driver/connstring"

	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"time"

	"eventsnap/api/internal/accounts"
	"eventsnap/api/internal/auth"
	"eventsnap/api/internal/config"
	"eventsnap/api/internal/events"
	"eventsnap/api/internal/guests"
	"eventsnap/api/internal/httpapi"
	"eventsnap/api/internal/mongostore"
	"eventsnap/api/internal/notify"
	"eventsnap/api/internal/uploads"
	"eventsnap/api/internal/zips"
)

type lateCounter struct{ ev **events.Service }

func (l lateCounter) CountActive(ctx context.Context, tenantID string) (int, error) {
	return (*l.ev).CountActive(ctx, tenantID)
}

type repos struct {
	accounts accounts.Repo
	events   events.Repo
	guests   guests.Repo
	uploads  uploads.Repo
	zips     zips.Repo
}

func memoryRepos() repos {
	return repos{accounts.NewMemoryRepo(), events.NewMemoryRepo(), guests.NewMemoryRepo(),
		uploads.NewMemoryRepo(), zips.NewMemoryRepo()}
}

// mongoRepos connects to uri and builds every Mongo repo. The database is the
// one named in the URI, or eventsnap when it names none. It also returns a
// ping of the client for /api/healthz.
func mongoRepos(uri string) (repos, func(context.Context) error, error) {
	cs, err := connstring.ParseAndValidate(uri)
	if err != nil {
		return repos{}, nil, err
	}
	name := cs.Database
	if name == "" {
		name = "eventsnap"
	}
	client, err := mongostore.Connect(context.Background(), uri)
	if err != nil {
		return repos{}, nil, err
	}
	ping := func(ctx context.Context) error { return client.Ping(ctx, nil) }
	db := client.Database(name)
	var r repos
	if r.accounts, err = accounts.NewMongoRepo(db); err != nil {
		return repos{}, nil, err
	}
	if r.events, err = events.NewMongoRepo(db); err != nil {
		return repos{}, nil, err
	}
	if r.guests, err = guests.NewMongoRepo(db); err != nil {
		return repos{}, nil, err
	}
	if r.uploads, err = uploads.NewMongoRepo(db); err != nil {
		return repos{}, nil, err
	}
	if r.zips, err = zips.NewMongoRepo(db); err != nil {
		return repos{}, nil, err
	}
	return r, ping, nil
}

// Build builds every service on the MongoDB repositories when cfg.MongoURI is
// set (memory repositories otherwise) and the S3 storage, and returns the
// handler. Shared by cmd/server and cmd/lambda.
func Build(cfg config.Config) (http.Handler, error) {
	now := func() time.Time { return time.Now().UTC() }
	r := memoryRepos()
	var mongoPing func(context.Context) error
	if cfg.MongoURI != "" {
		var err error
		if r, mongoPing, err = mongoRepos(cfg.MongoURI); err != nil {
			return nil, err
		}
	}
	mailer := notify.NewSMTP(notify.SMTPConfig{Host: cfg.SMTPHost, Port: cfg.SMTPPort, From: cfg.SMTPFrom, User: cfg.SMTPUser, Password: cfg.SMTPPassword})
	var evs *events.Service
	acc := accounts.New(r.accounts, lateCounter{&evs}, now)
	evs = events.New(r.events, acc, now, nil)
	gst := guests.New(r.guests, evs, acc, now)
	store := uploads.NewS3Storage(cfg.Uploads)
	upl := uploads.New(store, r.uploads, evs, gst, acc,
		uploads.GuestCounter{Guests: gst}, evs, now, randomID)
	var zp *zips.Service
	zp = zips.New(store, r.zips, evs, upl,
		zips.NewInProcessRunner(func(ctx context.Context, id string) error { return zp.Build(ctx, id) }),
		now, randomID,
		zips.WithNotifier(mailer, hostEmail(r.accounts), cfg.ClientURL))
	return httpapi.New(httpapi.Deps{
		Config:   cfg,
		Auth:     auth.New(cfg.AppEnv, cfg.AdminEmails),
		Accounts: acc, Events: evs, Guests: gst, Uploads: upl, Zips: zp,
		MongoPing: mongoPing,
	}), nil
}

// hostEmail finds the email of the tenant's owner.
func hostEmail(repo accounts.Repo) func(ctx context.Context, tenantID string) (string, error) {
	return func(ctx context.Context, tenantID string) (string, error) {
		t, err := repo.GetTenant(ctx, tenantID)
		if err != nil {
			return "", err
		}
		u, err := repo.GetUser(ctx, t.OwnerUserID)
		if err != nil {
			return "", err
		}
		if u.Email == "" {
			return "", errors.New("host has no email")
		}
		return u.Email, nil
	}
}

func randomID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
