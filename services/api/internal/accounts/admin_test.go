package accounts_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"eventsnap/api/internal/accounts"
	"eventsnap/api/internal/apperr"
)

// ADR 0018 preset table.
var adminPresets = []accounts.Plan{
	{ID: "free", Entitlements: freeSeed},
	{ID: "pro", Entitlements: accounts.Entitlements{
		MaxEvents: 5, PhotosPerGuest: 50, VideosPerGuest: 10, PhotoMaxMB: 15, VideoMaxMB: 150,
		EventCapGB: 10, RetentionDays: 180, WindowDays: 60, LiveWallMax: 200}},
	{ID: "premium", Entitlements: accounts.Entitlements{
		MaxEvents: 20, PhotosPerGuest: 100, VideosPerGuest: 20, PhotoMaxMB: 25, VideoMaxMB: 300,
		EventCapGB: 25, RetentionDays: 365, WindowDays: 90, LiveWallMax: 0}},
}

var validCustom = accounts.Entitlements{
	MaxEvents: 7, PhotosPerGuest: 33, VideosPerGuest: 4, PhotoMaxMB: 40, VideoMaxMB: 500,
	EventCapGB: 12, RetentionDays: 200, WindowDays: 45, LiveWallMax: 99,
}

func seeded(t *testing.T) *accounts.Service {
	t.Helper()
	svc, _ := newSvc(t)
	ctx := context.Background()
	if _, err := svc.Ensure(ctx, client); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Ensure(ctx, admin); err != nil {
		t.Fatal(err)
	}
	return svc
}

func TestPlansListsFreeProPremiumPerADR0018(t *testing.T) {
	got := accounts.New(accounts.NewMemoryRepo(), fakeCounter{}, nil).Plans()
	if len(got) != 3 {
		t.Fatalf("Plans = %+v", got)
	}
	for i, want := range adminPresets {
		if got[i] != want {
			t.Errorf("Plans[%d] = %+v, want %+v", i, got[i], want)
		}
	}
}

func TestSetEntitlementsPresetCopiesValuesAndStoresPlan(t *testing.T) {
	ctx := context.Background()
	for _, want := range adminPresets[1:] {
		t.Run(want.ID, func(t *testing.T) {
			svc := seeded(t)
			got, err := svc.SetEntitlements(ctx, admin, "t-dev-client", want.ID, nil)
			if err != nil {
				t.Fatal(err)
			}
			if got.Tenant.ID != "t-dev-client" || got.Plan != want.ID || got.Tenant.Entitlements != want.Entitlements {
				t.Errorf("summary = %+v", got)
			}
			if got.OwnerEmail != "client@eventsnap.local" || got.EventsUsed != 1 {
				t.Errorf("owner/events = %q/%d", got.OwnerEmail, got.EventsUsed)
			}
			stored, _ := svc.Entitlements(ctx, "t-dev-client")
			if stored != want.Entitlements {
				t.Errorf("stored = %+v", stored)
			}
		})
	}
}

func TestSetEntitlementsCustomStoresValuesAndPlanCustom(t *testing.T) {
	ctx := context.Background()
	svc := seeded(t)
	c := validCustom
	got, err := svc.SetEntitlements(ctx, admin, "t-dev-client", "custom", &c)
	if err != nil {
		t.Fatal(err)
	}
	if got.Plan != "custom" || got.Tenant.Entitlements != validCustom {
		t.Errorf("summary = %+v", got)
	}
	stored, _ := svc.Entitlements(ctx, "t-dev-client")
	if stored != validCustom {
		t.Errorf("stored = %+v", stored)
	}
}

func TestSetEntitlementsCustomOutsideRangeIsInvalid(t *testing.T) {
	ctx := context.Background()
	type field struct {
		name     string
		set      func(*accounts.Entitlements, int)
		min, max int
	}
	fields := []field{
		{"maxEvents", func(e *accounts.Entitlements, v int) { e.MaxEvents = v }, 0, 1000},
		{"photosPerGuest", func(e *accounts.Entitlements, v int) { e.PhotosPerGuest = v }, 1, 1000},
		{"videosPerGuest", func(e *accounts.Entitlements, v int) { e.VideosPerGuest = v }, 0, 200},
		{"photoMaxMb", func(e *accounts.Entitlements, v int) { e.PhotoMaxMB = v }, 1, 100},
		{"videoMaxMb", func(e *accounts.Entitlements, v int) { e.VideoMaxMB = v }, 1, 2048},
		{"eventCapGb", func(e *accounts.Entitlements, v int) { e.EventCapGB = v }, 1, 1000},
		{"retentionDays", func(e *accounts.Entitlements, v int) { e.RetentionDays = v }, 1, 3650},
		{"windowDays", func(e *accounts.Entitlements, v int) { e.WindowDays = v }, 1, 365},
		{"liveWallMax", func(e *accounts.Entitlements, v int) { e.LiveWallMax = v }, 0, 10000},
	}
	for _, f := range fields {
		for _, v := range []int{f.min - 1, f.max + 1} {
			t.Run(fmt.Sprintf("%s=%d", f.name, v), func(t *testing.T) {
				svc := seeded(t)
				c := validCustom
				f.set(&c, v)
				if _, err := svc.SetEntitlements(ctx, admin, "t-dev-client", "custom", &c); apperr.CodeOf(err) != apperr.InvalidRequest {
					t.Errorf("err = %v, want invalid_request", err)
				}
				if stored, _ := svc.Entitlements(ctx, "t-dev-client"); stored != freeSeed {
					t.Errorf("tenant changed to %+v", stored)
				}
			})
		}
	}
	t.Run("range edges are accepted", func(t *testing.T) {
		svc := seeded(t)
		c := accounts.Entitlements{MaxEvents: 1000, PhotosPerGuest: 1, VideosPerGuest: 0, PhotoMaxMB: 100, VideoMaxMB: 2048,
			EventCapGB: 1000, RetentionDays: 3650, WindowDays: 1, LiveWallMax: 10000}
		if _, err := svc.SetEntitlements(ctx, admin, "t-dev-client", "custom", &c); err != nil {
			t.Errorf("err = %v", err)
		}
	})
}

func TestSetEntitlementsRejectsBadPlanAndMissingValues(t *testing.T) {
	ctx := context.Background()
	svc := seeded(t)
	if _, err := svc.SetEntitlements(ctx, admin, "t-dev-client", "custom", nil); apperr.CodeOf(err) != apperr.InvalidRequest {
		t.Errorf("custom without values: err = %v, want invalid_request", err)
	}
	if _, err := svc.SetEntitlements(ctx, admin, "t-dev-client", "gold", nil); apperr.CodeOf(err) != apperr.InvalidRequest {
		t.Errorf("unknown plan: err = %v, want invalid_request", err)
	}
	if _, err := svc.SetEntitlements(ctx, admin, "t-dev-client", "platform", nil); apperr.CodeOf(err) != apperr.InvalidRequest {
		t.Errorf("platform plan: err = %v, want invalid_request", err)
	}
}

func TestSetEntitlementsGuards(t *testing.T) {
	ctx := context.Background()
	svc := seeded(t)
	if _, err := svc.SetEntitlements(ctx, client, "t-dev-client", "pro", nil); apperr.CodeOf(err) != apperr.Forbidden {
		t.Errorf("non-admin: err = %v, want forbidden", err)
	}
	if stored, _ := svc.Entitlements(ctx, "t-dev-client"); stored != freeSeed {
		t.Errorf("non-admin changed tenant: %+v", stored)
	}
	if _, err := svc.SetEntitlements(ctx, admin, "t-dev-admin", "pro", nil); apperr.CodeOf(err) != apperr.Forbidden {
		t.Errorf("platform tenant: err = %v, want forbidden", err)
	}
	if _, err := svc.SetEntitlements(ctx, admin, "t-nope", "pro", nil); apperr.CodeOf(err) != apperr.NotFound {
		t.Errorf("unknown tenant: err = %v, want not_found", err)
	}
}

func TestListTenantsShowsOnlyClientTenantsWithOwnerAndUsage(t *testing.T) {
	ctx := context.Background()
	svc := seeded(t)
	page, err := svc.ListTenants(ctx, admin, accounts.TenantQuery{})
	if err != nil {
		t.Fatal(err)
	}
	got := page.Items
	if len(got) != 1 {
		t.Fatalf("ListTenants = %+v, want only the client tenant", got)
	}
	s := got[0]
	if s.Tenant.ID != "t-dev-client" || s.OwnerEmail != "client@eventsnap.local" || s.EventsUsed != 1 || s.Plan != "free" || s.Tenant.Entitlements != freeSeed {
		t.Errorf("summary = %+v", s)
	}
}

func TestListTenantsForbiddenForNonAdmin(t *testing.T) {
	svc := seeded(t)
	if _, err := svc.ListTenants(context.Background(), client, accounts.TenantQuery{}); apperr.CodeOf(err) != apperr.Forbidden {
		t.Errorf("err = %v, want forbidden", err)
	}
}

func TestSetEntitlementsPresetPlanWithCustomValuesIsInvalid(t *testing.T) {
	ctx := context.Background()
	svc := seeded(t)
	c := validCustom
	if _, err := svc.SetEntitlements(ctx, admin, "t-dev-client", "pro", &c); apperr.CodeOf(err) != apperr.InvalidRequest {
		t.Errorf("err = %v, want invalid_request", err)
	}
	if stored, _ := svc.Entitlements(ctx, "t-dev-client"); stored != freeSeed {
		t.Errorf("tenant changed to %+v", stored)
	}
}

func seedClients(t *testing.T, n int) (*accounts.Service, accounts.Repo) {
	t.Helper()
	svc, repo := newSvc(t)
	ctx := context.Background()
	for i := 0; i < n; i++ {
		tid, uid := fmt.Sprintf("t-%02d", i), fmt.Sprintf("u-%02d", i)
		if err := repo.PutTenant(ctx, accounts.Tenant{ID: tid, Type: "personal", OwnerUserID: uid, Plan: "free"}); err != nil {
			t.Fatal(err)
		}
		if err := repo.PutUser(ctx, accounts.User{ID: uid, TenantID: tid, Email: fmt.Sprintf("user%02d@x.test", i)}); err != nil {
			t.Fatal(err)
		}
	}
	return svc, repo
}

func TestListTenantsPagesWithDefaultsAndTotal(t *testing.T) {
	ctx := context.Background()
	svc, _ := seedClients(t, 30)
	p1, err := svc.ListTenants(ctx, admin, accounts.TenantQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if p1.Total != 30 || p1.Page != 1 || p1.PageSize != 25 || len(p1.Items) != 25 {
		t.Fatalf("page 1 = total %d page %d size %d items %d", p1.Total, p1.Page, p1.PageSize, len(p1.Items))
	}
	if p1.Items[0].OwnerEmail != "user00@x.test" {
		t.Errorf("first owner = %q, want user00@x.test", p1.Items[0].OwnerEmail)
	}
	p2, err := svc.ListTenants(ctx, admin, accounts.TenantQuery{Page: 2})
	if err != nil {
		t.Fatal(err)
	}
	if p2.Total != 30 || p2.Page != 2 || p2.PageSize != 25 || len(p2.Items) != 5 {
		t.Fatalf("page 2 = total %d page %d size %d items %d", p2.Total, p2.Page, p2.PageSize, len(p2.Items))
	}
	if p2.Items[0].OwnerEmail != "user25@x.test" {
		t.Errorf("page 2 first owner = %q, want user25@x.test", p2.Items[0].OwnerEmail)
	}
}

func TestListTenantsSearchFiltersAndCountsMatches(t *testing.T) {
	svc, _ := seedClients(t, 30)
	got, err := svc.ListTenants(context.Background(), admin, accounts.TenantQuery{Q: "USER1", PageSize: 5})
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != 10 || len(got.Items) != 5 || got.PageSize != 5 {
		t.Fatalf("got total %d items %d size %d, want 10/5/5", got.Total, len(got.Items), got.PageSize)
	}
}

func TestListTenantsRejectsBadPagingAndLongSearch(t *testing.T) {
	svc, _ := seedClients(t, 1)
	cases := map[string]accounts.TenantQuery{
		"page below 1":       {Page: -1},
		"pageSize below 1":   {PageSize: -1},
		"pageSize above 100": {PageSize: 101},
		"page above 100000":  {Page: 100001},
		"q over 100 runes":   {Q: strings.Repeat("é", 101)},
	}
	for name, q := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := svc.ListTenants(context.Background(), admin, q); apperr.CodeOf(err) != apperr.InvalidRequest {
				t.Errorf("err = %v, want invalid_request", err)
			}
		})
	}
	if _, err := svc.ListTenants(context.Background(), admin, accounts.TenantQuery{PageSize: 100, Q: strings.Repeat("é", 100)}); err != nil {
		t.Errorf("limits themselves must be accepted: %v", err)
	}
	if got, err := svc.ListTenants(context.Background(), admin, accounts.TenantQuery{Page: 100000, PageSize: 100}); err != nil || len(got.Items) != 0 {
		t.Errorf("page 100000 must be accepted and empty: items %v err %v", got.Items, err)
	}
}

func TestGetTenantAdminGetsSummaryOfClientTenantWithOwnerEmail(t *testing.T) {
	svc := seeded(t)
	s, err := svc.GetTenant(context.Background(), admin, "t-dev-client")
	if err != nil {
		t.Fatal(err)
	}
	if s.Tenant.ID != "t-dev-client" || s.OwnerEmail != "client@eventsnap.local" || s.EventsUsed != 1 || s.Plan != "free" || s.Tenant.Entitlements != freeSeed {
		t.Errorf("summary = %+v", s)
	}
}

func TestGetTenantUnknownIdIsNotFound(t *testing.T) {
	svc := seeded(t)
	if _, err := svc.GetTenant(context.Background(), admin, "t-unknown"); apperr.CodeOf(err) != apperr.NotFound {
		t.Errorf("err = %v, want not_found", err)
	}
}

func TestGetTenantPlatformTenantIsNotFound(t *testing.T) {
	svc := seeded(t)
	if _, err := svc.GetTenant(context.Background(), admin, "t-platform"); apperr.CodeOf(err) != apperr.NotFound {
		t.Errorf("err = %v, want not_found", err)
	}
}

func TestGetTenantForbiddenForNonAdmin(t *testing.T) {
	svc := seeded(t)
	if _, err := svc.GetTenant(context.Background(), client, "t-dev-client"); apperr.CodeOf(err) != apperr.Forbidden {
		t.Errorf("err = %v, want forbidden", err)
	}
}
