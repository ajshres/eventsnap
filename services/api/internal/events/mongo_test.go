package events_test

import (
	"testing"

	"eventsnap/api/internal/events"
	"eventsnap/api/internal/events/eventstest"
	"eventsnap/api/internal/mongostore/mongostoretest"
)

func TestMongoRepoContract(t *testing.T) {
	eventstest.RunRepoContract(t, func(t *testing.T) events.Repo {
		return events.NewMongoRepo(mongostoretest.DB(t))
	})
}
