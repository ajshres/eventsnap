package guests_test

import (
	"testing"

	"eventsnap/api/internal/guests"
	"eventsnap/api/internal/guests/gueststest"
	"eventsnap/api/internal/mongostore/mongostoretest"
)

func TestMongoRepoContract(t *testing.T) {
	gueststest.RunRepoContract(t, func(t *testing.T) guests.Repo {
		return guests.NewMongoRepo(mongostoretest.DB(t))
	})
}
