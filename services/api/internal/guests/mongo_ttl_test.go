package guests_test

import (
	"context"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"eventsnap/api/internal/guests"
	"eventsnap/api/internal/mongostore/mongostoretest"
)

const (
	ttlWindow  = 15 * time.Minute
	ttlLockFor = 20 * time.Minute
)

func TestPinAttemptsHaveTTLIndexOnExpiresAt(t *testing.T) {
	db := mongostoretest.DB(t)
	if _, err := guests.NewMongoRepo(db); err != nil {
		t.Fatalf("NewMongoRepo: %v", err)
	}
	ctx := context.Background()
	cur, err := db.Collection("pin_attempts").Indexes().List(ctx)
	if err != nil {
		t.Fatalf("list indexes: %v", err)
	}
	var idx []struct {
		Key                bson.D `bson:"key"`
		ExpireAfterSeconds *int64 `bson:"expireAfterSeconds"`
	}
	if err := cur.All(ctx, &idx); err != nil {
		t.Fatalf("decode indexes: %v", err)
	}
	for _, i := range idx {
		if len(i.Key) == 1 && i.Key[0].Key == "expiresAt" {
			if i.ExpireAfterSeconds == nil || *i.ExpireAfterSeconds != 0 {
				t.Fatalf("expiresAt index expireAfterSeconds = %v, want 0", i.ExpireAfterSeconds)
			}
			return
		}
	}
	t.Fatalf("no TTL index on expiresAt; indexes: %+v", idx)
}

func TestPinAttemptExpiresAfterLastTryPlusWindow(t *testing.T) {
	db := mongostoretest.DB(t)
	repo, err := guests.NewMongoRepo(db)
	if err != nil {
		t.Fatalf("NewMongoRepo: %v", err)
	}
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Millisecond)
	if _, err := repo.RecordFailure(ctx, "dev:ttl1", now, ttlWindow); err != nil {
		t.Fatalf("RecordFailure: %v", err)
	}
	var d struct {
		ExpiresAt time.Time `bson:"expiresAt"`
	}
	if err := db.Collection("pin_attempts").FindOne(ctx, bson.M{"_id": "dev:ttl1"}).Decode(&d); err != nil {
		t.Fatalf("read raw document: %v", err)
	}
	if want := now.Add(ttlWindow); d.ExpiresAt.Before(want) {
		t.Fatalf("expiresAt = %v, want >= %v (try + window)", d.ExpiresAt, want)
	}
}

func TestPinAttemptExpiresAfterLockout(t *testing.T) {
	db := mongostoretest.DB(t)
	repo, err := guests.NewMongoRepo(db)
	if err != nil {
		t.Fatalf("NewMongoRepo: %v", err)
	}
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Millisecond)
	if _, err := repo.RecordFailure(ctx, "dev:ttl2", now, ttlWindow); err != nil {
		t.Fatalf("RecordFailure: %v", err)
	}
	until := now.Add(ttlLockFor)
	if err := repo.LockUntil(ctx, "dev:ttl2", until); err != nil {
		t.Fatalf("LockUntil: %v", err)
	}
	var d struct {
		ExpiresAt time.Time `bson:"expiresAt"`
	}
	if err := db.Collection("pin_attempts").FindOne(ctx, bson.M{"_id": "dev:ttl2"}).Decode(&d); err != nil {
		t.Fatalf("read raw document: %v", err)
	}
	if d.ExpiresAt.Before(until) {
		t.Fatalf("expiresAt = %v, want >= lockedUntil %v", d.ExpiresAt, until)
	}
}

func TestReservedPinAttemptExpiresAfterWindowEvenWhenRefunded(t *testing.T) {
	db := mongostoretest.DB(t)
	repo, err := guests.NewMongoRepo(db)
	if err != nil {
		t.Fatalf("NewMongoRepo: %v", err)
	}
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Millisecond)
	want := now.Add(ttlWindow)
	read := func(step string) {
		t.Helper()
		var d struct {
			ExpiresAt time.Time `bson:"expiresAt"`
		}
		if err := db.Collection("pin_attempts").FindOne(ctx, bson.M{"_id": "dev:ttl3"}).Decode(&d); err != nil {
			t.Fatalf("%s: read raw document: %v", step, err)
		}
		if d.ExpiresAt.Before(want) {
			t.Fatalf("%s: expiresAt = %v, want >= %v (now + window)", step, d.ExpiresAt, want)
		}
	}
	if _, err := repo.ReserveAttempt(ctx, "dev:ttl3", now, ttlWindow, 5); err != nil {
		t.Fatalf("ReserveAttempt: %v", err)
	}
	read("after reserve")
	if err := repo.RefundAttempt(ctx, "dev:ttl3"); err != nil {
		t.Fatalf("RefundAttempt: %v", err)
	}
	read("after refund")
}
