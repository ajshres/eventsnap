// Package accountstest holds the shared contract suite for accounts.Repo.
package accountstest

import (
	"context"
	"fmt"
	"reflect"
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

// Identity lookups the port must offer (ADR 0019, T-206). Email is compared
// case-insensitively. Not found is apperr.NotFound. EnsureUser with an ID that
// is absent but an email (any case) already held by another user stores
// nothing and returns the existing user: one email, one user.
type identityRepo interface {
	UserByIdentity(ctx context.Context, issuer, subject string) (accounts.User, error)
	UserByEmail(ctx context.Context, email string) (accounts.User, error)
	AddIdentity(ctx context.Context, userID string, id accounts.Identity) error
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

	seedSearch := func(t *testing.T, r accounts.Repo, owners [][2]string) {
		t.Helper()
		for i, o := range owners { // o = {email, displayName}
			tid, uid := fmt.Sprintf("t%02d", i), fmt.Sprintf("u%02d", i)
			if err := r.PutTenant(ctx, accounts.Tenant{ID: tid, Type: "personal", OwnerUserID: uid, Plan: "free"}); err != nil {
				t.Fatal(err)
			}
			if err := r.PutUser(ctx, accounts.User{ID: uid, TenantID: tid, Email: o[0], DisplayName: o[1]}); err != nil {
				t.Fatal(err)
			}
		}
	}
	tenantIDs := func(ts []accounts.Tenant) []string {
		out := []string{}
		for _, x := range ts {
			out = append(out, x.ID)
		}
		return out
	}

	t.Run("SearchTenants matches part of the owner email, any case", func(t *testing.T) {
		r, _ := fresh(t)
		seedSearch(t, r, [][2]string{{"Maya@Example.test", "M"}, {"bob@other.test", "B"}})
		got, total, err := r.SearchTenants(ctx, accounts.TenantQuery{Q: "aYa@exam", Page: 1, PageSize: 10})
		if err != nil {
			t.Fatal(err)
		}
		if total != 1 || !reflect.DeepEqual(tenantIDs(got), []string{"t00"}) {
			t.Errorf("got %v total %d, want [t00] total 1", tenantIDs(got), total)
		}
	})

	t.Run("SearchTenants matches part of the owner display name, any case", func(t *testing.T) {
		r, _ := fresh(t)
		seedSearch(t, r, [][2]string{{"a@x.test", "Sita Rai"}, {"b@x.test", "Ram Thapa"}})
		got, total, err := r.SearchTenants(ctx, accounts.TenantQuery{Q: "ITA r", Page: 1, PageSize: 10})
		if err != nil {
			t.Fatal(err)
		}
		if total != 1 || !reflect.DeepEqual(tenantIDs(got), []string{"t00"}) {
			t.Errorf("got %v total %d, want [t00] total 1", tenantIDs(got), total)
		}
	})

	t.Run("SearchTenants with no match returns nothing and total 0", func(t *testing.T) {
		r, _ := fresh(t)
		seedSearch(t, r, [][2]string{{"a@x.test", "A"}})
		got, total, err := r.SearchTenants(ctx, accounts.TenantQuery{Q: "zzz", Page: 1, PageSize: 10})
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 0 || total != 0 {
			t.Errorf("got %v total %d, want none", tenantIDs(got), total)
		}
	})

	t.Run("SearchTenants takes regex characters literally", func(t *testing.T) {
		r, _ := fresh(t)
		seedSearch(t, r, [][2]string{{"abc@x.test", "N"}, {"a.c@x.test", "N"}})
		got, total, err := r.SearchTenants(ctx, accounts.TenantQuery{Q: "a.c", Page: 1, PageSize: 10})
		if err != nil {
			t.Fatal(err)
		}
		if total != 1 || !reflect.DeepEqual(tenantIDs(got), []string{"t01"}) {
			t.Errorf("got %v total %d, want only t01 (a.c@x.test)", tenantIDs(got), total)
		}
	})

	t.Run("SearchTenants without Q returns only personal tenants ordered by owner email ignoring case", func(t *testing.T) {
		r, e := fresh(t)
		seedSearch(t, r, [][2]string{{"Zed@x.test", ""}, {"adam@x.test", ""}, {"Bob@x.test", ""}})
		if _, err := e.EnsureTenant(ctx, accounts.Tenant{ID: "tp", Type: "platform", Plan: "platform"}); err != nil {
			t.Fatal(err)
		}
		got, total, err := r.SearchTenants(ctx, accounts.TenantQuery{Page: 1, PageSize: 10})
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{"t01", "t02", "t00"}; total != 3 || !reflect.DeepEqual(tenantIDs(got), want) {
			t.Errorf("got %v total %d, want %v total 3", tenantIDs(got), total, want)
		}
	})

	t.Run("SearchTenants pages: page 2 of 5 rows by 2, and a page past the end keeps the total", func(t *testing.T) {
		r, _ := fresh(t)
		seedSearch(t, r, [][2]string{{"e@x.test", ""}, {"d@x.test", ""}, {"c@x.test", ""}, {"b@x.test", ""}, {"a@x.test", ""}})
		got, total, err := r.SearchTenants(ctx, accounts.TenantQuery{Page: 2, PageSize: 2})
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{"t02", "t01"}; total != 5 || !reflect.DeepEqual(tenantIDs(got), want) {
			t.Errorf("page 2 = %v total %d, want %v total 5", tenantIDs(got), total, want)
		}
		got, total, err = r.SearchTenants(ctx, accounts.TenantQuery{Page: 9, PageSize: 2})
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 0 || total != 5 {
			t.Errorf("past the end = %v total %d, want none and total 5", tenantIDs(got), total)
		}
	})

	idFresh := func(t *testing.T) (accounts.Repo, ensurer, identityRepo) {
		r, e := fresh(t)
		ir, ok := r.(identityRepo)
		if !ok {
			t.Fatalf("accounts.Repo %T lacks UserByIdentity/UserByEmail/AddIdentity", r)
		}
		return r, e, ir
	}

	t.Run("a user is found by a linked identity, and unknown identities are NotFound", func(t *testing.T) {
		_, e, ir := idFresh(t)
		if _, err := e.EnsureUser(ctx, accounts.User{ID: "u1", TenantID: "t1", Email: "a@x.test"}); err != nil {
			t.Fatal(err)
		}
		if _, err := ir.UserByIdentity(ctx, "iss", "sub-1"); apperr.CodeOf(err) != apperr.NotFound {
			t.Fatalf("before link err = %v, want NotFound", err)
		}
		if err := ir.AddIdentity(ctx, "u1", accounts.Identity{Issuer: "iss", Subject: "sub-1", Provider: "Google"}); err != nil {
			t.Fatal(err)
		}
		got, err := ir.UserByIdentity(ctx, "iss", "sub-1")
		if err != nil || got.ID != "u1" {
			t.Fatalf("got %+v, err %v", got, err)
		}
		if _, err := ir.UserByIdentity(ctx, "other-iss", "sub-1"); apperr.CodeOf(err) != apperr.NotFound {
			t.Fatalf("other issuer err = %v, want NotFound", err)
		}
		if _, err := ir.UserByIdentity(ctx, "iss", "sub-2"); apperr.CodeOf(err) != apperr.NotFound {
			t.Fatalf("other subject err = %v, want NotFound", err)
		}
	})

	t.Run("a user holds several identities", func(t *testing.T) {
		_, e, ir := idFresh(t)
		if _, err := e.EnsureUser(ctx, accounts.User{ID: "u1", TenantID: "t1", Email: "a@x.test"}); err != nil {
			t.Fatal(err)
		}
		for _, id := range []accounts.Identity{{Issuer: "iss", Subject: "g", Provider: "Google"}, {Issuer: "iss", Subject: "o", Provider: "Outlook"}} {
			if err := ir.AddIdentity(ctx, "u1", id); err != nil {
				t.Fatal(err)
			}
		}
		for _, sub := range []string{"g", "o"} {
			if got, err := ir.UserByIdentity(ctx, "iss", sub); err != nil || got.ID != "u1" {
				t.Fatalf("sub %s: got %+v, err %v", sub, got, err)
			}
		}
	})

	t.Run("UserByEmail ignores case and surrounding spaces in the query", func(t *testing.T) {
		_, e, ir := idFresh(t)
		if _, err := e.EnsureUser(ctx, accounts.User{ID: "u1", TenantID: "t1", Email: "ann@x.test"}); err != nil {
			t.Fatal(err)
		}
		got, err := ir.UserByEmail(ctx, " ANN@X.test ")
		if err != nil || got.ID != "u1" {
			t.Fatalf("got %+v, err %v", got, err)
		}
		if _, err := ir.UserByEmail(ctx, "bob@x.test"); apperr.CodeOf(err) != apperr.NotFound {
			t.Fatalf("err = %v, want NotFound", err)
		}
	})

	t.Run("one email, one user: EnsureUser with another id and the same email returns the existing user", func(t *testing.T) {
		r, e, _ := idFresh(t)
		if _, err := e.EnsureUser(ctx, accounts.User{ID: "u1", TenantID: "t1", Email: "ann@x.test"}); err != nil {
			t.Fatal(err)
		}
		got, err := e.EnsureUser(ctx, accounts.User{ID: "u2", TenantID: "t2", Email: "ANN@x.test"})
		if err != nil || got.ID != "u1" {
			t.Fatalf("got %+v, err %v, want the existing u1", got, err)
		}
		if _, err := r.GetUser(ctx, "u2"); apperr.CodeOf(err) != apperr.NotFound {
			t.Fatalf("u2 stored despite duplicate email: err = %v", err)
		}
	})

	t.Run("20 concurrent EnsureUser calls with one email and different ids create one user", func(t *testing.T) {
		_, e, _ := idFresh(t)
		var wg sync.WaitGroup
		ids := make([]string, 20)
		for i := 0; i < 20; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				got, err := e.EnsureUser(ctx, accounts.User{ID: string(rune('a' + i)), TenantID: "t", Email: "same@x.test"})
				if err != nil {
					t.Error(err)
					return
				}
				ids[i] = got.ID
			}()
		}
		wg.Wait()
		for i, id := range ids {
			if id != ids[0] {
				t.Fatalf("caller %d saw user %q, caller 0 saw %q", i, id, ids[0])
			}
		}
	})
}
