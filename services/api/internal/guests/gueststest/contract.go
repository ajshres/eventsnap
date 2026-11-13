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

// Port methods asserted here beyond today's guests.Repo (T-117).
//
//	ReserveAttempt(ctx, key, now, window, limit) (used int, err error)
//	RefundAttempt(ctx, key) error
//
// ReserveAttempt atomically counts one try unless the key is locked or already
// at limit within the window (then PinLocked, nothing counted); it returns the
// new count. RefundAttempt takes one counted try back, never below zero.
type attempter interface {
	ReserveAttempt(ctx context.Context, key string, now time.Time, window time.Duration, limit int) (int, error)
	RefundAttempt(ctx context.Context, key string) error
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

	attempts := func(t *testing.T) (guests.Repo, attempter) {
		t.Helper()
		r := newRepo(t)
		a, ok := r.(attempter)
		if !ok {
			t.Fatalf("%T has no ReserveAttempt/RefundAttempt", r)
		}
		return r, a
	}
	const window = 15 * time.Minute

	t.Run("ReserveAttempt counts tries up to the limit, then refuses PinLocked without counting", func(t *testing.T) {
		r, a := attempts(t)
		for want := 1; want <= 3; want++ {
			n, err := a.ReserveAttempt(ctx, "k", base, window, 3)
			if err != nil || n != want {
				t.Fatalf("try %d: used = %d, err = %v", want, n, err)
			}
		}
		if _, err := a.ReserveAttempt(ctx, "k", base, window, 3); apperr.CodeOf(err) != apperr.PinLocked {
			t.Errorf("4th try err = %v, want PinLocked", err)
		}
		if n, _, _ := r.Failures(ctx, "k"); n != 3 {
			t.Errorf("Failures = %d, want 3 (refused try not counted)", n)
		}
	})

	t.Run("ReserveAttempt refuses while the key is locked", func(t *testing.T) {
		r, a := attempts(t)
		_ = r.LockUntil(ctx, "k", base.Add(time.Minute))
		if _, err := a.ReserveAttempt(ctx, "k", base, window, 3); apperr.CodeOf(err) != apperr.PinLocked {
			t.Errorf("err = %v, want PinLocked", err)
		}
		if n, _, _ := r.Failures(ctx, "k"); n != 0 {
			t.Errorf("Failures = %d, want 0", n)
		}
	})

	t.Run("RefundAttempt decrements and never goes below zero", func(t *testing.T) {
		r, a := attempts(t)
		_, _ = a.ReserveAttempt(ctx, "k", base, window, 5)
		_, _ = a.ReserveAttempt(ctx, "k", base, window, 5)
		if err := a.RefundAttempt(ctx, "k"); err != nil {
			t.Fatal(err)
		}
		if n, _, _ := r.Failures(ctx, "k"); n != 1 {
			t.Errorf("Failures = %d, want 1", n)
		}
		_ = a.RefundAttempt(ctx, "k")
		if err := a.RefundAttempt(ctx, "k"); err != nil {
			t.Fatal(err)
		}
		if n, _, _ := r.Failures(ctx, "k"); n != 0 {
			t.Errorf("Failures = %d, want 0", n)
		}
	})

	t.Run("30 concurrent ReserveAttempt calls with limit 20 succeed exactly 20 times", func(t *testing.T) {
		_, a := attempts(t)
		var wg sync.WaitGroup
		var mu sync.Mutex
		ok := 0
		for i := 0; i < 30; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if _, err := a.ReserveAttempt(ctx, "k", base, window, 20); err == nil {
					mu.Lock()
					ok++
					mu.Unlock()
				}
			}()
		}
		wg.Wait()
		if ok != 20 {
			t.Errorf("reserved %d, want 20", ok)
		}
	})

	t.Run("ReserveAttempt counts from 1 again once the window has passed", func(t *testing.T) {
		_, a := attempts(t)
		for i := 0; i < 3; i++ {
			_, _ = a.ReserveAttempt(ctx, "k", base, window, 3)
		}
		n, err := a.ReserveAttempt(ctx, "k", base.Add(window+time.Minute), window, 3)
		if err != nil || n != 1 {
			t.Errorf("after window: used = %d, err = %v, want 1, nil", n, err)
		}
	})

	t.Run("ReserveAttempt counts from 1 again once the lock has expired", func(t *testing.T) {
		r, a := attempts(t)
		for i := 0; i < 3; i++ {
			_, _ = a.ReserveAttempt(ctx, "k", base, window, 3)
		}
		_ = r.LockUntil(ctx, "k", base.Add(time.Minute))
		n, err := a.ReserveAttempt(ctx, "k", base.Add(window+2*time.Minute), window, 3)
		if err != nil || n != 1 {
			t.Errorf("after lock expiry: used = %d, err = %v, want 1, nil", n, err)
		}
	})

	t.Run("a lock that outlives the window stays in force until it expires", func(t *testing.T) {
		r, a := attempts(t)
		_, _ = a.ReserveAttempt(ctx, "k", base, window, 5)
		late := base.Add(14 * time.Minute)
		for i := 0; i < 4; i++ {
			_, _ = a.ReserveAttempt(ctx, "k", late, window, 5)
		}
		_ = r.LockUntil(ctx, "k", base.Add(29*time.Minute))
		before, _, _ := r.Failures(ctx, "k")
		if _, err := a.ReserveAttempt(ctx, "k", base.Add(16*time.Minute), window, 5); apperr.CodeOf(err) != apperr.PinLocked {
			t.Errorf("at t0+16m err = %v, want PinLocked", err)
		}
		if after, _, _ := r.Failures(ctx, "k"); after > before {
			t.Errorf("refused try was counted: %d -> %d", before, after)
		}
		n, err := a.ReserveAttempt(ctx, "k", base.Add(29*time.Minute+time.Second), window, 5)
		if err != nil || n != 1 {
			t.Errorf("after lock expiry: used = %d, err = %v, want 1, nil", n, err)
		}
	})

	t.Run("the window slides: never more than limit tries inside any 15 minutes", func(t *testing.T) {
		_, a := attempts(t)
		_, _ = a.ReserveAttempt(ctx, "k", base, window, 5)
		recent := base.Add(14*time.Minute + 59*time.Second)
		for i := 0; i < 4; i++ {
			if _, err := a.ReserveAttempt(ctx, "k", recent, window, 5); err != nil {
				t.Fatalf("recent try %d: %v", i+1, err)
			}
		}
		// The t0 try has aged out, so one more fits: 5 tries now sit in the last 15 minutes.
		n, err := a.ReserveAttempt(ctx, "k", base.Add(15*time.Minute+time.Second), window, 5)
		if err != nil || n != 5 {
			t.Errorf("at t0+15m01s: used = %d, err = %v, want 5, nil", n, err)
		}
		if _, err := a.ReserveAttempt(ctx, "k", base.Add(15*time.Minute+2*time.Second), window, 5); apperr.CodeOf(err) != apperr.PinLocked {
			t.Errorf("at t0+15m02s err = %v, want PinLocked (5 tries already in the last 15 minutes)", err)
		}
	})

	t.Run("Put keeps the counts of an existing session", func(t *testing.T) {
		r, rv := fresh(t)
		s := sess("e1", "d1")
		_ = r.Put(ctx, s)
		if err := rv.Reserve(ctx, "e1", "d1", false, 10); err != nil {
			t.Fatal(err)
		}
		s.PhotoCount = 0 // stale copy read before the reserve
		s.DisplayName = "Asha"
		if err := r.Put(ctx, s); err != nil {
			t.Fatal(err)
		}
		got, _ := r.Get(ctx, "e1", "d1")
		if got.PhotoCount != 1 || got.DisplayName != "Asha" {
			t.Errorf("PhotoCount = %d, name = %q; want 1, Asha", got.PhotoCount, got.DisplayName)
		}
	})

	t.Run("20 concurrent RefundAttempt calls on 5 tries stop at zero", func(t *testing.T) {
		r, a := attempts(t)
		for i := 0; i < 5; i++ {
			_, _ = a.ReserveAttempt(ctx, "k", base, window, 10)
		}
		var wg sync.WaitGroup
		for i := 0; i < 20; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_ = a.RefundAttempt(ctx, "k")
			}()
		}
		wg.Wait()
		if n, _, _ := r.Failures(ctx, "k"); n != 0 {
			t.Errorf("Failures = %d, want 0", n)
		}
	})
}
