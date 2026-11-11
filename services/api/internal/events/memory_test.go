package events_test

import (
	"testing"

	"eventsnap/api/internal/events"
	"eventsnap/api/internal/events/eventstest"
)

func TestMemoryRepoContract(t *testing.T) {
	eventstest.RunRepoContract(t, func(*testing.T) events.Repo { return events.NewMemoryRepo() })
}
