package guests_test

import (
	"testing"

	"eventsnap/api/internal/guests"
	"eventsnap/api/internal/guests/gueststest"
	"eventsnap/api/internal/mongostore/mongostoretest"
)

func TestMongoRepoContract(t *testing.T) {
	gueststest.RunRepoContract(t, func(t *testing.T) guests.Repo {
		repo, err := guests.NewMongoRepo(mongostoretest.DB(t))
		if err != nil {
			t.Fatalf("NewMongoRepo: %v", err)
		}
		return repo
	})
}
