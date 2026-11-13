package events_test

import (
	"context"
	"regexp"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/events"
)

// Helpers (now, free, client, input, day, newService, serviceAt, uniqueSlugs)
// come from events_test.go in the same package.

func strp(s string) *string { return &s }

func createOne(t *testing.T, svc *events.Service, tenant string) events.Event {
	t.Helper()
	ev, err := svc.Create(context.Background(), client(tenant), input())
	if err != nil {
		t.Fatal(err)
	}
	return ev
}

func TestUpdateChangesNameAndWelcomeKeepsOtherFields(t *testing.T) {
	ctx := context.Background()
	svc, repo := newService(nil, fakeEnts{"t1": free})
	ev := createOne(t, svc, "t1")

	got, err := svc.Update(ctx, client("t1"), ev.ID, events.Patch{Name: strp("Renamed"), WelcomeMessage: strp("Hello all")})
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Renamed" || got.WelcomeMessage != "Hello all" {
		t.Errorf("name/welcome = %q/%q", got.Name, got.WelcomeMessage)
	}
	if got.Type != ev.Type || got.AccentColor != ev.AccentColor || !got.EventDate.Equal(ev.EventDate) ||
		!got.WindowStart.Equal(ev.WindowStart) || !got.WindowEnd.Equal(ev.WindowEnd) || got.Slug != ev.Slug {
		t.Errorf("other fields changed: %+v vs %+v", got, ev)
	}
	stored, _ := repo.Get(ctx, "t1", ev.ID)
	if stored.Name != "Renamed" {
		t.Errorf("stored name = %q", stored.Name)
	}

	_, err = svc.Update(ctx, client("t1"), ev.ID, events.Patch{WelcomeMessage: strp(strings.Repeat("न", 281))})
	if apperr.CodeOf(err) != apperr.InvalidRequest {
		t.Errorf("code = %q, want invalid_request", apperr.CodeOf(err))
	}
	stored, _ = repo.Get(ctx, "t1", ev.ID)
	if stored.WelcomeMessage != "Hello all" {
		t.Errorf("invalid update was stored: %q", stored.WelcomeMessage)
	}
}

func TestUpdateRecomputesExpiryAndManagesPin(t *testing.T) {
	ctx := context.Background()
	svc, _ := newService(nil, fakeEnts{"t1": free})
	ev := createOne(t, svc, "t1")

	newDate := day(2026, 12, 12)
	got, err := svc.Update(ctx, client("t1"), ev.ID, events.Patch{
		EventDate: &newDate, WindowEnd: ptr(day(2026, 12, 13)), Pin: strp("4321"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := newDate.AddDate(0, 0, 90); !got.ExpiresAt.Equal(want) {
		t.Errorf("ExpiresAt = %v, want %v", got.ExpiresAt, want)
	}
	if !got.PinSet() || got.PinHash == "4321" || bcrypt.CompareHashAndPassword([]byte(got.PinHash), []byte("4321")) != nil {
		t.Errorf("PIN not stored as bcrypt hash: %q", got.PinHash)
	}

	got, err = svc.Update(ctx, client("t1"), ev.ID, events.Patch{ClearPin: true})
	if err != nil {
		t.Fatal(err)
	}
	if got.PinSet() {
		t.Error("PinSet true after ClearPin")
	}
}

func ptr[T any](v T) *T { return &v }

func TestLifecycleOnOtherTenantsEventIsNotFound(t *testing.T) {
	ctx := context.Background()
	svc, _ := newService(uniqueSlugs(), fakeEnts{"t1": free, "t2": free})
	ev := createOne(t, svc, "t1")
	other := client("t2")

	ops := map[string]func() error{
		"Update":         func() error { _, err := svc.Update(ctx, other, ev.ID, events.Patch{Name: strp("x")}); return err },
		"Delete":         func() error { return svc.Delete(ctx, other, ev.ID) },
		"Close":          func() error { _, err := svc.Close(ctx, other, ev.ID); return err },
		"Reopen":         func() error { _, err := svc.Reopen(ctx, other, ev.ID); return err },
		"RegenerateLink": func() error { _, err := svc.RegenerateLink(ctx, other, ev.ID); return err },
	}
	for name, op := range ops {
		t.Run(name, func(t *testing.T) {
			if code := apperr.CodeOf(op()); code != apperr.NotFound {
				t.Errorf("code = %q, want not_found", code)
			}
		})
	}
}

func TestDeleteHidesEventAndFreesSlot(t *testing.T) {
	ctx := context.Background()
	svc, _ := newService(uniqueSlugs(), fakeEnts{"t1": free})
	a := createOne(t, svc, "t1")
	createOne(t, svc, "t1")
	if _, err := svc.Create(ctx, client("t1"), input()); apperr.CodeOf(err) != apperr.EventLimitReached {
		t.Fatalf("precondition: want event_limit_reached, got %v", err)
	}

	if err := svc.Delete(ctx, client("t1"), a.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Get(ctx, client("t1"), a.ID); apperr.CodeOf(err) != apperr.NotFound {
		t.Errorf("Get after delete code = %q, want not_found", apperr.CodeOf(err))
	}
	if _, err := svc.RegenerateLink(ctx, client("t1"), a.ID); apperr.CodeOf(err) != apperr.NotFound {
		t.Errorf("RegenerateLink after delete code = %q, want not_found", apperr.CodeOf(err))
	}
	if n, err := svc.CountActive(ctx, "t1"); err != nil || n != 1 {
		t.Errorf("CountActive = %d, %v; want 1", n, err)
	}
	if _, err := svc.Create(ctx, client("t1"), input()); err != nil {
		t.Errorf("create after delete (BR-9): %v", err)
	}
}

func TestCloseAndReopenChangeStatus(t *testing.T) {
	ctx := context.Background()
	repo := events.NewMemoryRepo()
	at := day(2026, 12, 9) // inside window
	svc := serviceAt(repo, at)
	ev := createOne(t, svc, "t1")

	closed, err := svc.Close(ctx, client("t1"), ev.ID)
	if err != nil || closed.Status != "closed" {
		t.Fatalf("Close = %q, %v; want closed", closed.Status, err)
	}
	got, err := svc.Get(ctx, client("t1"), ev.ID)
	if err != nil || got.Status != "closed" {
		t.Errorf("Get after Close = %q, %v; want closed", got.Status, err)
	}
	reopened, err := svc.Reopen(ctx, client("t1"), ev.ID)
	if err != nil || reopened.Status != "open" {
		t.Errorf("Reopen = %q, %v; want open", reopened.Status, err)
	}
	got, _ = svc.Get(ctx, client("t1"), ev.ID)
	if got.Status != "open" {
		t.Errorf("Get after Reopen = %q, want open", got.Status)
	}
}

func TestReopenRefusedAfterWindowEndOrExpiry(t *testing.T) {
	ctx := context.Background()
	repo := events.NewMemoryRepo()
	ev := createOne(t, serviceAt(repo, now), "t1")
	if _, err := serviceAt(repo, now).Close(ctx, client("t1"), ev.ID); err != nil {
		t.Fatal(err)
	}

	_, err := serviceAt(repo, day(2026, 12, 12)).Reopen(ctx, client("t1"), ev.ID)
	if apperr.CodeOf(err) != apperr.WindowClosed {
		t.Errorf("after WindowEnd code = %q, want window_closed", apperr.CodeOf(err))
	}
	_, err = serviceAt(repo, ev.ExpiresAt.Add(time.Hour)).Reopen(ctx, client("t1"), ev.ID)
	if apperr.CodeOf(err) != apperr.EventExpired {
		t.Errorf("after ExpiresAt code = %q, want event_expired", apperr.CodeOf(err))
	}
}

func TestRegenerateLinkKeepsOldSlugResolvable(t *testing.T) {
	ctx := context.Background()
	svc, repo := newService(nil, fakeEnts{"t1": free})
	ev := createOne(t, svc, "t1")

	got, err := svc.RegenerateLink(ctx, client("t1"), ev.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^[a-z2-7]{8,}$`).MatchString(got.Slug) || got.Slug == ev.Slug {
		t.Errorf("new slug %q (old %q)", got.Slug, ev.Slug)
	}
	if old, err := repo.BySlug(ctx, ev.Slug); err != nil || old.ID != ev.ID {
		t.Errorf("BySlug(old) = %v, %v; want the event", old.ID, err)
	}
	if cur, err := repo.BySlug(ctx, got.Slug); err != nil || cur.ID != ev.ID {
		t.Errorf("BySlug(new) = %v, %v; want the event", cur.ID, err)
	}
}

func TestUpdateEventDateLaterWithStaleWindowStartIsRejected(t *testing.T) {
	ctx := context.Background()
	svc, repo := newService(nil, fakeEnts{"t1": free})
	ev := createOne(t, svc, "t1") // event 12-10, windowStart 12-08

	later := ev.EventDate.AddDate(0, 0, 30)
	_, err := svc.Update(ctx, client("t1"), ev.ID, events.Patch{EventDate: &later, WindowEnd: ptr(later.AddDate(0, 0, 1))})
	if apperr.CodeOf(err) != apperr.InvalidRequest {
		t.Errorf("code = %q, want invalid_request", apperr.CodeOf(err))
	}
	stored, _ := repo.Get(ctx, "t1", ev.ID)
	if !stored.EventDate.Equal(ev.EventDate) {
		t.Errorf("rejected update was stored: %v", stored.EventDate)
	}
}

// conflictOnce wraps a Repo: before the first Update it lets a manual close
// land (as a concurrent request would), so that Update is stale.
type conflictOnce struct {
	events.Repo
	closeFirst func()
	done       bool
}

func (c *conflictOnce) Update(ctx context.Context, e events.Event) error {
	if !c.done {
		c.done = true
		c.closeFirst()
	}
	return c.Repo.Update(ctx, e)
}

func TestStaleRenameRetriesAndCannotReopenAClosedEvent(t *testing.T) {
	ctx := context.Background()
	mem := events.NewMemoryRepo()
	wrap := &conflictOnce{Repo: mem}
	svc := events.New(wrap, fakeEnts{"t1": free}, func() time.Time { return now }, events.RandomSlug)
	ev := createOne(t, svc, "t1")
	wrap.closeFirst = func() {
		if _, err := svc.Close(ctx, client("t1"), ev.ID); err != nil {
			t.Fatal(err)
		}
	}

	// The rename's first Update is stale (a close landed after its Get): the
	// repo reports a conflict and the Service retries once from a fresh Get.
	got, err := svc.Update(ctx, client("t1"), ev.ID, events.Patch{Name: strp("Renamed")})
	if err != nil {
		t.Fatalf("rename err = %v, want nil after one retry", err)
	}
	if got.Name != "Renamed" || got.Status != events.StatusClosed {
		t.Errorf("returned name/status = %q/%q, want Renamed/closed", got.Name, got.Status)
	}
	stored, _ := svc.Get(ctx, client("t1"), ev.ID)
	if stored.Name != "Renamed" || stored.Status != events.StatusClosed || !stored.ManuallyClosed {
		t.Errorf("stored = %q status %q closed=%v, want renamed and still closed", stored.Name, stored.Status, stored.ManuallyClosed)
	}
}
