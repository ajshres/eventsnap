package events_test

import (
	"context"
	"regexp"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"eventsnap/api/internal/accounts"
	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/auth"
	"eventsnap/api/internal/events"
)

var now = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

type fakeEnts map[string]accounts.Entitlements

func (f fakeEnts) Entitlements(_ context.Context, tenantID string) (accounts.Entitlements, error) {
	return f[tenantID], nil
}

// Compression is "standard" for every tenant; public_test.go uses its own
// fake when a test needs a tenant that bypasses compression.
func (f fakeEnts) Compression(_ context.Context, _ string) (string, error) {
	return "standard", nil
}

var free = accounts.Entitlements{MaxEvents: 2, WindowDays: 30, RetentionDays: 90}

func client(tenant string) auth.Principal {
	return auth.Principal{UserID: "u-" + tenant, TenantID: tenant, Role: auth.RoleClient}
}

func day(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

// valid input: event on 2026-12-10, window 12-08 .. 12-11 (draft at now).
func input() events.Input {
	return events.Input{
		Name:        "Asha and Ram",
		Type:        "wedding",
		EventDate:   day(2026, 12, 10),
		AccentColor: "#A1B2C3",
		WindowStart: day(2026, 12, 8),
		WindowEnd:   day(2026, 12, 11),
	}
}

func newService(slugs func() string, ents fakeEnts) (*events.Service, events.Repo) {
	repo := events.NewMemoryRepo()
	if slugs == nil {
		slugs = events.RandomSlug
	}
	return events.New(repo, ents, func() time.Time { return now }, slugs), repo
}

func seqSlugs(s ...string) func() string {
	i := 0
	return func() string {
		v := s[min(i, len(s)-1)]
		i++
		return v
	}
}

func uniqueSlugs() func() string {
	i := 0
	return func() string {
		i++
		return strings.Repeat(string(rune('a'+i%26)), 4) + strings.Repeat(string(rune('a'+(i/26)%26)), 4)
	}
}

func TestCreateStoresEventUnderPrincipalTenant(t *testing.T) {
	svc, repo := newService(nil, fakeEnts{"t1": free})
	ctx := context.Background()

	draft, err := svc.Create(ctx, client("t1"), input())
	if err != nil {
		t.Fatal(err)
	}
	if draft.TenantID != "t1" {
		t.Errorf("tenant = %q, want t1", draft.TenantID)
	}
	if !regexp.MustCompile(`^[a-z2-7]{8,}$`).MatchString(draft.Slug) {
		t.Errorf("slug %q does not match ^[a-z2-7]{8,}$", draft.Slug)
	}
	if want := day(2026, 12, 10).AddDate(0, 0, 90); !draft.ExpiresAt.Equal(want) {
		t.Errorf("ExpiresAt = %v, want %v", draft.ExpiresAt, want)
	}
	if draft.Status != "draft" {
		t.Errorf("status = %q, want draft before window start", draft.Status)
	}
	if draft.PinSet() {
		t.Error("PinSet true without a PIN")
	}
	got, err := repo.Get(ctx, "t1", draft.ID)
	if err != nil || got.ID != draft.ID {
		t.Fatalf("stored event not found: %v", err)
	}

	in := input()
	in.EventDate, in.WindowStart, in.WindowEnd = day(2026, 12, 1), day(2026, 11, 30), day(2026, 12, 2)
	open, err := svc.Create(ctx, client("t1"), in)
	if err != nil {
		t.Fatal(err)
	}
	if open.Status != "open" {
		t.Errorf("status = %q, want open inside window", open.Status)
	}
}

func TestPinIsStoredOnlyAsBcryptHash(t *testing.T) {
	svc, _ := newService(nil, fakeEnts{"t1": free})
	in := input()
	pin := "1234"
	in.Pin = &pin
	ev, err := svc.Create(context.Background(), client("t1"), in)
	if err != nil {
		t.Fatal(err)
	}
	if !ev.PinSet() || ev.PinHash == "1234" {
		t.Fatalf("PIN not hashed: PinSet=%v hash=%q", ev.PinSet(), ev.PinHash)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(ev.PinHash), []byte("1234")); err != nil {
		t.Errorf("hash does not match PIN: %v", err)
	}
}

func TestInvalidPinsAreRejected(t *testing.T) {
	for _, pin := range []string{"123", "1234567", "12a4"} {
		t.Run(pin, func(t *testing.T) {
			svc, _ := newService(nil, fakeEnts{"t1": free})
			in := input()
			in.Pin = &pin
			_, err := svc.Create(context.Background(), client("t1"), in)
			if apperr.CodeOf(err) != apperr.InvalidRequest {
				t.Errorf("code = %q, want invalid_request (err %v)", apperr.CodeOf(err), err)
			}
		})
	}
}

func TestCreateValidation(t *testing.T) {
	cases := map[string]func(*events.Input){
		"empty name":              func(i *events.Input) { i.Name = "" },
		"unknown type":            func(i *events.Input) { i.Type = "party" },
		"welcome 281 runes":       func(i *events.Input) { i.WelcomeMessage = strings.Repeat("न", 281) },
		"accent name":             func(i *events.Input) { i.AccentColor = "red" },
		"accent five digits":      func(i *events.Input) { i.AccentColor = "#12345" },
		"window end before start": func(i *events.Input) { i.WindowStart, i.WindowEnd = day(2026, 12, 11), day(2026, 12, 8) },
		"start over 7d early":     func(i *events.Input) { i.WindowStart = day(2026, 12, 2) },
		"end over WindowDays":     func(i *events.Input) { i.WindowEnd = day(2026, 12, 10).AddDate(0, 0, 31) },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			svc, _ := newService(nil, fakeEnts{"t1": free})
			in := input()
			mutate(&in)
			_, err := svc.Create(context.Background(), client("t1"), in)
			if apperr.CodeOf(err) != apperr.InvalidRequest {
				t.Errorf("code = %q, want invalid_request (err %v)", apperr.CodeOf(err), err)
			}
		})
	}

	t.Run("welcome 280 Devanagari runes is valid", func(t *testing.T) {
		svc, _ := newService(nil, fakeEnts{"t1": free})
		in := input()
		in.WelcomeMessage = strings.Repeat("न", 280)
		if _, err := svc.Create(context.Background(), client("t1"), in); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})
}

func TestEventLimit(t *testing.T) {
	ctx := context.Background()
	create := func(svc *events.Service, p auth.Principal, n int) error {
		var err error
		for i := 0; i < n; i++ {
			_, err = svc.Create(ctx, p, input())
			if err != nil {
				return err
			}
		}
		return nil
	}

	t.Run("client blocked at MaxEvents", func(t *testing.T) {
		svc, _ := newService(uniqueSlugs(), fakeEnts{"t1": free})
		if err := create(svc, client("t1"), 2); err != nil {
			t.Fatal(err)
		}
		_, err := svc.Create(ctx, client("t1"), input())
		if apperr.CodeOf(err) != apperr.EventLimitReached {
			t.Errorf("code = %q, want event_limit_reached", apperr.CodeOf(err))
		}
	})
	t.Run("admin exempt", func(t *testing.T) {
		svc, _ := newService(uniqueSlugs(), fakeEnts{"tp": free})
		admin := auth.Principal{UserID: "a", TenantID: "tp", Role: auth.RoleAdmin}
		if err := create(svc, admin, 3); err != nil {
			t.Errorf("admin blocked: %v", err)
		}
	})
	t.Run("zero means unlimited", func(t *testing.T) {
		e := free
		e.MaxEvents = 0
		svc, _ := newService(uniqueSlugs(), fakeEnts{"t1": e})
		if err := create(svc, client("t1"), 5); err != nil {
			t.Errorf("blocked with MaxEvents 0: %v", err)
		}
	})
}

func TestDeletedEventsAreNotCountedOrListed(t *testing.T) {
	svc, repo := newService(nil, fakeEnts{"t1": free})
	ctx := context.Background()
	if err := repo.Insert(ctx, events.Event{ID: "ev-del", TenantID: "t1", Slug: "ddddddde", Name: "Gone", Status: "deleted"}); err != nil {
		t.Fatal(err)
	}
	if n, err := repo.CountActive(ctx, "t1"); err != nil || n != 0 {
		t.Errorf("CountActive = %d, %v; want 0", n, err)
	}
	if n, err := svc.CountActive(ctx, "t1"); err != nil || n != 0 {
		t.Errorf("service CountActive = %d, %v; want 0", n, err)
	}
	list, err := svc.List(ctx, client("t1"))
	if err != nil || len(list) != 0 {
		t.Errorf("List = %v, %v; want empty", list, err)
	}
}

func TestTenantIsolation(t *testing.T) {
	svc, _ := newService(uniqueSlugs(), fakeEnts{"t1": free, "t2": free})
	ctx := context.Background()
	a, err := svc.Create(ctx, client("t1"), input())
	if err != nil {
		t.Fatal(err)
	}
	b, err := svc.Create(ctx, client("t2"), input())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Get(ctx, client("t2"), a.ID); apperr.CodeOf(err) != apperr.NotFound {
		t.Errorf("cross-tenant Get code = %q, want not_found", apperr.CodeOf(err))
	}
	list, err := svc.List(ctx, client("t1"))
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != a.ID || list[0].ID == b.ID {
		t.Errorf("List returned %+v, want only t1's event", list)
	}
}

func TestSlugCollisionRetries(t *testing.T) {
	svc, repo := newService(seqSlugs("aaaaaaaa", "bbbbbbbb"), fakeEnts{"t1": free, "t2": free})
	ctx := context.Background()
	if err := repo.Insert(ctx, events.Event{ID: "taken", TenantID: "t2", Slug: "aaaaaaaa", Name: "x", Status: "open"}); err != nil {
		t.Fatal(err)
	}
	ev, err := svc.Create(ctx, client("t1"), input())
	if err != nil {
		t.Fatal(err)
	}
	if ev.Slug != "bbbbbbbb" {
		t.Errorf("slug = %q, want bbbbbbbb", ev.Slug)
	}
}

func serviceAt(repo events.Repo, at time.Time) *events.Service {
	return events.New(repo, fakeEnts{"t1": free}, func() time.Time { return at }, events.RandomSlug)
}

func TestStatusIsDerivedAtReadTime(t *testing.T) {
	ctx := context.Background()
	repo := events.NewMemoryRepo()
	in := input() // window 12-08..12-11, event 12-10, expires 12-10 + 90d
	ev, err := serviceAt(repo, now).Create(ctx, client("t1"), in)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		at   time.Time
		want events.Status
	}{
		{"before window start", day(2026, 12, 7), "draft"},
		{"inside window", day(2026, 12, 9), "open"},
		{"after window end", day(2026, 12, 12), "closed"},
		{"after expiry", ev.ExpiresAt.Add(time.Hour), "expired"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			svc := serviceAt(repo, c.at)
			got, err := svc.Get(ctx, client("t1"), ev.ID)
			if err != nil || got.Status != c.want {
				t.Errorf("Get status = %q, %v; want %q", got.Status, err, c.want)
			}
			list, err := svc.List(ctx, client("t1"))
			if err != nil || len(list) != 1 || list[0].Status != c.want {
				t.Errorf("List = %+v, %v; want status %q", list, err, c.want)
			}
		})
	}
}

func TestListIsNewestFirst(t *testing.T) {
	ctx := context.Background()
	repo := events.NewMemoryRepo()
	e := free
	e.MaxEvents = 0
	var ids []string
	for i, slug := range []string{"aaaaaaaa", "bbbbbbbb", "cccccccc"} {
		at := now.Add(time.Duration(i) * time.Hour)
		svc := events.New(repo, fakeEnts{"t1": e}, func() time.Time { return at }, seqSlugs(slug))
		ev, err := svc.Create(ctx, client("t1"), input())
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, ev.ID)
	}
	list, err := serviceAt(repo, now).List(ctx, client("t1"))
	if err != nil || len(list) != 3 {
		t.Fatalf("List = %v, %v", list, err)
	}
	for i, want := range []string{ids[2], ids[1], ids[0]} {
		if list[i].ID != want {
			t.Errorf("list[%d] = %s, want %s", i, list[i].ID, want)
		}
	}
}

func TestCreateWithoutWindowOpensSevenDaysBeforeEventAndClosesAfterPlanWindow(t *testing.T) {
	svc, _ := newService(nil, fakeEnts{"t1": free})
	in := input()
	in.EventDate = day(2027, 1, 30) // 60 days after the fixed clock
	in.WindowStart, in.WindowEnd = time.Time{}, time.Time{}
	got, err := svc.Create(context.Background(), client("t1"), in)
	if err != nil {
		t.Fatal(err)
	}
	if want := day(2027, 1, 23); !got.WindowStart.Equal(want) {
		t.Errorf("windowStart = %v, want %v", got.WindowStart, want)
	}
	if want := day(2027, 3, 1); !got.WindowEnd.Equal(want) {
		t.Errorf("windowEnd = %v, want %v", got.WindowEnd, want)
	}
}

func TestCreateWithoutWindowForSoonEventOpensNow(t *testing.T) {
	svc, _ := newService(nil, fakeEnts{"t1": free})
	in := input()
	in.EventDate = day(2026, 12, 4) // 3 days after the fixed clock
	in.WindowStart, in.WindowEnd = time.Time{}, time.Time{}
	got, err := svc.Create(context.Background(), client("t1"), in)
	if err != nil {
		t.Fatal(err)
	}
	if !got.WindowStart.Equal(now) {
		t.Errorf("windowStart = %v, want now %v", got.WindowStart, now)
	}
}

func TestCreateRejectsExplicitWindowStartMoreThanSevenDaysBeforeEvent(t *testing.T) {
	svc, _ := newService(nil, fakeEnts{"t1": free})
	in := input() // event 12-10
	in.WindowStart = day(2026, 12, 2)
	_, err := svc.Create(context.Background(), client("t1"), in)
	if apperr.CodeOf(err) != apperr.InvalidRequest {
		t.Errorf("code = %q, want invalid_request", apperr.CodeOf(err))
	}
}
