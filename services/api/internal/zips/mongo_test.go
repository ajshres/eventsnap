package zips_test

import (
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
