package zips_test

import (
	"context"
	"fmt"
	"strings"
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
// Concurrent starts: an event never has more than 3 jobs in progress, and the same selection is one job,
// however many requests arrive together.

// slowRepo makes the reads of a start slow, so concurrent starts interleave between their check and their insert.
type slowRepo struct{ zips.Repo }

func (r slowRepo) ListActive(ctx context.Context, eventID string) ([]zips.Job, error) {
	jobs, err := r.Repo.ListActive(ctx, eventID)
	time.Sleep(20 * time.Millisecond)
	return jobs, err
}

func (r slowRepo) ActiveForSelection(ctx context.Context, eventID, key string) (zips.Job, bool, error) {
	j, ok, err := r.Repo.ActiveForSelection(ctx, eventID, key)
	time.Sleep(20 * time.Millisecond)
	return j, ok, err
}

type concurrentRig struct {
	svc    *zips.Service
	repo   zips.Repo
	runner *recordRunner
}

func newConcurrentRig(t *testing.T) *concurrentRig {
	t.Helper()
	r := &concurrentRig{repo: zips.NewMemoryRepo(), runner: &recordRunner{}}
	var ups []uploads.Upload
	for i := 0; i < 30; i++ {
		ups = append(ups, uploads.Upload{ID: fmt.Sprintf("u%02d", i), TenantID: "t1", EventID: "e1", Status: uploads.StatusReady, SizeBytes: mb})
	}
	ev := fakeEvents{byID: map[string]events.Event{"e1": {ID: "e1", TenantID: "t1", Slug: "one"}}}
	clock := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	var mu sync.Mutex
	n := 0
	r.svc = zips.New(&spyStorage{FakeStorage: uploads.NewFakeStorage()}, slowRepo{r.repo}, ev, fakeUploads{list: ups}, r.runner,
		func() time.Time { return clock },
		func() string { mu.Lock(); defer mu.Unlock(); n++; return fmt.Sprintf("job%d", n) })
	return r
}

type startResult struct {
	job zips.Job
	err error
}

// startAll runs one StartSelected per selection at the same moment and waits for all of them.
func (r *concurrentRig) startAll(selections [][]string) []startResult {
	out := make([]startResult, len(selections))
	var wg sync.WaitGroup
	gate := make(chan struct{})
	for i, ids := range selections {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-gate
			j, err := r.svc.StartSelected(context.Background(), "t1", "e1", ids)
			out[i] = startResult{j, err}
		}()
	}
	close(gate)
	wg.Wait()
	return out
}

func (r *concurrentRig) assertCap(t *testing.T, res []startResult, wantOK, wantActive int) {
	t.Helper()
	ok, refused := 0, 0
	for _, x := range res {
		switch {
		case x.err == nil:
			ok++
		case apperr.CodeOf(x.err) == apperr.InvalidRequest && strings.Contains(x.err.Error(), "too many downloads in progress"):
			refused++
		default:
			t.Errorf("unexpected error: %v", x.err)
		}
	}
	active, err := r.repo.ListActive(context.Background(), "e1")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("succeeded %d, refused %d, active jobs %d, runner starts %d", ok, refused, len(active), len(r.runner.runs()))
	if ok != wantOK || refused != len(res)-wantOK {
		t.Errorf("succeeded %d, refused %d; want %d and %d", ok, refused, wantOK, len(res)-wantOK)
	}
	if len(active) != wantActive {
		t.Errorf("active jobs = %d, want %d", len(active), wantActive)
	}
	if got := len(r.runner.runs()); got != wantActive {
		t.Errorf("runner started %d times, want %d", got, wantActive)
	}
}

func TestStartSelectedConcurrentDifferentSelectionsStopAtTheCap(t *testing.T) {
	r := newConcurrentRig(t)
	var sels [][]string
	for i := 0; i < 12; i++ {
		sels = append(sels, []string{fmt.Sprintf("u%02d", i)})
	}
	r.assertCap(t, r.startAll(sels), 3, 3)
}

func TestStartSelectedConcurrentSameSelectionIsOneJob(t *testing.T) {
	r := newConcurrentRig(t)
	var sels [][]string
	for i := 0; i < 20; i++ {
		switch i % 3 {
		case 0:
			sels = append(sels, []string{"u01", "u02", "u03"})
		case 1:
			sels = append(sels, []string{"u03", "u02", "u01"})
		default:
			sels = append(sels, []string{"u02", "u01", "u03", "u02"})
		}
	}
	res := r.startAll(sels)
	for _, x := range res {
		if x.err != nil {
			t.Fatalf("start: %v", x.err)
		}
		if x.job.ID != res[0].job.ID {
			t.Errorf("job id %s, want %s for every caller", x.job.ID, res[0].job.ID)
		}
	}
	active, _ := r.repo.ListActive(context.Background(), "e1")
	if len(active) != 1 {
		t.Errorf("active jobs = %d, want 1", len(active))
	}
	if got := r.runner.runs(); len(got) != 1 {
		t.Errorf("runner started %v, want once", got)
	}
}

func TestStartSelectedConcurrentWithTwoActiveOnlyOneMoreStarts(t *testing.T) {
	r := newConcurrentRig(t)
	for _, id := range []string{"u20", "u21"} {
		if _, err := r.svc.StartSelected(context.Background(), "t1", "e1", []string{id}); err != nil {
			t.Fatal(err)
		}
	}
	var sels [][]string
	for i := 0; i < 10; i++ {
		sels = append(sels, []string{fmt.Sprintf("u%02d", i)})
	}
	res := r.startAll(sels)
	// the two earlier starts are already in the runner count and the active count
	r.assertCap(t, res, 1, 3)
}
