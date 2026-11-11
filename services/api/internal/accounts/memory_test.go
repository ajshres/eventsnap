package accounts_test

import (
	"testing"

	"eventsnap/api/internal/accounts"
	"eventsnap/api/internal/accounts/accountstest"
)

func TestMemoryRepoContract(t *testing.T) {
	accountstest.RunRepoContract(t, func(*testing.T) accounts.Repo { return accounts.NewMemoryRepo() })
}
