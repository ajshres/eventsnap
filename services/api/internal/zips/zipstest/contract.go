// Package zipstest holds the shared contract suite for zips.Repo.
package zipstest

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/zips"
)

// RunRepoContract asserts the zips.Repo port:
//
//	Insert(ctx, j Job) (Job, bool, error)  // stores a pending job unless the event already has an active one; then returns that one and false
//	Get(ctx, tenantID, eventID, jobID string) (Job, error)  // NotFound for another tenant, event or unknown id
//	ActiveFor(ctx, eventID string) (Job, bool, error)  // the pending or running job
//	Transition(ctx, eventID, jobID string, from, to Status, expireAt time.Time) (bool, error)  // conditional; true only for the call that made the move
//	ClaimNotify(ctx, eventID, jobID string) (bool, error)  // sets notifiedAt once; true only for the first caller; NotFound for an unknown job
func RunRepoContract(t *testing.T, newRepo func(*testing.T) zips.Repo) {
	ctx := context.Background()
	at := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	job := func(id, tenant, event string) zips.Job {
		return zips.Job{ID: id, TenantID: tenant, EventID: event, Status: zips.StatusPending, FileCount: 3, TotalBytes: 300, CreatedAt: at}
	}

	t.Run("insert then get is tenant and event scoped", func(t *testing.T) {
		r := newRepo(t)
		got, created, err := r.Insert(ctx, job("j1", "t1", "e1"))
		if err != nil || !created || got.ID != "j1" {
			t.Fatalf("Insert = %+v, %v, %v", got, created, err)
		}
		g, err := r.Get(ctx, "t1", "e1", "j1")
		if err != nil || g.ID != "j1" || g.FileCount != 3 || g.TotalBytes != 300 || g.Status != zips.StatusPending || !g.CreatedAt.Equal(at) {
			t.Fatalf("Get = %+v, %v", g, err)
		}
		for _, c := range []struct{ tenant, event, id string }{{"t2", "e1", "j1"}, {"t1", "e2", "j1"}, {"t1", "e1", "nope"}} {
			if _, err := r.Get(ctx, c.tenant, c.event, c.id); apperr.CodeOf(err) != apperr.NotFound {
				t.Errorf("Get(%v) err = %v, want NotFound", c, err)
			}
		}
	})

	t.Run("get by id finds the job without the tenant", func(t *testing.T) {
		r := newRepo(t)
		r.Insert(ctx, job("j1", "t1", "e1"))
		g, err := r.GetByID(ctx, "j1")
		if err != nil || g.ID != "j1" || g.TenantID != "t1" || g.EventID != "e1" {
			t.Fatalf("GetByID = %+v, %v", g, err)
		}
		if _, err := r.GetByID(ctx, "nope"); apperr.CodeOf(err) != apperr.NotFound {
			t.Fatalf("GetByID unknown err = %v, want NotFound", err)
		}
	})

	t.Run("active for returns the pending or running job only", func(t *testing.T) {
		r := newRepo(t)
		if _, ok, err := r.ActiveFor(ctx, "e1"); err != nil || ok {
			t.Fatalf("ActiveFor empty = %v, %v", ok, err)
		}
		r.Insert(ctx, job("j1", "t1", "e1"))
		if j, ok, _ := r.ActiveFor(ctx, "e1"); !ok || j.ID != "j1" {
			t.Fatalf("ActiveFor pending = %+v, %v", j, ok)
		}
		r.Transition(ctx, "e1", "j1", zips.StatusPending, zips.StatusRunning, time.Time{})
		if j, ok, _ := r.ActiveFor(ctx, "e1"); !ok || j.ID != "j1" || j.Status != zips.StatusRunning {
			t.Fatalf("ActiveFor running = %+v, %v", j, ok)
		}
		if _, ok, _ := r.ActiveFor(ctx, "e2"); ok {
			t.Fatal("ActiveFor leaked another event's job")
		}
		r.Transition(ctx, "e1", "j1", zips.StatusRunning, zips.StatusReady, time.Time{})
		if _, ok, _ := r.ActiveFor(ctx, "e1"); ok {
			t.Fatal("ready job is still active")
		}
	})

	t.Run("transition is conditional", func(t *testing.T) {
		r := newRepo(t)
		r.Insert(ctx, job("j1", "t1", "e1"))
		steps := []struct {
			from, to zips.Status
			want     bool
		}{
			{zips.StatusRunning, zips.StatusReady, false}, // not running yet
			{zips.StatusPending, zips.StatusRunning, true},
			{zips.StatusPending, zips.StatusRunning, false}, // already moved
			{zips.StatusRunning, zips.StatusReady, true},
			{zips.StatusRunning, zips.StatusFailed, false}, // already finished
		}
		for i, s := range steps {
			got, err := r.Transition(ctx, "e1", "j1", s.from, s.to, time.Time{})
			if err != nil || got != s.want {
				t.Fatalf("step %d: Transition(%s->%s) = %v, %v, want %v", i, s.from, s.to, got, err, s.want)
			}
		}
		if g, _ := r.Get(ctx, "t1", "e1", "j1"); g.Status != zips.StatusReady {
			t.Fatalf("status = %s, want ready", g.Status)
		}
		r.Insert(ctx, job("j2", "t1", "e1"))
		r.Transition(ctx, "e1", "j2", zips.StatusPending, zips.StatusRunning, time.Time{})
		if ok, _ := r.Transition(ctx, "e1", "j2", zips.StatusRunning, zips.StatusFailed, time.Time{}); !ok {
			t.Fatal("running -> failed refused")
		}
		if _, err := r.Transition(ctx, "e1", "unknown", zips.StatusPending, zips.StatusRunning, time.Time{}); apperr.CodeOf(err) != apperr.NotFound {
			t.Fatalf("unknown job err = %v, want NotFound", err)
		}
	})

	t.Run("transition stores expireAt when given and leaves it alone when zero", func(t *testing.T) {
		r := newRepo(t)
		r.Insert(ctx, job("j1", "t1", "e1"))
		if ok, _ := r.Transition(ctx, "e1", "j1", zips.StatusPending, zips.StatusRunning, time.Time{}); !ok {
			t.Fatal("pending -> running refused")
		}
		if g, _ := r.Get(ctx, "t1", "e1", "j1"); !g.ExpireAt.IsZero() {
			t.Fatalf("ExpireAt after zero expireAt = %v, want zero", g.ExpireAt)
		}
		want := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)
		if ok, _ := r.Transition(ctx, "e1", "j1", zips.StatusRunning, zips.StatusReady, want); !ok {
			t.Fatal("running -> ready refused")
		}
		if g, _ := r.Get(ctx, "t1", "e1", "j1"); !g.ExpireAt.Equal(want) {
			t.Fatalf("ExpireAt = %v, want %v", g.ExpireAt, want)
		}
	})

	t.Run("transition replaces a stored expireAt with any non-zero value", func(t *testing.T) {
		r := newRepo(t)
		stored := time.Date(2026, 12, 10, 9, 15, 0, 0, time.UTC).Add(24 * time.Hour)
		j := job("j1", "t1", "e1")
		j.ExpireAt = stored
		r.Insert(ctx, j)
		if ok, _ := r.Transition(ctx, "e1", "j1", zips.StatusPending, zips.StatusRunning, time.Time{}); !ok {
			t.Fatal("pending -> running refused")
		}
		earlier := stored.Add(-time.Hour)
		if ok, _ := r.Transition(ctx, "e1", "j1", zips.StatusRunning, zips.StatusFailed, earlier); !ok {
			t.Fatal("running -> failed refused")
		}
		if g, _ := r.Get(ctx, "t1", "e1", "j1"); !g.ExpireAt.Equal(earlier) {
			t.Fatalf("ExpireAt after an earlier value = %v, want %v (replaced)", g.ExpireAt, earlier)
		}
		r.Insert(ctx, func() zips.Job { x := job("j2", "t1", "e1"); x.ExpireAt = stored; return x }())
		r.Transition(ctx, "e1", "j2", zips.StatusPending, zips.StatusRunning, time.Time{})
		later := stored.Add(2 * time.Hour)
		if ok, _ := r.Transition(ctx, "e1", "j2", zips.StatusRunning, zips.StatusReady, later); !ok {
			t.Fatal("running -> ready refused")
		}
		if g, _ := r.Get(ctx, "t1", "e1", "j2"); !g.ExpireAt.Equal(later) {
			t.Fatalf("ExpireAt after a later value = %v, want %v", g.ExpireAt, later)
		}
	})

	t.Run("one active job per event", func(t *testing.T) {
		r := newRepo(t)
		r.Insert(ctx, job("j1", "t1", "e1"))
		got, created, err := r.Insert(ctx, job("j2", "t1", "e1"))
		if err != nil || created || got.ID != "j1" {
			t.Fatalf("second Insert = %+v, %v, %v; want j1, false", got, created, err)
		}
		if _, _, err := r.Insert(ctx, job("j3", "t1", "e2")); err != nil {
			t.Fatal(err)
		}
		if _, err := r.Get(ctx, "t1", "e1", "j2"); apperr.CodeOf(err) != apperr.NotFound {
			t.Fatal("rejected job was stored")
		}
		r.Transition(ctx, "e1", "j1", zips.StatusPending, zips.StatusRunning, time.Time{})
		r.Transition(ctx, "e1", "j1", zips.StatusRunning, zips.StatusFailed, time.Time{})
		if _, created, _ := r.Insert(ctx, job("j4", "t1", "e1")); !created {
			t.Fatal("Insert after the job finished was refused")
		}
	})

	t.Run("a failed job does not block a new active one", func(t *testing.T) {
		r := newRepo(t)
		r.Insert(ctx, job("j1", "t1", "e1"))
		if ok, _ := r.Transition(ctx, "e1", "j1", zips.StatusPending, zips.StatusFailed, time.Time{}); !ok {
			t.Fatal("pending -> failed refused")
		}
		got, created, err := r.Insert(ctx, job("j2", "t1", "e1"))
		if err != nil || !created || got.ID != "j2" {
			t.Fatalf("Insert after failed = %+v, %v, %v; want j2, true", got, created, err)
		}
		if j, ok, _ := r.ActiveFor(ctx, "e1"); !ok || j.ID != "j2" {
			t.Fatalf("ActiveFor = %+v, %v; want j2", j, ok)
		}
	})

	t.Run("concurrent inserts leave one active job", func(t *testing.T) {
		r := newRepo(t)
		var wg sync.WaitGroup
		var created atomic.Int32
		for i := 0; i < 20; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				id := string(rune('a' + i))
				if _, ok, err := r.Insert(ctx, job(id, "t1", "e1")); err == nil && ok {
					created.Add(1)
				}
			}(i)
		}
		wg.Wait()
		if created.Load() != 1 {
			t.Fatalf("%d inserts created a job, want 1", created.Load())
		}
	})

	t.Run("claim notify is true only for the first caller", func(t *testing.T) {
		r := newRepo(t)
		r.Insert(ctx, job("j1", "t1", "e1"))
		if ok, err := r.ClaimNotify(ctx, "e1", "j1"); err != nil || !ok {
			t.Fatalf("first ClaimNotify = %v, %v, want true", ok, err)
		}
		if ok, err := r.ClaimNotify(ctx, "e1", "j1"); err != nil || ok {
			t.Fatalf("second ClaimNotify = %v, %v, want false", ok, err)
		}
	})

	t.Run("claim notify on an unknown job is NotFound", func(t *testing.T) {
		r := newRepo(t)
		if _, err := r.ClaimNotify(ctx, "e1", "nope"); apperr.CodeOf(err) != apperr.NotFound {
			t.Fatalf("ClaimNotify unknown err = %v, want NotFound", err)
		}
	})

	sel := func(id, event, key string) zips.Job {
		j := job(id, "t1", event)
		j.SelectionKey = key
		if key != "" {
			j.UploadIDs = []string{"u-" + key}
		}
		return j
	}
	finish := func(r zips.Repo, event, id string) {
		r.Transition(ctx, event, id, zips.StatusPending, zips.StatusFailed, time.Time{})
	}
	staleBefore := at.Add(-15 * time.Minute)

	t.Run("active for selection matches the event and the selection key only", func(t *testing.T) {
		r := newRepo(t)
		r.Insert(ctx, sel("whole", "e1", ""))
		r.Insert(ctx, sel("picked", "e1", "k1"))
		if j, ok, err := r.ActiveForSelection(ctx, "e1", ""); err != nil || !ok || j.ID != "whole" {
			t.Fatalf("empty key = %+v, %v, %v; want whole", j, ok, err)
		}
		if j, ok, err := r.ActiveForSelection(ctx, "e1", "k1"); err != nil || !ok || j.ID != "picked" {
			t.Fatalf("k1 = %+v, %v, %v; want picked", j, ok, err)
		}
		if _, ok, _ := r.ActiveForSelection(ctx, "e1", "k2"); ok {
			t.Fatal("another selection matched")
		}
		if _, ok, _ := r.ActiveForSelection(ctx, "e2", "k1"); ok {
			t.Fatal("another event matched")
		}
		if _, ok, _ := r.ActiveForSelection(ctx, "e2", ""); ok {
			t.Fatal("another event matched the whole-event key")
		}
		finish(r, "e1", "picked")
		if _, ok, _ := r.ActiveForSelection(ctx, "e1", "k1"); ok {
			t.Fatal("a finished job matched")
		}
		r.Transition(ctx, "e1", "whole", zips.StatusPending, zips.StatusRunning, time.Time{})
		if j, ok, _ := r.ActiveForSelection(ctx, "e1", ""); !ok || j.ID != "whole" {
			t.Fatalf("running whole = %+v, %v", j, ok)
		}
		r.Transition(ctx, "e1", "whole", zips.StatusRunning, zips.StatusReady, time.Time{})
		if _, ok, _ := r.ActiveForSelection(ctx, "e1", ""); ok {
			t.Fatal("a ready job matched")
		}
	})

	t.Run("list active returns the pending and running jobs of that event only", func(t *testing.T) {
		r := newRepo(t)
		if l, err := r.ListActive(ctx, "e1"); err != nil || len(l) != 0 {
			t.Fatalf("empty ListActive = %v, %v", l, err)
		}
		r.Insert(ctx, sel("a", "e1", "ka"))
		r.Insert(ctx, sel("b", "e1", "kb"))
		r.Insert(ctx, sel("c", "e1", "kc"))
		r.Insert(ctx, sel("d", "e1", "kd"))
		r.Insert(ctx, sel("x", "e2", "kx"))
		r.Transition(ctx, "e1", "b", zips.StatusPending, zips.StatusRunning, time.Time{})
		r.Transition(ctx, "e1", "c", zips.StatusPending, zips.StatusRunning, time.Time{})
		r.Transition(ctx, "e1", "c", zips.StatusRunning, zips.StatusReady, time.Time{})
		finish(r, "e1", "d")
		l, err := r.ListActive(ctx, "e1")
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]bool{}
		for _, j := range l {
			got[j.ID] = true
		}
		if len(l) != 2 || !got["a"] || !got["b"] {
			t.Fatalf("ListActive = %+v, want a and b only", l)
		}
	})

	t.Run("insert within cap returns the active job of the same selection without inserting", func(t *testing.T) {
		r := newRepo(t)
		r.InsertWithinCap(ctx, sel("j1", "e1", "k1"), 3, staleBefore)
		got, created, err := r.InsertWithinCap(ctx, sel("j2", "e1", "k1"), 3, staleBefore)
		if err != nil || created || got.ID != "j1" {
			t.Fatalf("same selection = %+v, %v, %v; want j1, false", got, created, err)
		}
		if _, err := r.Get(ctx, "t1", "e1", "j2"); apperr.CodeOf(err) != apperr.NotFound {
			t.Fatal("duplicate job was stored")
		}
		got, created, err = r.InsertWithinCap(ctx, sel("j3", "e1", "k2"), 3, staleBefore)
		if err != nil || !created || got.ID != "j3" {
			t.Fatalf("other selection = %+v, %v, %v; want j3, true", got, created, err)
		}
		if l, _ := r.ListActive(ctx, "e1"); len(l) != 2 {
			t.Fatalf("ListActive has %d, want 2", len(l))
		}
	})

	t.Run("insert within cap refuses a further selection at the cap", func(t *testing.T) {
		r := newRepo(t)
		for i := 0; i < 3; i++ {
			if _, created, err := r.InsertWithinCap(ctx, sel(fmt.Sprint("j", i), "e1", fmt.Sprint("k", i)), 3, staleBefore); err != nil || !created {
				t.Fatalf("insert %d = %v, %v", i, created, err)
			}
		}
		_, created, err := r.InsertWithinCap(ctx, sel("over", "e1", "kover"), 3, staleBefore)
		if apperr.CodeOf(err) != apperr.InvalidRequest || created {
			t.Fatalf("at cap = %v, %v; want InvalidRequest", created, err)
		}
		if err == nil || !strings.Contains(err.Error(), "too many downloads in progress") {
			t.Fatalf("message = %v", err)
		}
		if _, err := r.Get(ctx, "t1", "e1", "over"); apperr.CodeOf(err) != apperr.NotFound {
			t.Fatal("over-cap job was stored")
		}
		if l, _ := r.ListActive(ctx, "e1"); len(l) != 3 {
			t.Fatalf("ListActive has %d, want 3", len(l))
		}
		// the same selection as an existing job still answers with that job at the cap
		if got, created, err := r.InsertWithinCap(ctx, sel("again", "e1", "k0"), 3, staleBefore); err != nil || created || got.ID != "j0" {
			t.Fatalf("same selection at cap = %+v, %v, %v; want j0, false", got, created, err)
		}
	})

	t.Run("insert within cap does not count stale, finished or other-event jobs", func(t *testing.T) {
		r := newRepo(t)
		stale := sel("stale", "e1", "ks")
		stale.CreatedAt = staleBefore.Add(-time.Minute)
		r.Insert(ctx, stale)
		r.Insert(ctx, sel("done", "e1", "kd"))
		finish(r, "e1", "done")
		r.Insert(ctx, sel("o1", "e2", "ko1"))
		r.Insert(ctx, sel("o2", "e2", "ko2"))
		r.Insert(ctx, sel("o3", "e2", "ko3"))
		for i := 0; i < 3; i++ {
			if _, created, err := r.InsertWithinCap(ctx, sel(fmt.Sprint("n", i), "e1", fmt.Sprint("kn", i)), 3, staleBefore); err != nil || !created {
				t.Fatalf("insert %d = %v, %v; stale, finished and other-event jobs must not count", i, created, err)
			}
		}
		if _, _, err := r.InsertWithinCap(ctx, sel("n3", "e1", "kn3"), 3, staleBefore); apperr.CodeOf(err) != apperr.InvalidRequest {
			t.Fatalf("fourth fresh job err = %v, want InvalidRequest", err)
		}
	})

	t.Run("upload ids and selection key round-trip through insert and get", func(t *testing.T) {
		r := newRepo(t)
		a := sel("a", "e1", "k1")
		a.UploadIDs = []string{"u1", "u2"}
		r.Insert(ctx, a)
		b := sel("b", "e1", "k2")
		b.UploadIDs = []string{"u3"}
		r.InsertWithinCap(ctx, b, 3, staleBefore)
		r.Insert(ctx, sel("w", "e1", ""))
		g, _ := r.Get(ctx, "t1", "e1", "a")
		if g.SelectionKey != "k1" || len(g.UploadIDs) != 2 || g.UploadIDs[0] != "u1" || g.UploadIDs[1] != "u2" {
			t.Fatalf("Insert round-trip = %+v", g)
		}
		g, _ = r.Get(ctx, "t1", "e1", "b")
		if g.SelectionKey != "k2" || len(g.UploadIDs) != 1 || g.UploadIDs[0] != "u3" {
			t.Fatalf("InsertWithinCap round-trip = %+v", g)
		}
		g, _ = r.Get(ctx, "t1", "e1", "w")
		if g.SelectionKey != "" || len(g.UploadIDs) != 0 {
			t.Fatalf("whole-event job = %+v", g)
		}
	})

	t.Run("concurrent insert within cap never exceeds the cap", func(t *testing.T) {
		r := newRepo(t)
		var wg sync.WaitGroup
		var created, refused atomic.Int32
		for i := 0; i < 12; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				_, ok, err := r.InsertWithinCap(ctx, sel(fmt.Sprint("j", i), "e1", fmt.Sprint("k", i)), 3, staleBefore)
				switch {
				case err == nil && ok:
					created.Add(1)
				case apperr.CodeOf(err) == apperr.InvalidRequest:
					refused.Add(1)
				default:
					t.Errorf("unexpected result %v, %v", ok, err)
				}
			}(i)
		}
		wg.Wait()
		if created.Load() != 3 || refused.Load() != 9 {
			t.Fatalf("created %d, refused %d; want 3 and 9", created.Load(), refused.Load())
		}
		if l, _ := r.ListActive(ctx, "e1"); len(l) != 3 {
			t.Fatalf("ListActive has %d, want 3", len(l))
		}
	})

	t.Run("concurrent insert within cap of one selection creates one job", func(t *testing.T) {
		r := newRepo(t)
		var wg sync.WaitGroup
		var created atomic.Int32
		ids := make([]string, 20)
		for i := 0; i < 20; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				got, ok, err := r.InsertWithinCap(ctx, sel(fmt.Sprint("j", i), "e1", "same"), 3, staleBefore)
				if err != nil {
					t.Errorf("InsertWithinCap: %v", err)
					return
				}
				if ok {
					created.Add(1)
				}
				ids[i] = got.ID
			}(i)
		}
		wg.Wait()
		if created.Load() != 1 {
			t.Fatalf("%d calls created a job, want 1", created.Load())
		}
		for _, id := range ids {
			if id != ids[0] {
				t.Fatalf("callers got different jobs: %v", ids)
			}
		}
	})
}
