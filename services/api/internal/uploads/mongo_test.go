package uploads_test

import (
	"testing"

	"eventsnap/api/internal/mongostore/mongostoretest"
	"eventsnap/api/internal/uploads"
	"eventsnap/api/internal/uploads/uploadstest"
)

func TestMongoRepoContract(t *testing.T) {
	uploadstest.RunRepoContract(t, func(t *testing.T) uploads.Repo {
		repo, err := uploads.NewMongoRepo(mongostoretest.DB(t))
		if err != nil {
			t.Fatalf("NewMongoRepo: %v", err)
		}
		return repo
	})
}
