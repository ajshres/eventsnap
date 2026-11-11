// Package uploadstest holds the shared contract suite for uploads.Repo.
package uploadstest

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"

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
}
