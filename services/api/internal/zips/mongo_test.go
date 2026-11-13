package zips_test

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"testing"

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
