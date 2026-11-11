package accounts_test

import (
	"context"
	"testing"
	"time"

	"eventsnap/api/internal/accounts"
	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/auth"
)

var (
	t0     = time.Date(2026, 11, 11, 9, 0, 0, 0, time.UTC)
	client = auth.Principal{UserID: "u-dev-client", TenantID: "t-dev-client", Email: "client@eventsnap.local", Role: auth.RoleClient}
	admin  = auth.Principal{UserID: "u-dev-admin", TenantID: "t-dev-admin", Email: "admin@eventsnap.local", Role: auth.RoleAdmin}

	freeSeed = accounts.Entitlements{
		MaxEvents: 2, PhotosPerGuest: 20, VideosPerGuest: 5, PhotoMaxMB: 15, VideoMaxMB: 50,
		EventCapGB: 5, RetentionDays: 90, WindowDays: 30, LiveWallMax: 50,
	}
	platformSeed = accounts.Entitlements{
		MaxEvents: 0, PhotosPerGuest: 20, VideosPerGuest: 5, PhotoMaxMB: 15, VideoMaxMB: 150,
		EventCapGB: 25, RetentionDays: 365, WindowDays: 90, LiveWallMax: 0,
	}
)

type fakeCounter map[string]int

func (f fakeCounter) CountActive(_ context.Context, tenantID string) (int, error) {
	return f[tenantID], nil
}

func newSvc(t *testing.T) (*accounts.Service, accounts.Repo) {
	t.Helper()
	repo := accounts.NewMemoryRepo()
	return accounts.New(repo, fakeCounter{"t-dev-client": 1}, func() time.Time { return t0 }), repo
}

func TestEnsureCreatesPersonalTenantOnceForClient(t *testing.T) {
	ctx := context.Background()
	svc, repo := newSvc(t)

	me, err := svc.Ensure(ctx, client)
	if err != nil {
		t.Fatal(err)
	}
	if me.Tenant.ID != "t-dev-client" || me.Tenant.Type != "personal" || me.Tenant.Plan != "free" {
		t.Fatalf("tenant = %+v", me.Tenant)
	}
	if me.Tenant.OwnerUserID != "u-dev-client" {
		t.Fatalf("owner = %q", me.Tenant.OwnerUserID)
	}
	if me.Tenant.Entitlements != freeSeed {
		t.Fatalf("entitlements = %+v, want %+v", me.Tenant.Entitlements, freeSeed)
	}
	if me.User.ID != "u-dev-client" || me.User.TenantID != "t-dev-client" || me.User.Role != auth.RoleClient || me.User.Email != "client@eventsnap.local" {
		t.Fatalf("user = %+v", me.User)
	}
	if !me.User.CreatedAt.Equal(t0) {
		t.Fatalf("CreatedAt = %v", me.User.CreatedAt)
	}

	// Second call, later clock: same records, nothing duplicated.
	later := accounts.New(repo, fakeCounter{}, func() time.Time { return t0.Add(time.Hour) })
	again, err := later.Ensure(ctx, client)
	if err != nil {
		t.Fatal(err)
	}
	if again.Tenant != me.Tenant || again.User != me.User {
		t.Fatalf("second Ensure changed records: %+v vs %+v", again, me)
	}
	if !again.User.CreatedAt.Equal(t0) {
		t.Fatalf("CreatedAt changed to %v", again.User.CreatedAt)
	}
}

func TestEnsureCreatesPlatformTenantForAdmin(t *testing.T) {
	svc, _ := newSvc(t)
	me, err := svc.Ensure(context.Background(), admin)
	if err != nil {
		t.Fatal(err)
	}
	if me.Tenant.Type != "platform" || me.Tenant.Plan != "platform" {
		t.Fatalf("tenant = %+v", me.Tenant)
	}
	if me.Tenant.Entitlements != platformSeed {
		t.Fatalf("entitlements = %+v, want %+v", me.Tenant.Entitlements, platformSeed)
	}
	if me.User.Role != auth.RoleAdmin {
		t.Fatalf("role = %q", me.User.Role)
	}
}

func TestEnsureKeepsEditedEntitlements(t *testing.T) {
	ctx := context.Background()
	svc, repo := newSvc(t)
	if _, err := svc.Ensure(ctx, client); err != nil {
		t.Fatal(err)
	}
	tn, err := repo.GetTenant(ctx, "t-dev-client")
	if err != nil {
		t.Fatal(err)
	}
	tn.Entitlements.MaxEvents = 5
	if err := repo.PutTenant(ctx, tn); err != nil {
		t.Fatal(err)
	}

	me, err := svc.Ensure(ctx, client)
	if err != nil {
		t.Fatal(err)
	}
	if me.Tenant.Entitlements.MaxEvents != 5 {
		t.Fatalf("MaxEvents = %d, want 5", me.Tenant.Entitlements.MaxEvents)
	}
}

func TestMeReportsEventsUsedAndCompressionBypass(t *testing.T) {
	ctx := context.Background()
	svc, repo := newSvc(t)

	c, err := svc.Me(ctx, client)
	if err != nil {
		t.Fatal(err)
	}
	if c.EventsUsed != 1 {
		t.Fatalf("EventsUsed = %d, want 1", c.EventsUsed)
	}
	if c.Tenant.Flags.BypassCompression {
		t.Fatal("client must not bypass compression")
	}

	a, err := svc.Me(ctx, admin)
	if err != nil {
		t.Fatal(err)
	}
	if !a.Tenant.Flags.BypassCompression {
		t.Fatal("admin must bypass compression")
	}
	stored, err := repo.GetTenant(ctx, "t-dev-admin")
	if err != nil {
		t.Fatal(err)
	}
	if stored.Flags.BypassCompression {
		t.Fatal("admin bypass must not be stored")
	}
}

func TestEntitlementsForTenant(t *testing.T) {
	ctx := context.Background()
	svc, _ := newSvc(t)
	if _, err := svc.Ensure(ctx, client); err != nil {
		t.Fatal(err)
	}
	got, err := svc.Entitlements(ctx, "t-dev-client")
	if err != nil {
		t.Fatal(err)
	}
	if got != freeSeed {
		t.Fatalf("got %+v, want %+v", got, freeSeed)
	}

	_, err = svc.Entitlements(ctx, "t-unknown")
	if apperr.CodeOf(err) != apperr.NotFound {
		t.Fatalf("code = %q, err = %v", apperr.CodeOf(err), err)
	}
}
