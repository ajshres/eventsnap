package events_test

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"eventsnap/api/internal/accounts"
	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/events"
)

// Requirements: FR-G1, FR-G2, FR-G9, QR-7, QR-8, TR-16, SEC-5.

type fakeTenants struct {
	ents        accounts.Entitlements
	compression string
}

func (f fakeTenants) Entitlements(context.Context, string) (accounts.Entitlements, error) {
	return f.ents, nil
}
func (f fakeTenants) Compression(context.Context, string) (string, error) {
	return f.compression, nil
}

var guestEnts = accounts.Entitlements{
	MaxEvents: 2, WindowDays: 30, RetentionDays: 90,
	PhotosPerGuest: 20, VideosPerGuest: 5, PhotoMaxMB: 15, VideoMaxMB: 50,
}

// publicSetup returns a service whose clock the test can move.
func publicSetup(t *testing.T, tn fakeTenants) (*events.Service, events.Repo, *time.Time) {
	t.Helper()
	clock := now
	repo := events.NewMemoryRepo()
	svc := events.New(repo, tn, func() time.Time { return clock }, uniqueSlugs())
	return svc, repo, &clock
}

func TestPublicStatusFollowsClock(t *testing.T) {
	ctx := context.Background()
	// input(): window 12-08 .. 12-11, event 12-10, expires 2027-03-10.
	expires := day(2026, 12, 10).AddDate(0, 0, 90)
	cases := []struct {
		name   string
		at     time.Time
		mutate func(*events.Event)
		want   events.PublicStatus
	}{
		{"before window start", day(2026, 12, 7), nil, "not_open"},
		{"inside window", day(2026, 12, 9), nil, "open"},
		{"after window end", day(2026, 12, 12), nil, "closed"},
		{"manually closed inside window", day(2026, 12, 9), func(e *events.Event) { e.ManuallyClosed = true }, "closed"},
		{"after expiry", expires.Add(time.Hour), nil, "expired"},
		{"disabled", day(2026, 12, 9), func(e *events.Event) { e.Disabled = true }, "disabled"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			svc, repo, clock := publicSetup(t, fakeTenants{guestEnts, "standard"})
			ev := createOne2(t, svc)
			if c.mutate != nil {
				ev, err := repo.Get(ctx, ev.TenantID, ev.ID)
				if err != nil {
					t.Fatal(err)
				}
				c.mutate(&ev)
				if err := repo.Update(ctx, ev); err != nil {
					t.Fatal(err)
				}
			}
			*clock = c.at
			got, err := svc.Public(ctx, ev.Slug)
			if err != nil {
				t.Fatal(err)
			}
			if got.Status != c.want {
				t.Errorf("status = %q, want %q", got.Status, c.want)
			}
		})
	}
}

func createOne2(t *testing.T, svc *events.Service) events.Event {
	t.Helper()
	return createOne(t, svc, "t1")
}

func TestPublicCarriesGuestFieldsLimitsAndCompression(t *testing.T) {
	ctx := context.Background()
	svc, _, clock := publicSetup(t, fakeTenants{guestEnts, "bypass"})
	in := input()
	in.WelcomeMessage = "Welcome, friends"
	in.Pin = strp("1234")
	ev, err := svc.Create(ctx, client("t1"), in)
	if err != nil {
		t.Fatal(err)
	}
	*clock = day(2026, 12, 9)

	got, err := svc.Public(ctx, ev.Slug)
	if err != nil {
		t.Fatal(err)
	}
	if got.Slug != ev.Slug || got.Name != "Asha and Ram" || got.Type != "wedding" ||
		!got.EventDate.Equal(day(2026, 12, 10)) || got.WelcomeMessage != "Welcome, friends" ||
		got.AccentColor != "#A1B2C3" {
		t.Errorf("public fields = %+v", got)
	}
	if !got.PinRequired {
		t.Error("PinRequired false although a PIN was set")
	}
	if got.Compression != "bypass" {
		t.Errorf("Compression = %q, want bypass", got.Compression)
	}
	want := events.GuestLimits{PhotosPerGuest: 20, VideosPerGuest: 5, PhotoMaxMB: 15, VideoMaxMB: 50}
	if got.Limits != want {
		t.Errorf("Limits = %+v, want %+v", got.Limits, want)
	}

	// No PIN set -> PinRequired false.
	svc2, _, clock2 := publicSetup(t, fakeTenants{guestEnts, "standard"})
	open := createOne(t, svc2, "t1")
	*clock2 = day(2026, 12, 9)
	p2, err := svc2.Public(ctx, open.Slug)
	if err != nil {
		t.Fatal(err)
	}
	if p2.PinRequired || p2.Compression != "standard" {
		t.Errorf("no-PIN public = PinRequired %v, Compression %q", p2.PinRequired, p2.Compression)
	}
}

// SEC-5: the public view never exposes the PIN hash, tenant or event id.
func TestPublicNeverExposesSecrets(t *testing.T) {
	typ := reflect.TypeOf(events.Public{})
	for i := 0; i < typ.NumField(); i++ {
		n := typ.Field(i).Name
		if strings.Contains(n, "Pin") && n != "PinRequired" {
			t.Errorf("Public has PIN-related field %q", n)
		}
		if n == "ID" || n == "TenantID" || strings.HasSuffix(n, "ID") {
			t.Errorf("Public has identifier field %q", n)
		}
	}

	svc, _, clock := publicSetup(t, fakeTenants{guestEnts, "standard"})
	in := input()
	in.Pin = strp("1234")
	ev, err := svc.Create(context.Background(), client("t1"), in)
	if err != nil {
		t.Fatal(err)
	}
	*clock = day(2026, 12, 9)
	got, err := svc.Public(context.Background(), ev.Slug)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(got)
	for _, secret := range []string{ev.PinHash, ev.ID, ev.TenantID} {
		if secret != "" && strings.Contains(string(b), secret) {
			t.Errorf("marshalled Public leaks %q: %s", secret, b)
		}
	}
}

func TestPublicOfReplacedSlugRevealsOnlySlugAndName(t *testing.T) {
	ctx := context.Background()
	svc, _, clock := publicSetup(t, fakeTenants{guestEnts, "standard"})
	in := input()
	in.WelcomeMessage = "secret welcome"
	in.Pin = strp("1234")
	ev, err := svc.Create(ctx, client("t1"), in)
	if err != nil {
		t.Fatal(err)
	}
	*clock = day(2026, 12, 9)
	renewed, err := svc.RegenerateLink(ctx, client("t1"), ev.ID)
	if err != nil {
		t.Fatal(err)
	}

	old, err := svc.Public(ctx, ev.Slug)
	if err != nil {
		t.Fatal(err)
	}
	want := events.Public{Slug: ev.Slug, Name: "Asha and Ram", Status: "replaced"}
	if !reflect.DeepEqual(old, want) {
		t.Errorf("Public(old slug) = %+v, want %+v", old, want)
	}

	cur, err := svc.Public(ctx, renewed.Slug)
	if err != nil {
		t.Fatal(err)
	}
	if cur.Status != "open" || cur.Slug != renewed.Slug {
		t.Errorf("Public(new slug) = status %q slug %q, want open %q", cur.Status, cur.Slug, renewed.Slug)
	}
}

func TestPublicAndResolveNotFound(t *testing.T) {
	ctx := context.Background()
	svc, _, _ := publicSetup(t, fakeTenants{guestEnts, "standard"})
	if _, err := svc.Public(ctx, "zzzzzzzz"); apperr.CodeOf(err) != apperr.NotFound {
		t.Errorf("Public(unknown) code = %q, want not_found", apperr.CodeOf(err))
	}
	if _, err := svc.Resolve(ctx, "zzzzzzzz"); apperr.CodeOf(err) != apperr.NotFound {
		t.Errorf("Resolve(unknown) code = %q, want not_found", apperr.CodeOf(err))
	}

	ev := createOne(t, svc, "t1")
	if err := svc.Delete(ctx, client("t1"), ev.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Public(ctx, ev.Slug); apperr.CodeOf(err) != apperr.NotFound {
		t.Errorf("Public(deleted) code = %q, want not_found", apperr.CodeOf(err))
	}
}

func TestResolveReturnsFullEventForCurrentSlugOnly(t *testing.T) {
	ctx := context.Background()
	svc, _, _ := publicSetup(t, fakeTenants{guestEnts, "standard"})
	in := input()
	in.Pin = strp("1234")
	ev, err := svc.Create(ctx, client("t1"), in)
	if err != nil {
		t.Fatal(err)
	}
	renewed, err := svc.RegenerateLink(ctx, client("t1"), ev.ID)
	if err != nil {
		t.Fatal(err)
	}

	got, err := svc.Resolve(ctx, renewed.Slug)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != ev.ID || got.TenantID != "t1" || got.PinHash == "" {
		t.Errorf("Resolve(current) = id %q tenant %q pinHash set %v", got.ID, got.TenantID, got.PinHash != "")
	}
	if _, err := svc.Resolve(ctx, ev.Slug); apperr.CodeOf(err) != apperr.NotFound {
		t.Errorf("Resolve(old slug) code = %q, want not_found", apperr.CodeOf(err))
	}
}

func TestPublicFillsDefaultsForUnsetFields(t *testing.T) {
	ctx := context.Background()
	svc, repo, clock := publicSetup(t, fakeTenants{guestEnts, ""})
	ev := createOne2(t, svc)
	ev, err := repo.Get(ctx, ev.TenantID, ev.ID)
	if err != nil {
		t.Fatal(err)
	}
	ev.Type, ev.AccentColor = "", ""
	if err := repo.Update(ctx, ev); err != nil {
		t.Fatal(err)
	}
	*clock = day(2026, 12, 9)

	got, err := svc.Public(ctx, ev.Slug)
	if err != nil {
		t.Fatal(err)
	}
	if got.Type != "other" || got.AccentColor != "#0E6B5E" || got.Compression != "standard" {
		t.Errorf("defaults = type %q, accent %q, compression %q; want other, #0E6B5E, standard",
			got.Type, got.AccentColor, got.Compression)
	}
}
