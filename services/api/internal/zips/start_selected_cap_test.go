package zips_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/events"
	"eventsnap/api/internal/uploads"
	"eventsnap/api/internal/zips"
)

// Requirements: FR-C7, ADR 0020.
//
// An event has at most 3 jobs in progress (pending or running, not stale). The whole-event job
// counts as one. Starting a selection that already has an active job is not a new job.

// capRig is a service over three events: e1 and e2 of tenant t1, and e3 of tenant t2.
type capRig struct {
	svc    *zips.Service
	repo   zips.Repo
	runner *recordRunner
	clock  *time.Time
}

func newCapRig(t *testing.T) *capRig {
	t.Helper()
	r := &capRig{repo: zips.NewMemoryRepo(), runner: &recordRunner{}}
	clock := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	r.clock = &clock
	var ups []uploads.Upload
	for _, e := range []struct{ tenant, event string }{{"t1", "e1"}, {"t1", "e2"}, {"t2", "e3"}} {
		for _, id := range []string{"a", "b", "c", "d", "e"} {
			ups = append(ups, uploads.Upload{ID: id, TenantID: e.tenant, EventID: e.event, Status: uploads.StatusReady, SizeBytes: mb})
		}
	}
	ev := fakeEvents{byID: map[string]events.Event{
		"e1": {ID: "e1", TenantID: "t1", Slug: "one"},
		"e2": {ID: "e2", TenantID: "t1", Slug: "two"},
		"e3": {ID: "e3", TenantID: "t2", Slug: "three"},
	}}
	var mu sync.Mutex
	n := 0
	r.svc = zips.New(&spyStorage{FakeStorage: uploads.NewFakeStorage()}, r.repo, ev, fakeUploads{list: ups}, r.runner,
		func() time.Time { mu.Lock(); defer mu.Unlock(); return clock },
		func() string { mu.Lock(); defer mu.Unlock(); n++; return fmt.Sprintf("job%d", n) })
	return r
}

// fill starts three different selections of the event and returns their jobs.
func (r *capRig) fill(t *testing.T, tenant, event string) []zips.Job {
	t.Helper()
	var jobs []zips.Job
	for _, ids := range [][]string{{"a"}, {"b"}, {"c"}} {
		j, err := r.svc.StartSelected(context.Background(), tenant, event, ids)
		if err != nil {
			t.Fatalf("fill %s %v: %v", event, ids, err)
		}
		jobs = append(jobs, j)
	}
	return jobs
}

func (r *capRig) finish(t *testing.T, event, id string, to zips.Status) {
	t.Helper()
	ctx := context.Background()
	if ok, err := r.repo.Transition(ctx, event, id, zips.StatusPending, zips.StatusRunning, time.Time{}); err != nil || !ok {
		t.Fatalf("pending->running: %v, %v", ok, err)
	}
	if ok, err := r.repo.Transition(ctx, event, id, zips.StatusRunning, to, time.Time{}); err != nil || !ok {
		t.Fatalf("running->%s: %v, %v", to, ok, err)
	}
}

func TestStartSelectedFourthDifferentSelectionIsRefusedAndMakesNoJob(t *testing.T) {
	ctx := context.Background()
	r := newCapRig(t)
	r.fill(t, "t1", "e1")
	_, err := r.svc.StartSelected(ctx, "t1", "e1", []string{"d"})
	if apperr.CodeOf(err) != apperr.InvalidRequest {
		t.Fatalf("err = %v, want InvalidRequest", err)
	}
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Message != "too many downloads in progress" {
		t.Fatalf("err = %v, want message %q", err, "too many downloads in progress")
	}
	if got := r.runner.runs(); len(got) != 3 {
		t.Fatalf("runner ran %v, want only the three first jobs", got)
	}
	if _, err := r.svc.Get(ctx, "t1", "e1", "job4"); apperr.CodeOf(err) != apperr.NotFound {
		t.Fatalf("job4 lookup err = %v, want NotFound (no job created)", err)
	}
}

func TestStartWholeEventCountsAsOneOfTheThree(t *testing.T) {
	ctx := context.Background()
	r := newCapRig(t)
	for _, ids := range [][]string{{"a"}, {"b"}} {
		if _, err := r.svc.StartSelected(ctx, "t1", "e1", ids); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := r.svc.Start(ctx, "t1", "e1"); err != nil {
		t.Fatalf("whole event as third job: %v", err)
	}
	if _, err := r.svc.StartSelected(ctx, "t1", "e1", []string{"c"}); apperr.CodeOf(err) != apperr.InvalidRequest {
		t.Fatalf("fourth start err = %v, want InvalidRequest", err)
	}
	if got := r.runner.runs(); len(got) != 3 {
		t.Fatalf("runner ran %v, want 3", got)
	}
}

func TestStartSelectedAtTheCapStillReturnsTheJobOfAnActiveSelection(t *testing.T) {
	ctx := context.Background()
	r := newCapRig(t)
	jobs := r.fill(t, "t1", "e1")
	again, err := r.svc.StartSelected(ctx, "t1", "e1", []string{"b"})
	if err != nil || again.ID != jobs[1].ID {
		t.Fatalf("again = %+v, %v; want job %s", again, err, jobs[1].ID)
	}
	if got := r.runner.runs(); len(got) != 3 {
		t.Fatalf("runner ran %v, want 3", got)
	}
}

func TestStartSelectedAfterOneOfThreeFinishedAFourthSelectionCanStart(t *testing.T) {
	ctx := context.Background()
	for _, end := range []zips.Status{zips.StatusReady, zips.StatusFailed} {
		t.Run(string(end), func(t *testing.T) {
			r := newCapRig(t)
			jobs := r.fill(t, "t1", "e1")
			r.finish(t, "e1", jobs[0].ID, end)
			fourth, err := r.svc.StartSelected(ctx, "t1", "e1", []string{"d"})
			if err != nil || fourth.Status != zips.StatusPending {
				t.Fatalf("fourth = %+v, %v; want a new pending job", fourth, err)
			}
			if got := r.runner.runs(); len(got) != 4 || got[3] != fourth.ID {
				t.Fatalf("runner ran %v", got)
			}
		})
	}
}

func TestStartSelectedStaleJobsDoNotCountTowardTheCap(t *testing.T) {
	ctx := context.Background()
	for _, running := range []bool{false, true} {
		t.Run(fmt.Sprintf("running=%v", running), func(t *testing.T) {
			r := newCapRig(t)
			jobs := r.fill(t, "t1", "e1")
			if running {
				r.repo.Transition(ctx, "e1", jobs[0].ID, zips.StatusPending, zips.StatusRunning, time.Time{})
			}
			r.advance(15*time.Minute - time.Second)
			if _, err := r.svc.StartSelected(ctx, "t1", "e1", []string{"d"}); apperr.CodeOf(err) != apperr.InvalidRequest {
				t.Fatalf("at 14m59s err = %v, want InvalidRequest", err)
			}
			r.advance(time.Second)
			fourth, err := r.svc.StartSelected(ctx, "t1", "e1", []string{"d"})
			if err != nil || fourth.Status != zips.StatusPending {
				t.Fatalf("at 15m fourth = %+v, %v; want a new pending job", fourth, err)
			}
		})
	}
}

func TestStartSelectedCapIsPerEventAndPerTenant(t *testing.T) {
	ctx := context.Background()
	r := newCapRig(t)
	r.fill(t, "t1", "e1")
	for _, c := range []struct{ tenant, event string }{{"t1", "e2"}, {"t2", "e3"}} {
		r.fill(t, c.tenant, c.event)
		if _, err := r.svc.StartSelected(ctx, c.tenant, c.event, []string{"d"}); apperr.CodeOf(err) != apperr.InvalidRequest {
			t.Fatalf("%s: fourth start err = %v, want InvalidRequest", c.event, err)
		}
	}
	if got := r.runner.runs(); len(got) != 9 {
		t.Fatalf("runner ran %v, want 9 (three per event)", got)
	}
}

func (r *capRig) advance(d time.Duration) { *r.clock = r.clock.Add(d) }
