// Package gueststest holds the shared contract suite for guests.Repo.
package gueststest

import (
	"context"
	"sync"
	"testing"
	"time"

	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/guests"
)

// Port methods asserted here beyond today's guests.Repo (T-116). The bool says
// whether the count is the video count (false = photo count).
//
//	Reserve(ctx, eventID, deviceToken string, video bool, limit int) error
//	Release(ctx, eventID, deviceToken string, video bool) error
//
// Reserve atomically adds one to the count unless it is already at limit
// (GuestPhotoLimit or GuestVideoLimit); Release gives one back.
type reserver interface {
	Reserve(ctx context.Context, eventID, deviceToken string, video bool, limit int) error
	Release(ctx context.Context, eventID, deviceToken string, video bool) error
}

var base = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

// RunRepoContract runs the contract against a fresh repo per subtest.
func RunRepoContract(t *testing.T, newRepo func(t *testing.T) guests.Repo) {
	ctx := context.Background()
	sess := func(event, dev string) guests.Session {
		return guests.Session{ID: event + dev, EventID: event, TenantID: "t1", DeviceToken: dev}
	}

	t.Run("unknown session is NotFound", func(t *testing.T) {
		r := newRepo(t)
		if _, err := r.Get(ctx, "e1", "d1"); apperr.CodeOf(err) != apperr.NotFound {
			t.Errorf("err = %v, want NotFound", err)
		}
	})

	t.Run("Put upserts by (event, device) and Get is keyed the same way", func(t *testing.T) {
		r := newRepo(t)
		s := sess("e1", "d1")
		_ = r.Put(ctx, s)
		s.DisplayName = "Asha"
		if err := r.Put(ctx, s); err != nil {
			t.Fatal(err)
		}
		got, err := r.Get(ctx, "e1", "d1")
		if err != nil || got.DisplayName != "Asha" {
			t.Errorf("Get = %+v, %v", got, err)
		}
		if _, err := r.Get(ctx, "e2", "d1"); apperr.CodeOf(err) != apperr.NotFound {
			t.Errorf("other event err = %v, want NotFound", err)
		}
		if _, err := r.Get(ctx, "e1", "d2"); apperr.CodeOf(err) != apperr.NotFound {
			t.Errorf("other device err = %v, want NotFound", err)
		}
	})

	t.Run("IncrementCounts adds photos and videos; unknown session is NotFound", func(t *testing.T) {
		r := newRepo(t)
		_ = r.Put(ctx, sess("e1", "d1"))
		if err := r.IncrementCounts(ctx, "e1", "d1", 2, 1); err != nil {
			t.Fatal(err)
		}
		got, _ := r.Get(ctx, "e1", "d1")
		if got.PhotoCount != 2 || got.VideoCount != 1 {
			t.Errorf("counts = %d/%d, want 2/1", got.PhotoCount, got.VideoCount)
		}
		if err := r.IncrementCounts(ctx, "e1", "nobody", 1, 0); apperr.CodeOf(err) != apperr.NotFound {
			t.Errorf("err = %v, want NotFound", err)
		}
	})

	t.Run("50 concurrent IncrementCounts sum correctly", func(t *testing.T) {
		r := newRepo(t)
		_ = r.Put(ctx, sess("e1", "d1"))
		var wg sync.WaitGroup
		for i := 0; i < 50; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if err := r.IncrementCounts(ctx, "e1", "d1", 1, 2); err != nil {
					t.Error(err)
				}
			}()
		}
		wg.Wait()
		got, _ := r.Get(ctx, "e1", "d1")
		if got.PhotoCount != 50 || got.VideoCount != 100 {
			t.Errorf("counts = %d/%d, want 50/100", got.PhotoCount, got.VideoCount)
		}
	})

	t.Run("RecordFailure counts per key within the window", func(t *testing.T) {
		r := newRepo(t)
		w := 15 * time.Minute
		for want := 1; want <= 3; want++ {
			n, err := r.RecordFailure(ctx, "k1", base, w)
			if err != nil || n != want {
				t.Fatalf("RecordFailure = %d, %v; want %d", n, err, want)
			}
		}
		if n, _ := r.RecordFailure(ctx, "k2", base, w); n != 1 {
			t.Errorf("other key count = %d, want 1", n)
		}
		n, _, _ := r.Failures(ctx, "k1")
		if n != 3 {
			t.Errorf("Failures = %d, want 3", n)
		}
	})

	t.Run("failures older than the window stop counting", func(t *testing.T) {
		r := newRepo(t)
		w := 15 * time.Minute
		_, _ = r.RecordFailure(ctx, "k", base, w)
		n, _ := r.RecordFailure(ctx, "k", base.Add(16*time.Minute), w)
		if n != 1 {
			t.Errorf("count = %d, want 1", n)
		}
	})

	t.Run("20 concurrent RecordFailure calls count every failure", func(t *testing.T) {
		r := newRepo(t)
		var wg sync.WaitGroup
		for i := 0; i < 20; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if _, err := r.RecordFailure(ctx, "k", base, time.Hour); err != nil {
					t.Error(err)
				}
			}()
		}
		wg.Wait()
		if n, _, _ := r.Failures(ctx, "k"); n != 20 {
			t.Errorf("Failures = %d, want 20", n)
		}
	})

	t.Run("LockUntil is reported by Failures and ClearFailures resets both", func(t *testing.T) {
		r := newRepo(t)
		_, _ = r.RecordFailure(ctx, "k", base, time.Hour)
		until := base.Add(15 * time.Minute)
		if err := r.LockUntil(ctx, "k", until); err != nil {
			t.Fatal(err)
		}
		n, got, _ := r.Failures(ctx, "k")
		if n != 1 || !got.Equal(until) {
			t.Errorf("Failures = %d, %v; want 1, %v", n, got, until)
		}
		if err := r.ClearFailures(ctx, "k"); err != nil {
			t.Fatal(err)
		}
		n, got, _ = r.Failures(ctx, "k")
		if n != 0 || !got.IsZero() {
			t.Errorf("after clear = %d, %v; want 0, zero", n, got)
		}
	})

	fresh := func(t *testing.T) (guests.Repo, reserver) {
		r := newRepo(t)
		rv, ok := r.(reserver)
		if !ok {
			t.Fatalf("guests.Repo %T lacks Reserve/Release", r)
		}
		return r, rv
	}

	t.Run("Reserve is refused at the limit with the kind's code and Release gives a slot back", func(t *testing.T) {
		r, rv := fresh(t)
		_ = r.Put(ctx, sess("e1", "d1"))
		for i := 0; i < 2; i++ {
			if err := rv.Reserve(ctx, "e1", "d1", false, 2); err != nil {
				t.Fatal(err)
			}
		}
		if err := rv.Reserve(ctx, "e1", "d1", false, 2); apperr.CodeOf(err) != apperr.GuestPhotoLimit {
			t.Errorf("photo err = %v, want GuestPhotoLimit", err)
		}
		if err := rv.Reserve(ctx, "e1", "d1", true, 0); apperr.CodeOf(err) != apperr.GuestVideoLimit {
			t.Errorf("video err = %v, want GuestVideoLimit", err)
		}
		got, _ := r.Get(ctx, "e1", "d1")
		if got.PhotoCount != 2 || got.VideoCount != 0 {
			t.Errorf("counts = %d/%d, want 2/0", got.PhotoCount, got.VideoCount)
		}
		if err := rv.Release(ctx, "e1", "d1", false); err != nil {
			t.Fatal(err)
		}
		if err := rv.Reserve(ctx, "e1", "d1", false, 2); err != nil {
			t.Errorf("Reserve after Release: %v", err)
		}
	})

	t.Run("30 concurrent Reserve calls with limit 20 succeed exactly 20 times", func(t *testing.T) {
		r, rv := fresh(t)
		_ = r.Put(ctx, sess("e1", "d1"))
		var wg sync.WaitGroup
		var mu sync.Mutex
		ok := 0
		for i := 0; i < 30; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if rv.Reserve(ctx, "e1", "d1", false, 20) == nil {
					mu.Lock()
					ok++
					mu.Unlock()
				}
			}()
		}
		wg.Wait()
		got, _ := r.Get(ctx, "e1", "d1")
		if ok != 20 || got.PhotoCount != 20 {
			t.Errorf("reserved %d, count %d; want 20 and 20", ok, got.PhotoCount)
		}
	})
}
