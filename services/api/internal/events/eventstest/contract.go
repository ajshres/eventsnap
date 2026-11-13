// Package eventstest holds the shared contract suite for events.Repo.
package eventstest

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/events"
)

// Port methods asserted here beyond today's events.Repo (T-044):
//
//	InsertWithinLimit(ctx, e Event, maxActive int) error
//
// It replaces count-then-insert: EventLimitReached when the tenant already has
// maxActive active events (0 = unlimited); ErrSlugTaken on a slug clash.
type limiter interface {
	InsertWithinLimit(ctx context.Context, e events.Event, maxActive int) error
}

// Port methods asserted here beyond today's events.Repo (T-116):
//
//	AddStorageWithinCap(ctx, tenantID, id string, bytes, capBytes int64) error
//	RemoveStorage(ctx, tenantID, id string, bytes int64) error
//
// AddStorageWithinCap atomically adds bytes unless the total would pass
// capBytes (EventFull); RemoveStorage subtracts.
type capper interface {
	AddStorageWithinCap(ctx context.Context, tenantID, id string, bytes, capBytes int64) error
	RemoveStorage(ctx context.Context, tenantID, id string, bytes int64) error
}

var base = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

func ev(id, tenant, slug string) events.Event {
	return events.Event{ID: id, TenantID: tenant, Slug: slug, Name: id, Status: events.StatusOpen, CreatedAt: base}
}

// RunRepoContract runs the contract against a fresh repo per subtest.
func RunRepoContract(t *testing.T, newRepo func(t *testing.T) events.Repo) {
	ctx := context.Background()
	fresh := func(t *testing.T) (events.Repo, limiter) {
		r := newRepo(t)
		l, ok := r.(limiter)
		if !ok {
			t.Fatalf("events.Repo %T lacks InsertWithinLimit", r)
		}
		return r, l
	}

	deleteEvent := func(t *testing.T, r events.Repo, id, tenant, slug string) {
		t.Helper()
		gone, err := r.Get(ctx, tenant, id)
		if err != nil {
			t.Fatal(err)
		}
		gone.Status = events.StatusDeleted
		if err := r.Update(ctx, gone); err != nil {
			t.Fatal(err)
		}
	}

	t.Run("InsertWithinLimit stores the event and Get returns it for its tenant", func(t *testing.T) {
		r, l := fresh(t)
		if err := l.InsertWithinLimit(ctx, ev("e1", "t1", "a"), 2); err != nil {
			t.Fatal(err)
		}
		got, err := r.Get(ctx, "t1", "e1")
		if err != nil || got.Slug != "a" {
			t.Errorf("Get = %+v, %v", got, err)
		}
	})

	t.Run("InsertWithinLimit refuses past maxActive with EventLimitReached", func(t *testing.T) {
		_, l := fresh(t)
		for i := 0; i < 2; i++ {
			if err := l.InsertWithinLimit(ctx, ev(fmt.Sprint("e", i), "t1", fmt.Sprint("s", i)), 2); err != nil {
				t.Fatal(err)
			}
		}
		err := l.InsertWithinLimit(ctx, ev("e3", "t1", "s3"), 2)
		if apperr.CodeOf(err) != apperr.EventLimitReached {
			t.Errorf("err = %v, want EventLimitReached", err)
		}
	})

	t.Run("InsertWithinLimit counts per tenant", func(t *testing.T) {
		_, l := fresh(t)
		if err := l.InsertWithinLimit(ctx, ev("e1", "t1", "a"), 1); err != nil {
			t.Fatal(err)
		}
		if err := l.InsertWithinLimit(ctx, ev("e2", "t2", "b"), 1); err != nil {
			t.Errorf("other tenant refused: %v", err)
		}
	})

	t.Run("InsertWithinLimit with maxActive 0 is unlimited", func(t *testing.T) {
		_, l := fresh(t)
		for i := 0; i < 5; i++ {
			if err := l.InsertWithinLimit(ctx, ev(fmt.Sprint("e", i), "t1", fmt.Sprint("s", i)), 0); err != nil {
				t.Fatal(err)
			}
		}
	})

	t.Run("InsertWithinLimit reports a taken slug as ErrSlugTaken", func(t *testing.T) {
		_, l := fresh(t)
		if err := l.InsertWithinLimit(ctx, ev("e1", "t1", "a"), 0); err != nil {
			t.Fatal(err)
		}
		err := l.InsertWithinLimit(ctx, ev("e2", "t2", "a"), 0)
		if !errors.Is(err, events.ErrSlugTaken) {
			t.Errorf("err = %v, want ErrSlugTaken", err)
		}
	})

	t.Run("deleted events do not count toward the limit", func(t *testing.T) {
		r, l := fresh(t)
		_ = l.InsertWithinLimit(ctx, ev("e1", "t1", "a"), 1)
		deleteEvent(t, r, "e1", "t1", "a")
		if err := l.InsertWithinLimit(ctx, ev("e2", "t1", "b"), 1); err != nil {
			t.Errorf("err = %v, want nil", err)
		}
	})

	t.Run("10 concurrent InsertWithinLimit with max 2 yield exactly 2", func(t *testing.T) {
		r, l := fresh(t)
		var wg sync.WaitGroup
		var ok, limited atomic.Int32
		for i := 0; i < 10; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				err := l.InsertWithinLimit(ctx, ev(fmt.Sprint("e", i), "t1", fmt.Sprint("s", i)), 2)
				switch {
				case err == nil:
					ok.Add(1)
				case apperr.CodeOf(err) == apperr.EventLimitReached:
					limited.Add(1)
				default:
					t.Error(err)
				}
			}()
		}
		wg.Wait()
		n, _ := r.CountActive(ctx, "t1")
		if ok.Load() != 2 || limited.Load() != 8 || n != 2 {
			t.Errorf("ok=%d limited=%d stored=%d, want 2/8/2", ok.Load(), limited.Load(), n)
		}
	})

	t.Run("Get, Update and AddStorage are scoped by tenant", func(t *testing.T) {
		r, l := fresh(t)
		_ = l.InsertWithinLimit(ctx, ev("e1", "t1", "a"), 0)
		if _, err := r.Get(ctx, "t2", "e1"); apperr.CodeOf(err) != apperr.NotFound {
			t.Errorf("Get other tenant err = %v, want NotFound", err)
		}
		other, err := r.Get(ctx, "t1", "e1")
		if err != nil {
			t.Fatal(err)
		}
		other.TenantID = "t2"
		other.Name = "hijack"
		if err := r.Update(ctx, other); apperr.CodeOf(err) != apperr.NotFound {
			t.Errorf("Update other tenant err = %v, want NotFound", err)
		}
		if err := r.AddStorage(ctx, "t2", "e1", 5); apperr.CodeOf(err) != apperr.NotFound {
			t.Errorf("AddStorage other tenant err = %v, want NotFound", err)
		}
		got, _ := r.Get(ctx, "t1", "e1")
		if got.Name != "e1" || got.StorageBytes != 0 {
			t.Errorf("event changed by other tenant: %+v", got)
		}
	})

	t.Run("List returns only the tenant's events, newest first", func(t *testing.T) {
		r, l := fresh(t)
		old, newer := ev("e1", "t1", "a"), ev("e2", "t1", "b")
		newer.CreatedAt = base.Add(time.Hour)
		_ = l.InsertWithinLimit(ctx, old, 0)
		_ = l.InsertWithinLimit(ctx, newer, 0)
		_ = l.InsertWithinLimit(ctx, ev("e3", "t2", "c"), 0)
		got, err := r.List(ctx, "t1")
		if err != nil || len(got) != 2 || got[0].ID != "e2" || got[1].ID != "e1" {
			t.Errorf("List = %+v, %v", got, err)
		}
	})

	t.Run("Update on a deleted event is NotFound and the event stays deleted", func(t *testing.T) {
		r, l := fresh(t)
		_ = l.InsertWithinLimit(ctx, ev("e1", "t1", "a"), 0)
		revive, err := r.Get(ctx, "t1", "e1")
		if err != nil {
			t.Fatal(err)
		}
		deleteEvent(t, r, "e1", "t1", "a")
		before, _ := r.CountActive(ctx, "t1")
		revive.Name = "revived"
		if err := r.Update(ctx, revive); apperr.CodeOf(err) != apperr.NotFound {
			t.Errorf("Update deleted err = %v, want NotFound", err)
		}
		if _, err := r.Get(ctx, "t1", "e1"); apperr.CodeOf(err) != apperr.NotFound {
			t.Errorf("Get after Update err = %v, want NotFound", err)
		}
		if n, _ := r.CountActive(ctx, "t1"); n != before {
			t.Errorf("CountActive = %d, want %d", n, before)
		}
	})

	t.Run("a stale Update after a delete is NotFound and the limit still holds", func(t *testing.T) {
		r, l := fresh(t)
		_ = l.InsertWithinLimit(ctx, ev("e1", "t1", "a"), 1)
		stale, err := r.Get(ctx, "t1", "e1")
		if err != nil {
			t.Fatal(err)
		}
		deleteEvent(t, r, "e1", "t1", "a")
		stale.ManuallyClosed = true
		if err := r.Update(ctx, stale); apperr.CodeOf(err) != apperr.NotFound {
			t.Errorf("stale Update err = %v, want NotFound", err)
		}
		if err := l.InsertWithinLimit(ctx, ev("e2", "t1", "b"), 1); err != nil {
			t.Errorf("insert up to the limit: %v", err)
		}
		if err := l.InsertWithinLimit(ctx, ev("e3", "t1", "c"), 1); apperr.CodeOf(err) != apperr.EventLimitReached {
			t.Errorf("insert past the limit err = %v, want EventLimitReached", err)
		}
		if n, _ := r.CountActive(ctx, "t1"); n != 1 {
			t.Errorf("CountActive = %d, want 1", n)
		}
	})

	t.Run("List breaks createdAt ties by id ascending", func(t *testing.T) {
		r, l := fresh(t)
		for _, id := range []string{"b", "c", "a"} {
			_ = l.InsertWithinLimit(ctx, ev(id, "t1", "s"+id), 0)
		}
		got, err := r.List(ctx, "t1")
		if err != nil || len(got) != 3 || got[0].ID != "a" || got[1].ID != "b" || got[2].ID != "c" {
			t.Errorf("List = %+v, %v; want ids a, b, c", got, err)
		}
	})

	t.Run("BySlug finds the current slug and reports a previous slug as replaced", func(t *testing.T) {
		r, l := fresh(t)
		_ = l.InsertWithinLimit(ctx, ev("e1", "t1", "old"), 0)
		moved, err := r.Get(ctx, "t1", "e1")
		if err != nil {
			t.Fatal(err)
		}
		moved.Slug = "new"
		moved.PreviousSlugs = []string{"old"}
		if err := r.Update(ctx, moved); err != nil {
			t.Fatal(err)
		}
		cur, err := r.BySlug(ctx, "new")
		if err != nil || cur.ID != "e1" || cur.Slug != "new" {
			t.Errorf("BySlug(new) = %+v, %v", cur, err)
		}
		prev, err := r.BySlug(ctx, "old")
		if err != nil || prev.Slug == "old" || !slices.Contains(prev.PreviousSlugs, "old") {
			t.Errorf("BySlug(old) = %+v, %v; want the event with Slug != old and old in PreviousSlugs", prev, err)
		}
		if _, err := r.BySlug(ctx, "missing"); apperr.CodeOf(err) != apperr.NotFound {
			t.Errorf("BySlug(missing) err = %v, want NotFound", err)
		}
	})

	t.Run("50 concurrent AddStorage calls sum correctly", func(t *testing.T) {
		r, l := fresh(t)
		_ = l.InsertWithinLimit(ctx, ev("e1", "t1", "a"), 0)
		var wg sync.WaitGroup
		for i := 0; i < 50; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if err := r.AddStorage(ctx, "t1", "e1", 3); err != nil {
					t.Error(err)
				}
			}()
		}
		wg.Wait()
		got, _ := r.Get(ctx, "t1", "e1")
		if got.StorageBytes != 150 {
			t.Errorf("StorageBytes = %d, want 150", got.StorageBytes)
		}
	})

	freshCap := func(t *testing.T) (events.Repo, capper) {
		r, l := fresh(t)
		_ = l.InsertWithinLimit(ctx, ev("e1", "t1", "a"), 0)
		c, ok := r.(capper)
		if !ok {
			t.Fatalf("events.Repo %T lacks AddStorageWithinCap/RemoveStorage", r)
		}
		return r, c
	}

	t.Run("AddStorageWithinCap is refused past the cap with EventFull and RemoveStorage subtracts", func(t *testing.T) {
		r, c := freshCap(t)
		if err := c.AddStorageWithinCap(ctx, "t1", "e1", 60, 100); err != nil {
			t.Fatal(err)
		}
		if err := c.AddStorageWithinCap(ctx, "t1", "e1", 41, 100); apperr.CodeOf(err) != apperr.EventFull {
			t.Errorf("err = %v, want EventFull", err)
		}
		if got, _ := r.Get(ctx, "t1", "e1"); got.StorageBytes != 60 {
			t.Errorf("StorageBytes = %d, want 60", got.StorageBytes)
		}
		if err := c.AddStorageWithinCap(ctx, "t1", "e1", 40, 100); err != nil {
			t.Errorf("exactly reaching the cap: %v", err)
		}
		if err := c.RemoveStorage(ctx, "t1", "e1", 70); err != nil {
			t.Fatal(err)
		}
		if got, _ := r.Get(ctx, "t1", "e1"); got.StorageBytes != 30 {
			t.Errorf("StorageBytes = %d, want 30", got.StorageBytes)
		}
	})

	t.Run("30 concurrent AddStorageWithinCap calls of 10 bytes with cap 200 succeed exactly 20 times", func(t *testing.T) {
		r, c := freshCap(t)
		var wg sync.WaitGroup
		var ok atomic.Int32
		for i := 0; i < 30; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if c.AddStorageWithinCap(ctx, "t1", "e1", 10, 200) == nil {
					ok.Add(1)
				}
			}()
		}
		wg.Wait()
		got, _ := r.Get(ctx, "t1", "e1")
		if ok.Load() != 20 || got.StorageBytes != 200 {
			t.Errorf("succeeded %d, StorageBytes %d; want 20 and 200", ok.Load(), got.StorageBytes)
		}
	})

	t.Run("an Update built from a stale Get keeps storage added in between", func(t *testing.T) {
		r, c := freshCap(t)
		stale, err := r.Get(ctx, "t1", "e1")
		if err != nil {
			t.Fatal(err)
		}
		if err := c.AddStorageWithinCap(ctx, "t1", "e1", 1000, 5000); err != nil {
			t.Fatal(err)
		}
		stale.Name = "renamed"
		if err := r.Update(ctx, stale); err != nil {
			t.Fatal(err)
		}
		got, err := r.Get(ctx, "t1", "e1")
		if err != nil {
			t.Fatal(err)
		}
		if got.Name != "renamed" || got.StorageBytes != 1000 {
			t.Errorf("Name = %q, StorageBytes = %d; want renamed and 1000", got.Name, got.StorageBytes)
		}
	})

	t.Run("AddStorageWithinCap on a deleted event is NotFound", func(t *testing.T) {
		r, c := freshCap(t)
		deleteEvent(t, r, "e1", "t1", "a")
		if err := c.AddStorageWithinCap(ctx, "t1", "e1", 10, 5000); apperr.CodeOf(err) != apperr.NotFound {
			t.Errorf("AddStorageWithinCap on deleted err = %v, want NotFound", err)
		}
	})

	t.Run("an Update from a stale Get is ErrConflict and the stored event keeps the earlier change", func(t *testing.T) {
		r, l := fresh(t)
		if err := l.InsertWithinLimit(ctx, ev("e1", "t1", "a"), 0); err != nil {
			t.Fatal(err)
		}
		a, err := r.Get(ctx, "t1", "e1")
		if err != nil {
			t.Fatal(err)
		}
		b, err := r.Get(ctx, "t1", "e1")
		if err != nil {
			t.Fatal(err)
		}
		a.Name = "from A"
		if err := r.Update(ctx, a); err != nil {
			t.Fatal(err)
		}
		b.WelcomeMessage = "from B"
		if err := r.Update(ctx, b); !errors.Is(err, events.ErrConflict) {
			t.Errorf("stale Update err = %v, want ErrConflict", err)
		}
		got, _ := r.Get(ctx, "t1", "e1")
		if got.Name != "from A" || got.WelcomeMessage != "" {
			t.Errorf("stored Name = %q, WelcomeMessage = %q; want A's change only", got.Name, got.WelcomeMessage)
		}
	})

	t.Run("an Update built from a fresh Get after another Update succeeds", func(t *testing.T) {
		r, l := fresh(t)
		if err := l.InsertWithinLimit(ctx, ev("e1", "t1", "a"), 0); err != nil {
			t.Fatal(err)
		}
		a, _ := r.Get(ctx, "t1", "e1")
		a.Name = "from A"
		if err := r.Update(ctx, a); err != nil {
			t.Fatal(err)
		}
		again, err := r.Get(ctx, "t1", "e1")
		if err != nil {
			t.Fatal(err)
		}
		again.WelcomeMessage = "later"
		if err := r.Update(ctx, again); err != nil {
			t.Fatalf("fresh Update err = %v, want nil", err)
		}
		got, _ := r.Get(ctx, "t1", "e1")
		if got.Name != "from A" || got.WelcomeMessage != "later" {
			t.Errorf("stored = %q / %q, want both changes", got.Name, got.WelcomeMessage)
		}
	})

	t.Run("an Update that sets a slug used by another event is ErrSlugTaken", func(t *testing.T) {
		r, l := fresh(t)
		for _, e := range []events.Event{ev("e1", "t1", "a"), ev("e2", "t2", "b")} {
			if err := l.InsertWithinLimit(ctx, e, 0); err != nil {
				t.Fatal(err)
			}
		}
		e2, _ := r.Get(ctx, "t2", "e2")
		e2.Slug = "a"
		if err := r.Update(ctx, e2); !errors.Is(err, events.ErrSlugTaken) {
			t.Errorf("Update to taken slug err = %v, want ErrSlugTaken", err)
		}
		got, _ := r.Get(ctx, "t2", "e2")
		if got.Slug != "b" {
			t.Errorf("slug = %q, want b", got.Slug)
		}
	})

	t.Run("an Update whose Event has Version 0 is ErrConflict when the stored event has a version", func(t *testing.T) {
		r, l := fresh(t)
		if err := l.InsertWithinLimit(ctx, ev("e1", "t1", "a"), 0); err != nil {
			t.Fatal(err)
		}
		hand := ev("e1", "t1", "a")
		hand.Name = "hand built"
		if err := r.Update(ctx, hand); !errors.Is(err, events.ErrConflict) {
			t.Errorf("Version 0 Update err = %v, want ErrConflict", err)
		}
		got, _ := r.Get(ctx, "t1", "e1")
		if got.Name != "e1" {
			t.Errorf("Name = %q, want e1 (unchanged)", got.Name)
		}
	})

	t.Run("10 concurrent Updates from one stale read yield exactly 1 success and 9 ErrConflict", func(t *testing.T) {
		r, l := fresh(t)
		if err := l.InsertWithinLimit(ctx, ev("e1", "t1", "a"), 0); err != nil {
			t.Fatal(err)
		}
		stored, err := r.Get(ctx, "t1", "e1")
		if err != nil {
			t.Fatal(err)
		}
		var ok, conflict, other atomic.Int32
		var wg sync.WaitGroup
		for i := 0; i < 10; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				e := stored
				e.Name = fmt.Sprint("name", i)
				switch err := r.Update(ctx, e); {
				case err == nil:
					ok.Add(1)
				case errors.Is(err, events.ErrConflict):
					conflict.Add(1)
				default:
					other.Add(1)
				}
			}()
		}
		wg.Wait()
		got, _ := r.Get(ctx, "t1", "e1")
		if ok.Load() != 1 || conflict.Load() != 9 || other.Load() != 0 || got.Version != stored.Version+1 {
			t.Errorf("ok %d, conflict %d, other %d, version %d (read %d); want 1, 9, 0, read+1",
				ok.Load(), conflict.Load(), other.Load(), got.Version, stored.Version)
		}
	})
}
