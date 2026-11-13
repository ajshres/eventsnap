package uploads_test

import (
	"testing"

	"eventsnap/api/internal/mongostore/mongostoretest"
	"eventsnap/api/internal/uploads"
	"eventsnap/api/internal/uploads/uploadstest"
)

func TestMongoRepoContract(t *testing.T) {
	uploadstest.RunRepoContract(t, func(t *testing.T) uploads.Repo {
		return uploads.NewMongoRepo(mongostoretest.DB(t))
	})
}
