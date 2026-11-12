// Package uploadstest holds the shared contract suite for uploads.Repo.
package uploadstest

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/uploads"
)

// Port methods asserted here beyond today's uploads.Repo (T-044):
//
//	MarkReady(ctx, eventID, uploadID string, size int64) (bool, error)
//	MarkDeleted(ctx, eventID, uploadID string) (bool, error)
//
// Each is a conditional transition out of pending: true only for the call that
// made the move, false (nil error) when the upload was already ready/deleted,
// NotFound when the upload does not exist for that event.
type transitions interface {
	MarkReady(ctx context.Context, eventID, uploadID string, size int64) (bool, error)
	MarkDeleted(ctx context.Context, eventID, uploadID string) (bool, error)
}

// Port method asserted here beyond today's uploads.Repo (T-116):
//
//	Claim(ctx, eventID, uploadID string, now time.Time, lease time.Duration) (bool, error)
//
// Claim atomically moves a pending upload to completing (claimedAt = now), or a
// completing one whose claimedAt+lease <= now (crashed holder). True only for
// the call that made the move; false for ready, deleted or a live lease.
type claimer interface {
	Claim(ctx context.Context, eventID, uploadID string, now time.Time, lease time.Duration) (bool, error)
}

// Port method asserted here beyond today's uploads.Repo (T-127):
//
//	ListReady(ctx, tenantID, eventID string, kind uploads.Kind, after uploads.ListCursor, limit int) ([]uploads.Upload, error)
//
// Ready uploads of the tenant's event, newest first (CreatedAt desc, then ID desc),
// strictly after the cursor (zero cursor = from the start), at most limit, filtered
// by kind when kind is not empty. Another tenant's event gives an empty list.
type lister interface {
	ListReady(ctx context.Context, tenantID, eventID string, kind uploads.Kind, after uploads.ListCursor, limit int) ([]uploads.Upload, error)
}

// RunRepoContract runs the contract against a fresh repo per subtest.
func RunRepoContract(t *testing.T, newRepo func(t *testing.T) uploads.Repo) {
	ctx := context.Background()
	pending := uploads.Upload{ID: "u1", TenantID: "t1", EventID: "e1", DeviceToken: "d1", Kind: uploads.KindPhoto, Key: "k", Status: uploads.StatusPending, DeclaredBytes: 100}
	fresh := func(t *testing.T) (uploads.Repo, transitions) {
		r := newRepo(t)
		tr, ok := r.(transitions)
		if !ok {
			t.Fatalf("uploads.Repo %T lacks MarkReady/MarkDeleted", r)
		}
		if err := r.Insert(ctx, pending); err != nil {
			t.Fatal(err)
		}
		return r, tr
	}

	t.Run("Get is scoped by event", func(t *testing.T) {
		r, _ := fresh(t)
		got, err := r.Get(ctx, "e1", "u1")
		if err != nil || got.Key != "k" || got.Status != uploads.StatusPending {
			t.Errorf("Get = %+v, %v", got, err)
		}
		if _, err := r.Get(ctx, "e2", "u1"); apperr.CodeOf(err) != apperr.NotFound {
			t.Errorf("other event err = %v, want NotFound", err)
		}
		if _, err := r.Get(ctx, "e1", "nope"); apperr.CodeOf(err) != apperr.NotFound {
			t.Errorf("unknown id err = %v, want NotFound", err)
		}
	})

	t.Run("MarkReady moves pending to ready with the size, once", func(t *testing.T) {
		r, tr := fresh(t)
		moved, err := tr.MarkReady(ctx, "e1", "u1", 42)
		if err != nil || !moved {
			t.Fatalf("first MarkReady = %v, %v; want true", moved, err)
		}
		got, _ := r.Get(ctx, "e1", "u1")
		if got.Status != uploads.StatusReady || got.SizeBytes != 42 {
			t.Errorf("stored %+v, want ready with size 42", got)
		}
		moved, err = tr.MarkReady(ctx, "e1", "u1", 99)
		if err != nil || moved {
			t.Errorf("second MarkReady = %v, %v; want false", moved, err)
		}
		got, _ = r.Get(ctx, "e1", "u1")
		if got.SizeBytes != 42 {
			t.Errorf("size overwritten: %d", got.SizeBytes)
		}
	})

	t.Run("MarkReady on an unknown upload or other event is NotFound", func(t *testing.T) {
		_, tr := fresh(t)
		if _, err := tr.MarkReady(ctx, "e2", "u1", 1); apperr.CodeOf(err) != apperr.NotFound {
			t.Errorf("other event err = %v, want NotFound", err)
		}
		if _, err := tr.MarkReady(ctx, "e1", "nope", 1); apperr.CodeOf(err) != apperr.NotFound {
			t.Errorf("unknown err = %v, want NotFound", err)
		}
	})

	t.Run("MarkDeleted moves pending to deleted, once", func(t *testing.T) {
		r, tr := fresh(t)
		moved, err := tr.MarkDeleted(ctx, "e1", "u1")
		if err != nil || !moved {
			t.Fatalf("first MarkDeleted = %v, %v; want true", moved, err)
		}
		got, _ := r.Get(ctx, "e1", "u1")
		if got.Status != uploads.StatusDeleted {
			t.Errorf("status = %q, want deleted", got.Status)
		}
		moved, err = tr.MarkDeleted(ctx, "e1", "u1")
		if err != nil || moved {
			t.Errorf("second MarkDeleted = %v, %v; want false", moved, err)
		}
	})

	t.Run("a deleted upload cannot become ready, and a ready one cannot be deleted", func(t *testing.T) {
		_, tr := fresh(t)
		_, _ = tr.MarkDeleted(ctx, "e1", "u1")
		if moved, err := tr.MarkReady(ctx, "e1", "u1", 1); err != nil || moved {
			t.Errorf("MarkReady after delete = %v, %v; want false", moved, err)
		}
		_, tr2 := fresh(t)
		_, _ = tr2.MarkReady(ctx, "e1", "u1", 1)
		if moved, err := tr2.MarkDeleted(ctx, "e1", "u1"); err != nil || moved {
			t.Errorf("MarkDeleted after ready = %v, %v; want false", moved, err)
		}
	})

	t.Run("CountReady counts only ready uploads, split by kind, with distinct devices, per tenant", func(t *testing.T) {
		r := newRepo(t)
		add := func(id, tenant, event, dev string, k uploads.Kind, st uploads.Status) {
			u := uploads.Upload{ID: id, TenantID: tenant, EventID: event, DeviceToken: dev, Kind: k, Key: id, Status: st, DeclaredBytes: 10}
			if err := r.Insert(ctx, u); err != nil {
				t.Fatal(err)
			}
		}
		add("a", "t1", "e1", "d1", uploads.KindPhoto, uploads.StatusReady)
		add("b", "t1", "e1", "d1", uploads.KindPhoto, uploads.StatusReady)
		add("c", "t1", "e1", "d2", uploads.KindPhoto, uploads.StatusReady)
		add("d", "t1", "e1", "d2", uploads.KindVideo, uploads.StatusReady)
		add("e", "t1", "e1", "d3", uploads.KindPhoto, uploads.StatusPending)
		add("f", "t1", "e1", "d4", uploads.KindVideo, uploads.StatusDeleted)
		add("g", "t1", "e2", "d5", uploads.KindPhoto, uploads.StatusReady)
		add("h", "t2", "e9", "d6", uploads.KindPhoto, uploads.StatusReady)

		check := func(tenant, event string, wp, wv, wg int) {
			t.Helper()
			p, v, g, err := r.CountReady(ctx, tenant, event)
			if err != nil || p != wp || v != wv || g != wg {
				t.Errorf("CountReady(%s,%s) = %d,%d,%d,%v; want %d,%d,%d", tenant, event, p, v, g, err, wp, wv, wg)
			}
		}
		check("t1", "e1", 3, 1, 2)
		check("t1", "e2", 1, 0, 1)
		check("t2", "e1", 0, 0, 0) // same event id, other tenant
		check("t1", "e9", 0, 0, 0) // other tenant's event
		check("t1", "nope", 0, 0, 0)
	})

	t.Run("ListReady returns ready uploads newest first with an id tiebreak, after a cursor, by kind, per tenant", func(t *testing.T) {
		r := newRepo(t)
		l, ok := r.(lister)
		if !ok {
			t.Fatalf("uploads.Repo %T lacks ListReady", r)
		}
		base := time.Date(2026, 11, 11, 12, 0, 0, 0, time.UTC)
		add := func(id, tenant, event string, k uploads.Kind, st uploads.Status, min int) {
			u := uploads.Upload{ID: id, TenantID: tenant, EventID: event, DeviceToken: "d", Kind: k, Key: id, Status: st, DeclaredBytes: 10, CreatedAt: base.Add(time.Duration(min) * time.Minute)}
			if err := r.Insert(ctx, u); err != nil {
				t.Fatal(err)
			}
		}
		add("a", "t1", "e1", uploads.KindPhoto, uploads.StatusReady, 1)
		add("b", "t1", "e1", uploads.KindVideo, uploads.StatusReady, 1) // ties with a
		add("c", "t1", "e1", uploads.KindPhoto, uploads.StatusReady, 2)
		add("d", "t1", "e1", uploads.KindPhoto, uploads.StatusPending, 3)
		add("e", "t1", "e1", uploads.KindPhoto, uploads.StatusDeleted, 4)
		add("f", "t1", "e2", uploads.KindPhoto, uploads.StatusReady, 5)
		add("g", "t2", "e1", uploads.KindPhoto, uploads.StatusReady, 6)

		ids := func(us []uploads.Upload) string {
			s := ""
			for i, u := range us {
				if i > 0 {
					s += ","
				}
				s += u.ID
			}
			return s
		}
		check := func(name, tenant, event string, kind uploads.Kind, after uploads.ListCursor, limit int, want string) {
			t.Helper()
			got, err := l.ListReady(ctx, tenant, event, kind, after, limit)
			if err != nil || ids(got) != want {
				t.Errorf("%s: ListReady = %q, %v; want %q", name, ids(got), err, want)
			}
		}
		check("all", "t1", "e1", "", uploads.ListCursor{}, 10, "c,b,a")
		check("limit", "t1", "e1", "", uploads.ListCursor{}, 2, "c,b")
		check("after c", "t1", "e1", "", uploads.ListCursor{CreatedAt: base.Add(2 * time.Minute), ID: "c"}, 10, "b,a")
		check("after tie b", "t1", "e1", "", uploads.ListCursor{CreatedAt: base.Add(time.Minute), ID: "b"}, 10, "a")
		check("photos", "t1", "e1", uploads.KindPhoto, uploads.ListCursor{}, 10, "c,a")
		check("videos", "t1", "e1", uploads.KindVideo, uploads.ListCursor{}, 10, "b")
		check("other tenant", "t2", "e1", "", uploads.ListCursor{}, 10, "g")
		check("wrong tenant for event", "t3", "e2", "", uploads.ListCursor{}, 10, "")
	})

	t.Run("10 concurrent MarkReady calls: exactly one true", func(t *testing.T) {
		_, tr := fresh(t)
		var wg sync.WaitGroup
		var trues atomic.Int32
		for i := 0; i < 10; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				moved, err := tr.MarkReady(ctx, "e1", "u1", 7)
				if err != nil {
					t.Error(err)
				}
				if moved {
					trues.Add(1)
				}
			}()
		}
		wg.Wait()
		if trues.Load() != 1 {
			t.Errorf("%d calls returned true, want 1", trues.Load())
		}
	})

	t.Run("10 concurrent MarkDeleted calls: exactly one true", func(t *testing.T) {
		_, tr := fresh(t)
		var wg sync.WaitGroup
		var trues atomic.Int32
		for i := 0; i < 10; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				moved, err := tr.MarkDeleted(ctx, "e1", "u1")
				if err != nil {
					t.Error(err)
				}
				if moved {
					trues.Add(1)
				}
			}()
		}
		wg.Wait()
		if trues.Load() != 1 {
			t.Errorf("%d calls returned true, want 1", trues.Load())
		}
	})

	claim := func(t *testing.T) (uploads.Repo, transitions, claimer) {
		r, tr := fresh(t)
		c, ok := r.(claimer)
		if !ok {
			t.Fatalf("uploads.Repo %T lacks Claim", r)
		}
		return r, tr, c
	}
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	lease := 2 * time.Minute

	t.Run("Claim moves a pending upload to completing", func(t *testing.T) {
		r, _, c := claim(t)
		ok, err := c.Claim(ctx, "e1", "u1", now, lease)
		if err != nil || !ok {
			t.Fatalf("Claim = %v, %v; want true", ok, err)
		}
		if got, _ := r.Get(ctx, "e1", "u1"); got.Status != uploads.StatusCompleting {
			t.Errorf("status = %q, want completing", got.Status)
		}
	})

	t.Run("20 concurrent Claims give exactly one true", func(t *testing.T) {
		_, _, c := claim(t)
		var wg sync.WaitGroup
		var won atomic.Int32
		for i := 0; i < 20; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if ok, err := c.Claim(ctx, "e1", "u1", now, lease); err != nil {
					t.Error(err)
				} else if ok {
					won.Add(1)
				}
			}()
		}
		wg.Wait()
		if won.Load() != 1 {
			t.Errorf("%d Claims won, want 1", won.Load())
		}
	})

	t.Run("Claim within the lease gives false and after the lease gives true", func(t *testing.T) {
		_, _, c := claim(t)
		_, _ = c.Claim(ctx, "e1", "u1", now, lease)
		if ok, err := c.Claim(ctx, "e1", "u1", now.Add(lease-time.Second), lease); err != nil || ok {
			t.Errorf("within lease = %v, %v; want false", ok, err)
		}
		if ok, err := c.Claim(ctx, "e1", "u1", now.Add(lease), lease); err != nil || !ok {
			t.Errorf("after lease = %v, %v; want true", ok, err)
		}
	})

	t.Run("Claim of a ready or deleted upload gives false", func(t *testing.T) {
		_, tr, c := claim(t)
		_, _ = tr.MarkReady(ctx, "e1", "u1", 1)
		if ok, err := c.Claim(ctx, "e1", "u1", now, lease); err != nil || ok {
			t.Errorf("ready = %v, %v; want false", ok, err)
		}
		_, tr2, c2 := claim(t)
		_, _ = tr2.MarkDeleted(ctx, "e1", "u1")
		if ok, err := c2.Claim(ctx, "e1", "u1", now, lease); err != nil || ok {
			t.Errorf("deleted = %v, %v; want false", ok, err)
		}
	})

	t.Run("MarkReady and MarkDeleted work from completing", func(t *testing.T) {
		r, tr, c := claim(t)
		_, _ = c.Claim(ctx, "e1", "u1", now, lease)
		if moved, err := tr.MarkReady(ctx, "e1", "u1", 7); err != nil || !moved {
			t.Fatalf("MarkReady = %v, %v; want true", moved, err)
		}
		if got, _ := r.Get(ctx, "e1", "u1"); got.Status != uploads.StatusReady || got.SizeBytes != 7 {
			t.Errorf("stored %+v, want ready size 7", got)
		}
		r2, tr2, c2 := claim(t)
		_, _ = c2.Claim(ctx, "e1", "u1", now, lease)
		if moved, err := tr2.MarkDeleted(ctx, "e1", "u1"); err != nil || !moved {
			t.Fatalf("MarkDeleted = %v, %v; want true", moved, err)
		}
		if got, _ := r2.Get(ctx, "e1", "u1"); got.Status != uploads.StatusDeleted {
			t.Errorf("status = %q, want deleted", got.Status)
		}
	})

	unclaimer := func(t *testing.T) (uploads.Repo, transitions, claimer, interface {
		Unclaim(ctx context.Context, eventID, uploadID string, claimedAt time.Time) (bool, error)
	}) {
		r, tr, c := claim(t)
		u, ok := r.(interface {
			Unclaim(ctx context.Context, eventID, uploadID string, claimedAt time.Time) (bool, error)
		})
		if !ok {
			t.Fatalf("uploads.Repo %T lacks Unclaim", r)
		}
		return r, tr, c, u
	}

	t.Run("Unclaim with the matching claimedAt makes the upload pending again", func(t *testing.T) {
		r, _, c, u := unclaimer(t)
		_, _ = c.Claim(ctx, "e1", "u1", now, lease)
		if ok, err := u.Unclaim(ctx, "e1", "u1", now); err != nil || !ok {
			t.Fatalf("Unclaim = %v, %v; want true", ok, err)
		}
		if got, _ := r.Get(ctx, "e1", "u1"); got.Status != uploads.StatusPending {
			t.Errorf("status = %q, want pending", got.Status)
		}
		if ok, err := c.Claim(ctx, "e1", "u1", now, lease); err != nil || !ok {
			t.Errorf("Claim after Unclaim = %v, %v; want true", ok, err)
		}
	})

	t.Run("Unclaim with a stale claimedAt gives false and changes nothing", func(t *testing.T) {
		r, _, c, u := unclaimer(t)
		_, _ = c.Claim(ctx, "e1", "u1", now, lease)
		later := now.Add(lease)
		if ok, _ := c.Claim(ctx, "e1", "u1", later, lease); !ok {
			t.Fatal("takeover Claim failed")
		}
		if ok, err := u.Unclaim(ctx, "e1", "u1", now); err != nil || ok {
			t.Errorf("stale Unclaim = %v, %v; want false", ok, err)
		}
		got, _ := r.Get(ctx, "e1", "u1")
		if got.Status != uploads.StatusCompleting || !got.ClaimedAt.Equal(later) {
			t.Errorf("stored %q claimedAt %v, want completing at %v", got.Status, got.ClaimedAt, later)
		}
	})

	t.Run("Unclaim of a ready upload gives false", func(t *testing.T) {
		r, tr, c, u := unclaimer(t)
		_, _ = c.Claim(ctx, "e1", "u1", now, lease)
		_, _ = tr.MarkReady(ctx, "e1", "u1", 5)
		if ok, err := u.Unclaim(ctx, "e1", "u1", now); err != nil || ok {
			t.Errorf("Unclaim of ready = %v, %v; want false", ok, err)
		}
		if got, _ := r.Get(ctx, "e1", "u1"); got.Status != uploads.StatusReady {
			t.Errorf("status = %q, want ready", got.Status)
		}
	})
}
