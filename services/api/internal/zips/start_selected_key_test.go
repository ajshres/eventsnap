package zips_test

import (
	"context"
	"testing"
	"time"

	"eventsnap/api/internal/uploads"
	"eventsnap/api/internal/zips"
)

// Requirements: FR-C7, ADR 0020.
//
// A job belongs to one event and one selection. The selection is the sorted set of ids;
// the whole event is its own selection. Same selection in progress returns that job.

func readyUploads(ids ...string) []uploads.Upload {
	out := make([]uploads.Upload, len(ids))
	for i, id := range ids {
		out[i] = uploads.Upload{ID: id, TenantID: "t1", EventID: "e1", Status: uploads.StatusReady, SizeBytes: mb}
	}
	return out
}

func TestStartSelectedSameSetInAnyOrderWithDuplicatesReturnsTheJobInProgress(t *testing.T) {
	ctx := context.Background()
	for _, running := range []bool{false, true} {
		r := newRig(t, readyUploads("a", "b", "c"))
		first, err := r.svc.StartSelected(ctx, "t1", "e1", []string{"a", "b"})
		if err != nil {
			t.Fatal(err)
		}
		if running {
			r.repo.Transition(ctx, "e1", first.ID, zips.StatusPending, zips.StatusRunning, time.Time{})
		}
		second, err := r.svc.StartSelected(ctx, "t1", "e1", []string{"b", "a", "b"})
		if err != nil || second.ID != first.ID {
			t.Fatalf("running=%v: second = %+v, %v; want job %s", running, second, err, first.ID)
		}
		if got := r.runner.runs(); len(got) != 1 {
			t.Fatalf("running=%v: runner ran %v, want once", running, got)
		}
	}
}

func TestStartSelectedDifferentSelectionsRunAsSeparateJobs(t *testing.T) {
	ctx := context.Background()
	r := newRig(t, readyUploads("a", "b", "c"))
	first, _ := r.svc.StartSelected(ctx, "t1", "e1", []string{"a", "b"})
	second, err := r.svc.StartSelected(ctx, "t1", "e1", []string{"a", "c"})
	if err != nil || second.ID == first.ID {
		t.Fatalf("second = %+v, %v; want a job other than %s", second, err, first.ID)
	}
	if got := r.runner.runs(); len(got) != 2 || got[0] != first.ID || got[1] != second.ID {
		t.Fatalf("runner ran %v, want both jobs", got)
	}
	for _, id := range []string{first.ID, second.ID} {
		if j, _ := r.svc.Get(ctx, "t1", "e1", id); j.Status != zips.StatusPending {
			t.Fatalf("job %s = %+v, want still pending", id, j)
		}
	}
}

func TestStartWholeEventIsItsOwnSelection(t *testing.T) {
	ctx := context.Background()
	r := newRig(t, readyUploads("a", "b"))
	sel, _ := r.svc.StartSelected(ctx, "t1", "e1", []string{"a"})
	whole, err := r.svc.Start(ctx, "t1", "e1")
	if err != nil || whole.ID == sel.ID {
		t.Fatalf("whole = %+v, %v; want a job other than %s", whole, err, sel.ID)
	}
	again, err := r.svc.Start(ctx, "t1", "e1")
	if err != nil || again.ID != whole.ID {
		t.Fatalf("again = %+v, %v; want job %s", again, err, whole.ID)
	}
	if got := r.runner.runs(); len(got) != 2 {
		t.Fatalf("runner ran %v, want twice", got)
	}
}

func TestStartSelectedAfterItsJobFinishedCreatesNewJob(t *testing.T) {
	ctx := context.Background()
	for _, end := range []zips.Status{zips.StatusReady, zips.StatusFailed} {
		t.Run(string(end), func(t *testing.T) {
			r := newRig(t, readyUploads("a", "b"))
			first, _ := r.svc.StartSelected(ctx, "t1", "e1", []string{"a", "b"})
			r.finish(t, first.ID, end)
			second, err := r.svc.StartSelected(ctx, "t1", "e1", []string{"b", "a"})
			if err != nil || second.ID == first.ID || second.Status != zips.StatusPending {
				t.Fatalf("second = %+v, %v", second, err)
			}
			if got := r.runner.runs(); len(got) != 2 || got[1] != second.ID {
				t.Fatalf("runner ran %v", got)
			}
		})
	}
}

func TestJobStoredWithNoSelectionCountsAsTheWholeEvent(t *testing.T) {
	ctx := context.Background()
	r := newRig(t, readyUploads("a", "b"))
	old := zips.Job{ID: "old", TenantID: "t1", EventID: "e1", Status: zips.StatusPending, FileCount: 2,
		CreatedAt: *r.clock, ExpireAt: r.clock.Add(24 * time.Hour)}
	if _, created, err := r.repo.Insert(ctx, old); err != nil || !created {
		t.Fatalf("seed: %v, %v", created, err)
	}
	got, err := r.svc.Start(ctx, "t1", "e1")
	if err != nil || got.ID != "old" {
		t.Fatalf("Start = %+v, %v; want the old job", got, err)
	}
	if runs := r.runner.runs(); len(runs) != 0 {
		t.Fatalf("runner ran %v, want none", runs)
	}
}
