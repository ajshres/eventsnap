package zips_test

import (
	"testing"

	"eventsnap/api/internal/zips"
	"eventsnap/api/internal/zips/zipstest"
)

func TestMemoryRepoContract(t *testing.T) {
	zipstest.RunRepoContract(t, func(*testing.T) zips.Repo { return zips.NewMemoryRepo() })
}
