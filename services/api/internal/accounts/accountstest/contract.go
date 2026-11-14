// Package accountstest holds the shared contract suite for accounts.Repo.
package accountstest

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"

	"eventsnap/api/internal/accounts"
	"eventsnap/api/internal/apperr"
)

// Insert-if-absent methods the port must offer (ADR 0013, T-044):
//
//	EnsureTenant(ctx, t Tenant) (Tenant, error)
//	EnsureUser(ctx, u User) (User, error)
//
// Each stores the record only when its ID is absent and returns the stored record.
type ensurer interface {
	EnsureTenant(ctx context.Context, t accounts.Tenant) (accounts.Tenant, error)
	EnsureUser(ctx context.Context, u accounts.User) (accounts.User, error)
}

// RunRepoContract runs the contract against a fresh repo per subtest.
func RunRepoContract(t *testing.T, newRepo func(t *testing.T) accounts.Repo) {
	ctx := context.Background()
	fresh := func(t *testing.T) (accounts.Repo, ensurer) {
		r := newRepo(t)
		e, ok := r.(ensurer)
		if !ok {
			t.Fatalf("accounts.Repo %T lacks EnsureTenant/EnsureUser", r)
		}
		return r, e
	}

	t.Run("unknown tenant and user are NotFound", func(t *testing.T) {
		r, _ := fresh(t)
		if _, err := r.GetTenant(ctx, "nope"); apperr.CodeOf(err) != apperr.NotFound {
			t.Errorf("GetTenant err = %v, want NotFound", err)
		}
		if _, err := r.GetUser(ctx, "nope"); apperr.CodeOf(err) != apperr.NotFound {
			t.Errorf("GetUser err = %v, want NotFound", err)
		}
	})

	t.Run("EnsureTenant stores, then a second call with different data does not overwrite", func(t *testing.T) {
		r, e := fresh(t)
		first := accounts.Tenant{ID: "t1", Plan: "free", Entitlements: accounts.Entitlements{MaxEvents: 2}}
		if _, err := e.EnsureTenant(ctx, first); err != nil {
			t.Fatal(err)
		}
		got, err := e.EnsureTenant(ctx, accounts.Tenant{ID: "t1", Plan: "premium", Entitlements: accounts.Entitlements{MaxEvents: 99}})
		if err != nil {
			t.Fatal(err)
		}
		if got.Plan != "free" || got.MaxEvents != 2 {
			t.Errorf("returned %+v, want the first record", got)
		}
		stored, _ := r.GetTenant(ctx, "t1")
		if stored.Plan != "free" || stored.MaxEvents != 2 {
			t.Errorf("stored %+v, want the first record", stored)
		}
	})

	t.Run("EnsureUser stores, then a second call with different data does not overwrite", func(t *testing.T) {
		r, e := fresh(t)
		if _, err := e.EnsureUser(ctx, accounts.User{ID: "u1", TenantID: "t1", Email: "a@x.test"}); err != nil {
			t.Fatal(err)
		}
		got, err := e.EnsureUser(ctx, accounts.User{ID: "u1", TenantID: "t9", Email: "b@x.test"})
		if err != nil {
			t.Fatal(err)
		}
		if got.Email != "a@x.test" || got.TenantID != "t1" {
			t.Errorf("returned %+v, want the first record", got)
		}
		stored, _ := r.GetUser(ctx, "u1")
		if stored.Email != "a@x.test" {
			t.Errorf("stored %+v, want the first record", stored)
		}
	})

	t.Run("20 concurrent first EnsureTenant calls create exactly one record", func(t *testing.T) {
		r, e := fresh(t)
		var wg sync.WaitGroup
		var wins atomic.Int32
		for i := 0; i < 20; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				got, err := e.EnsureTenant(ctx, accounts.Tenant{ID: "t1", Entitlements: accounts.Entitlements{MaxEvents: i + 1}})
				if err != nil {
					t.Error(err)
					return
				}
				stored, _ := r.GetTenant(ctx, "t1")
				if got.MaxEvents == stored.MaxEvents {
					wins.Add(1)
				}
			}()
		}
		wg.Wait()
		if wins.Load() != 20 {
			t.Errorf("only %d of 20 callers saw the one stored record", wins.Load())
		}
	})

	t.Run("20 concurrent first EnsureUser calls create exactly one record", func(t *testing.T) {
		r, e := fresh(t)
		var wg sync.WaitGroup
		var wins atomic.Int32
		for i := 0; i < 20; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				got, err := e.EnsureUser(ctx, accounts.User{ID: "u1", TenantID: "t1", DisplayName: string(rune('a' + i))})
				if err != nil {
					t.Error(err)
					return
				}
				stored, _ := r.GetUser(ctx, "u1")
				if got.DisplayName == stored.DisplayName {
					wins.Add(1)
				}
			}()
		}
		wg.Wait()
		if wins.Load() != 20 {
			t.Errorf("only %d of 20 callers saw the one stored record", wins.Load())
		}
	})

	t.Run("ListTenants returns only personal tenants", func(t *testing.T) {
		r, e := fresh(t)
		for _, tn := range []accounts.Tenant{
			{ID: "t1", Type: "personal", Plan: "free"},
			{ID: "t2", Type: "personal", Plan: "pro"},
			{ID: "tp", Type: "platform", Plan: "platform"},
		} {
			if _, err := e.EnsureTenant(ctx, tn); err != nil {
				t.Fatal(err)
			}
		}
		lister, ok := r.(interface {
			ListTenants(ctx context.Context) ([]accounts.Tenant, error)
		})
		if !ok {
			t.Fatalf("accounts.Repo %T lacks ListTenants(ctx) ([]Tenant, error)", r)
		}
		got, err := lister.ListTenants(ctx)
		if err != nil {
			t.Fatal(err)
		}
		ids := map[string]string{}
		for _, tn := range got {
			ids[tn.ID] = tn.Plan
		}
		if len(got) != 2 || ids["t1"] != "free" || ids["t2"] != "pro" {
			t.Errorf("ListTenants = %+v, want only t1 (free) and t2 (pro)", got)
		}
	})
}
