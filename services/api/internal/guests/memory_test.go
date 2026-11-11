package guests_test

import (
	"testing"

	"eventsnap/api/internal/guests"
	"eventsnap/api/internal/guests/gueststest"
)

func TestMemoryRepoContract(t *testing.T) {
	gueststest.RunRepoContract(t, func(*testing.T) guests.Repo { return guests.NewMemoryRepo() })
}
