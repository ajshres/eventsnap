package accounts_test

import (
	"context"
	"fmt"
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
	got, err := svc.ListTenants(ctx, admin)
	if err != nil {
		t.Fatal(err)
	}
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
	if _, err := svc.ListTenants(context.Background(), client); apperr.CodeOf(err) != apperr.Forbidden {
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
