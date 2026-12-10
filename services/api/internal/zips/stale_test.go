package zips_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"eventsnap/api/internal/events"
	"eventsnap/api/internal/uploads"
	"eventsnap/api/internal/zips"
)

// Requirements: ADR 0020 (T-143). A job still pending or running 15 minutes
// after CreatedAt reads as failed and no longer blocks Start.

func TestGetStaleUnfinishedJobReadsAsFailedAtFifteenMinutes(t *testing.T) {
	ctx := context.Background()
	for _, running := range []bool{false, true} {
		t.Run(fmt.Sprintf("running=%v", running), func(t *testing.T) {
			r := newRig(t, []uploads.Upload{upl(mb)})
			started, _ := r.svc.Start(ctx, "t1", "e1")
			want := zips.StatusPending
			if running {
				r.repo.Transition(ctx, "e1", started.ID, zips.StatusPending, zips.StatusRunning, time.Time{})
				want = zips.StatusRunning
			}
			r.advance(15*time.Minute - time.Second)
			got, err := r.svc.Get(ctx, "t1", "e1", started.ID)
			if err != nil || got.Status != want {
				t.Fatalf("at 14m59s status = %s (err %v), want %s", got.Status, err, want)
			}
			r.advance(time.Second)
			got, err = r.svc.Get(ctx, "t1", "e1", started.ID)
			if err != nil || got.Status != zips.StatusFailed || got.URL != "" || !got.ExpiresAt.IsZero() {
				t.Fatalf("at 15m job = %+v (err %v), want failed with no link", got, err)
			}
		})
	}
}

func TestStartAfterStaleJobCreatesAndRunsNewJob(t *testing.T) {
	ctx := context.Background()
	r := newRig(t, []uploads.Upload{upl(mb)})
	first, _ := r.svc.Start(ctx, "t1", "e1")
	r.advance(15 * time.Minute)
	second, err := r.svc.Start(ctx, "t1", "e1")
	if err != nil || second.ID == first.ID || second.Status != zips.StatusPending {
		t.Fatalf("Start after stale job = %+v, %v; want a new pending job", second, err)
	}
	if got := r.runner.runs(); len(got) != 2 || got[1] != second.ID {
		t.Fatalf("runner ran %v, want [%s %s]", got, first.ID, second.ID)
	}
}

func TestLateBuildOfStaleJobDoesNotTouchNewerJob(t *testing.T) {
	ctx := context.Background()
	r := newRig(t, []uploads.Upload{upl(mb)})
	first, _ := r.svc.Start(ctx, "t1", "e1")
	r.advance(15 * time.Minute)
	second, _ := r.svc.Start(ctx, "t1", "e1")

	r.svc.Build(ctx, first.ID) // wakes up late; result is not part of the behaviour

	if got, _ := r.svc.Get(ctx, "t1", "e1", second.ID); got.Status != zips.StatusPending {
		t.Fatalf("newer job status = %s, want pending", got.Status)
	}
	if got, _ := r.svc.Get(ctx, "t1", "e1", first.ID); got.Status != zips.StatusFailed {
		t.Fatalf("stale job status = %s, want failed", got.Status)
	}
}

// flakyReadyRepo fails the first Transition to ready.
type flakyReadyRepo struct {
	zips.Repo
	readyCalls int
}

func (f *flakyReadyRepo) Transition(ctx context.Context, eventID, jobID string, from, to zips.Status, expireAt time.Time) (bool, error) {
	if to == zips.StatusReady {
		f.readyCalls++
		if f.readyCalls == 1 {
			return false, errors.New("db hiccup")
		}
	}
	return f.Repo.Transition(ctx, eventID, jobID, from, to, expireAt)
}

func TestBuildRetriesFinalReadyUpdateOnce(t *testing.T) {
	ctx := context.Background()
	repo := &flakyReadyRepo{Repo: zips.NewMemoryRepo()}
	up, data := finished("up1", "image/jpeg", uploads.KindPhoto, time.Date(2026, 12, 9, 18, 5, 7, 0, time.UTC), "jpeg-bytes")
	storage := uploads.NewFakeStorage()
	storage.Put(up.Key, data, up.ContentType)
	ev := fakeEvents{byID: map[string]events.Event{"e1": {ID: "e1", TenantID: "t1", Slug: "anita-ram-wedding"}}}
	clock := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	svc := zips.New(storage, repo, ev, fakeUploads{list: []uploads.Upload{up}}, &recordRunner{},
		func() time.Time { return clock }, func() string { return "job1" })
	started, err := svc.Start(ctx, "t1", "e1")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Build(ctx, started.ID); err != nil {
		t.Fatalf("Build = %v, want nil after the retry", err)
	}
	if got, _ := repo.GetByID(ctx, started.ID); got.Status != zips.StatusReady {
		t.Fatalf("status = %s, want ready", got.Status)
	}
	if repo.readyCalls != 2 {
		t.Fatalf("ready transition tried %d times, want 2", repo.readyCalls)
	}
}

// Requirements: ADR 0020 (T-170). A new job already carries expireAt = start +
// 15 min + 24 h, so a pending job nobody polls is still removed.
func TestStartGivesNewJobExpireAtStalePlusRetention(t *testing.T) {
	ctx := context.Background()
	r := newRig(t, []uploads.Upload{upl(mb)})
	started, err := r.svc.Start(ctx, "t1", "e1")
	if err != nil {
		t.Fatal(err)
	}
	got, err := r.repo.Get(ctx, "t1", "e1", started.ID)
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC).Add(15*time.Minute + 24*time.Hour)
	if !got.ExpireAt.Equal(want) {
		t.Fatalf("ExpireAt = %v, want %v", got.ExpireAt, want)
	}
}
