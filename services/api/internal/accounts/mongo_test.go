package accounts_test

import (
	"testing"

	"eventsnap/api/internal/accounts"
	"eventsnap/api/internal/accounts/accountstest"
	"eventsnap/api/internal/mongostore/mongostoretest"
)

func TestMongoRepoContract(t *testing.T) {
	accountstest.RunRepoContract(t, func(t *testing.T) accounts.Repo {
		repo, err := accounts.NewMongoRepo(mongostoretest.DB(t))
		if err != nil {
			t.Fatalf("NewMongoRepo: %v", err)
		}
		return repo
	})
}
