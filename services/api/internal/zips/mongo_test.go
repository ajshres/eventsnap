package zips_test

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"testing"
	"time"

	"eventsnap/api/internal/mongostore/mongostoretest"
	"eventsnap/api/internal/zips"
	"eventsnap/api/internal/zips/zipstest"
)

func TestMongoRepoContract(t *testing.T) {
	zipstest.RunRepoContract(t, func(t *testing.T) zips.Repo {
		repo, err := zips.NewMongoRepo(mongostoretest.DB(t))
		if err != nil {
			t.Fatalf("NewMongoRepo: %v", err)
		}
		return repo
	})
}

func TestMongoRepoHasTTLIndexOnExpireAt(t *testing.T) {
	db := mongostoretest.DB(t)
	if _, err := zips.NewMongoRepo(db); err != nil {
		t.Fatalf("NewMongoRepo: %v", err)
	}
	cur, err := db.Collection("zip_jobs").Indexes().List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var idx []bson.M
	if err := cur.All(context.Background(), &idx); err != nil {
		t.Fatal(err)
	}
	for _, i := range idx {
		key, _ := i["key"].(bson.D)
		hasExpireAt := false
		for _, e := range key {
			hasExpireAt = hasExpireAt || e.Key == "expireAt"
		}
		if !hasExpireAt {
			continue
		}
		secs, ok := i["expireAfterSeconds"]
		if !ok {
			t.Fatalf("index on expireAt has no expireAfterSeconds: %v", i)
		}
		if fmt.Sprint(secs) != "0" {
			t.Fatalf("expireAfterSeconds = %v, want 0", secs)
		}
		return
	}
	t.Fatalf("no TTL index on expireAt in zip_jobs; indexes: %v", idx)
}

func TestNewMongoRepoDropsTheLegacyOneActiveJobPerEventIndex(t *testing.T) {
	db := mongostoretest.DB(t)
	ctx := context.Background()
	_, err := db.Collection("zip_jobs").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "eventId", Value: 1}},
		Options: options.Index().SetUnique(true).SetPartialFilterExpression(
			bson.D{{Key: "status", Value: bson.D{{Key: "$in", Value: bson.A{"pending", "running"}}}}}),
	})
	if err != nil {
		t.Fatalf("create legacy index: %v", err)
	}
	repo, err := zips.NewMongoRepo(db)
	if err != nil {
		t.Fatalf("NewMongoRepo: %v", err)
	}
	at := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	for _, j := range []zips.Job{
		{ID: "j1", TenantID: "t1", EventID: "e1", Status: zips.StatusPending, CreatedAt: at, SelectionKey: "k1", UploadIDs: []string{"u1"}},
		{ID: "j2", TenantID: "t1", EventID: "e1", Status: zips.StatusPending, CreatedAt: at, SelectionKey: "k2", UploadIDs: []string{"u2"}},
	} {
		if got, created, err := repo.Insert(ctx, j); err != nil || !created || got.ID != j.ID {
			t.Fatalf("Insert %s = %+v, %v, %v; want created", j.ID, got, created, err)
		}
	}
}
