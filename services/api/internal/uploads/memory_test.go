package uploads_test

import (
	"testing"

	"eventsnap/api/internal/uploads"
	"eventsnap/api/internal/uploads/uploadstest"
)

func TestMemoryRepoContract(t *testing.T) {
	uploadstest.RunRepoContract(t, func(*testing.T) uploads.Repo { return uploads.NewMemoryRepo() })
}
