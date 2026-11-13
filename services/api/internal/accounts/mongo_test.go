package accounts_test

import (
	"testing"

	"eventsnap/api/internal/accounts"
	"eventsnap/api/internal/accounts/accountstest"
	"eventsnap/api/internal/mongostore/mongostoretest"
)

func TestMongoRepoContract(t *testing.T) {
	accountstest.RunRepoContract(t, func(t *testing.T) accounts.Repo {
		return accounts.NewMongoRepo(mongostoretest.DB(t))
	})
}
