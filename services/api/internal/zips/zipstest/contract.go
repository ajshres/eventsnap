// Package zipstest holds the shared contract suite for zips.Repo.
package zipstest

import (
	"context"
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
}
