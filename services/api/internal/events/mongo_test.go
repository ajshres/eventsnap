package events_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"eventsnap/api/internal/events"
	"eventsnap/api/internal/events/eventstest"
	"eventsnap/api/internal/mongostore/mongostoretest"
)

func TestMongoRepoContract(t *testing.T) {
	eventstest.RunRepoContract(t, func(t *testing.T) events.Repo {
		repo, err := events.NewMongoRepo(mongostoretest.DB(t))
		if err != nil {
			t.Fatalf("NewMongoRepo: %v", err)
		}
		return repo
	})
}

// A document written before versions existed has no version field.
func TestMongoLegacyDocumentWithoutVersionRejectsAStaleUpdate(t *testing.T) {
	ctx := context.Background()
	db := mongostoretest.DB(t)
	repo, err := events.NewMongoRepo(db)
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	_, err = db.Collection("events").InsertOne(ctx, bson.M{
		"_id": "e1", "tenantId": "t1", "slug": "a", "previousSlugs": []string{}, "slugs": []string{"a"},
		"name": "legacy", "type": "other", "eventDate": at, "welcomeMessage": "", "accentColor": "",
		"pinHash": "", "windowStart": at, "windowEnd": at, "expiresAt": at, "status": string(events.StatusOpen),
		"guestGalleryVisible": false, "storageBytes": int64(0), "uploadCount": 0, "createdAt": at,
		"manuallyClosed": false, "disabled": false,
	})
	if err != nil {
		t.Fatal(err)
	}
	a, err := repo.Get(ctx, "t1", "e1")
	if err != nil {
		t.Fatal(err)
	}
	b, err := repo.Get(ctx, "t1", "e1")
	if err != nil {
		t.Fatal(err)
	}
	a.Name = "from A"
	if err := repo.Update(ctx, a); err != nil {
		t.Fatalf("Update(A) err = %v, want nil", err)
	}
	got, _ := repo.Get(ctx, "t1", "e1")
	if got.Version != 1 {
		t.Errorf("version after A = %d, want 1", got.Version)
	}
	b.WelcomeMessage = "from B"
	if err := repo.Update(ctx, b); !errors.Is(err, events.ErrConflict) {
		t.Errorf("Update(B) err = %v, want ErrConflict", err)
	}
	got, _ = repo.Get(ctx, "t1", "e1")
	if got.Name != "from A" || got.WelcomeMessage != "" {
		t.Errorf("stored = %q / %q, want A's change only", got.Name, got.WelcomeMessage)
	}
}
