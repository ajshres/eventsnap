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

// Requirements: FR-C7, SEC-1, ADR 0013, ADR 0020.
//
// Interface these tests define (package zips):
//
//	New(storage Storage, repo Repo, ev Events, up Uploads, runner Runner, now func() time.Time, newID func() string) *Service
//	Events:  ForTenant(ctx, tenantID, eventID) (events.Event, error)
//	Uploads: ListFinished(ctx, tenantID, eventID) ([]uploads.Upload, error)  // ready and hidden
//	Runner:  Run(jobID string)
//	Storage: uploads.Storage (PresignGet is used)

const mb = int64(1000 * 1000)

type fakeEvents struct{ byID map[string]events.Event }

func (f fakeEvents) ForTenant(_ context.Context, tenantID, eventID string) (events.Event, error) {
	e, ok := f.byID[eventID]
	if !ok || e.TenantID != tenantID {
		return events.Event{}, apperr.New(apperr.NotFound, "event not found")
	}
	return e, nil
}

type fakeUploads struct{ list []uploads.Upload }

func (f fakeUploads) ListFinished(context.Context, string, string) ([]uploads.Upload, error) {
	return f.list, nil
}

// ListByIDs is the lookup StartSelected validates ids with: the uploads of this tenant's event
// among ids, in any status; ids that match none are left out.
func (f fakeUploads) ListByIDs(_ context.Context, tenantID, eventID string, ids []string) ([]uploads.Upload, error) {
	return byIDs(f.list, tenantID, eventID, ids), nil
}

func byIDs(all []uploads.Upload, tenantID, eventID string, ids []string) []uploads.Upload {
	want := map[string]bool{}
	for _, id := range ids {
		want[id] = true
	}
	var out []uploads.Upload
	for _, u := range all {
		if u.TenantID == tenantID && u.EventID == eventID && want[u.ID] {
			out = append(out, u)
		}
	}
	return out
}

type recordRunner struct {
	mu  sync.Mutex
	ids []string
}

func (r *recordRunner) Run(jobID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.ids = append(r.ids, jobID)
}
func (r *recordRunner) runs() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.ids...)
}

type presignCall struct {
	Key  string
	TTL  time.Duration
	Name string
}

// spyStorage records PresignGet calls and returns a different URL each time.
type spyStorage struct {
	*uploads.FakeStorage
	mu    sync.Mutex
	calls []presignCall
}

func (s *spyStorage) PresignGet(_ context.Context, key string, ttl time.Duration, name string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls = append(s.calls, presignCall{key, ttl, name})
	return fmt.Sprintf("https://signed.test/%s?n=%d", key, len(s.calls)), nil
}

type rig struct {
	svc     *zips.Service
	repo    zips.Repo
	runner  *recordRunner
	storage *spyStorage
	clock   *time.Time
	ids     int
}

func upl(size int64) uploads.Upload { return uploads.Upload{SizeBytes: size} }

func newRig(t *testing.T, ups []uploads.Upload) *rig {
	t.Helper()
	r := &rig{repo: zips.NewMemoryRepo(), runner: &recordRunner{}, storage: &spyStorage{FakeStorage: uploads.NewFakeStorage()}}
	clock := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	r.clock = &clock
	var mu sync.Mutex
	ev := fakeEvents{byID: map[string]events.Event{"e1": {ID: "e1", TenantID: "t1", Slug: "anita-ram-wedding"}}}
	r.svc = zips.New(r.storage, r.repo, ev, fakeUploads{list: ups}, r.runner,
		func() time.Time { mu.Lock(); defer mu.Unlock(); return clock },
		func() string { mu.Lock(); defer mu.Unlock(); r.ids++; return fmt.Sprintf("job%d", r.ids) })
	return r
}

func (r *rig) advance(d time.Duration) { *r.clock = r.clock.Add(d) }

func (r *rig) finish(t *testing.T, id string, to zips.Status) {
	t.Helper()
	ctx := context.Background()
	if ok, err := r.repo.Transition(ctx, "e1", id, zips.StatusPending, zips.StatusRunning, time.Time{}); err != nil || !ok {
		t.Fatalf("pending->running: %v, %v", ok, err)
	}
	if ok, err := r.repo.Transition(ctx, "e1", id, zips.StatusRunning, to, time.Time{}); err != nil || !ok {
		t.Fatalf("running->%s: %v, %v", to, ok, err)
	}
}

func TestStartCreatesPendingJobWithCountsAndRunsIt(t *testing.T) {
	r := newRig(t, []uploads.Upload{upl(10 * mb), upl(20 * mb), upl(5 * mb)})
	job, err := r.svc.Start(context.Background(), "t1", "e1")
	if err != nil {
		t.Fatal(err)
	}
	if job.ID != "job1" || job.EventID != "e1" || job.Status != zips.StatusPending || job.FileCount != 3 || job.TotalBytes != 35*mb {
		t.Fatalf("job = %+v", job)
	}
	if got := r.runner.runs(); len(got) != 1 || got[0] != "job1" {
		t.Fatalf("runner ran %v, want [job1]", got)
	}
}

func TestStartWhileJobInProgressReturnsSameJob(t *testing.T) {
	ctx := context.Background()
	for _, running := range []bool{false, true} {
		t.Run(fmt.Sprintf("running=%v", running), func(t *testing.T) {
			r := newRig(t, []uploads.Upload{upl(mb)})
			first, _ := r.svc.Start(ctx, "t1", "e1")
			if running {
				r.repo.Transition(ctx, "e1", first.ID, zips.StatusPending, zips.StatusRunning, time.Time{})
			}
			second, err := r.svc.Start(ctx, "t1", "e1")
			if err != nil || second.ID != first.ID {
				t.Fatalf("second Start = %+v, %v; want job %s", second, err, first.ID)
			}
			if got := r.runner.runs(); len(got) != 1 {
				t.Fatalf("runner ran %v, want once", got)
			}
		})
	}
}

func TestStartAfterJobFinishedCreatesNewJob(t *testing.T) {
	ctx := context.Background()
	for _, end := range []zips.Status{zips.StatusReady, zips.StatusFailed} {
		t.Run(string(end), func(t *testing.T) {
			r := newRig(t, []uploads.Upload{upl(mb)})
			first, _ := r.svc.Start(ctx, "t1", "e1")
			r.finish(t, first.ID, end)
			second, err := r.svc.Start(ctx, "t1", "e1")
			if err != nil || second.ID == first.ID || second.Status != zips.StatusPending {
				t.Fatalf("second Start = %+v, %v", second, err)
			}
			if got := r.runner.runs(); len(got) != 2 || got[1] != second.ID {
				t.Fatalf("runner ran %v", got)
			}
		})
	}
}

func TestStartUnknownOrForeignEventIsNotFound(t *testing.T) {
	r := newRig(t, nil)
	for _, c := range []struct{ tenant, event string }{{"t2", "e1"}, {"t1", "nope"}} {
		if _, err := r.svc.Start(context.Background(), c.tenant, c.event); apperr.CodeOf(err) != apperr.NotFound {
			t.Errorf("Start(%v) err = %v, want NotFound", c, err)
		}
	}
	if len(r.runner.runs()) != 0 {
		t.Fatal("runner ran for a missing event")
	}
}

func TestStartWithNoReadyOrHiddenUploadsIsInvalidRequestAndMakesNoJob(t *testing.T) {
	ctx := context.Background()
	r := newRig(t, nil)
	_, err := r.svc.Start(ctx, "t1", "e1")
	if apperr.CodeOf(err) != apperr.InvalidRequest {
		t.Fatalf("err = %v, want InvalidRequest", err)
	}
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Message != "nothing to download" {
		t.Fatalf("err = %v, want message %q", err, "nothing to download")
	}
	if got := r.runner.runs(); len(got) != 0 {
		t.Fatalf("runner ran %v, want none", got)
	}
	if r.ids != 0 {
		t.Fatalf("a job id was issued (%d), want no job created", r.ids)
	}
}

func TestConcurrentStartYieldsOneJobAndOneRun(t *testing.T) {
	ctx := context.Background()
	r := newRig(t, []uploads.Upload{upl(mb)})
	var wg sync.WaitGroup
	got := make([]zips.Job, 20)
	for i := range got {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			j, err := r.svc.Start(ctx, "t1", "e1")
			if err != nil {
				t.Error(err)
			}
			got[i] = j
		}(i)
	}
	wg.Wait()
	for _, j := range got {
		if j.ID != got[0].ID {
			t.Fatalf("Start returned different jobs: %s and %s", got[0].ID, j.ID)
		}
	}
	if runs := r.runner.runs(); len(runs) != 1 {
		t.Fatalf("runner ran %d times, want 1", len(runs))
	}
}

func TestGetReturnsStatusAndCounts(t *testing.T) {
	ctx := context.Background()
	r := newRig(t, []uploads.Upload{upl(mb), upl(2 * mb)})
	started, _ := r.svc.Start(ctx, "t1", "e1")
	r.repo.Transition(ctx, "e1", started.ID, zips.StatusPending, zips.StatusRunning, time.Time{})
	got, err := r.svc.Get(ctx, "t1", "e1", started.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != started.ID || got.Status != zips.StatusRunning || got.FileCount != 2 || got.TotalBytes != 3*mb || got.PollAfterMs != 1000 {
		t.Fatalf("job = %+v", got)
	}
	if got.URL != "" || !got.ExpiresAt.IsZero() {
		t.Fatalf("running job has a link: %+v", got)
	}
	r.repo.Transition(ctx, "e1", started.ID, zips.StatusRunning, zips.StatusFailed, time.Time{})
	if failed, _ := r.svc.Get(ctx, "t1", "e1", started.ID); failed.Status != zips.StatusFailed || failed.URL != "" {
		t.Fatalf("failed job = %+v", failed)
	}
}

func TestGetReadyJobReturnsFreshLink(t *testing.T) {
	ctx := context.Background()
	r := newRig(t, []uploads.Upload{upl(mb)})
	started, _ := r.svc.Start(ctx, "t1", "e1")
	r.finish(t, started.ID, zips.StatusReady)

	first, err := r.svc.Get(ctx, "t1", "e1", started.ID)
	if err != nil {
		t.Fatal(err)
	}
	r.advance(5 * time.Minute)
	second, _ := r.svc.Get(ctx, "t1", "e1", started.ID)

	wantKey := "zips/t1/e1/" + started.ID + ".zip"
	if len(r.storage.calls) != 2 {
		t.Fatalf("PresignGet called %d times, want once per Get", len(r.storage.calls))
	}
	for _, c := range r.storage.calls {
		if c != (presignCall{wantKey, 15 * time.Minute, "anita-ram-wedding.zip"}) {
			t.Fatalf("PresignGet call = %+v", c)
		}
	}
	if first.URL == "" || first.URL == second.URL {
		t.Fatalf("links not fresh: %q, %q", first.URL, second.URL)
	}
	start := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	if !first.ExpiresAt.Equal(start.Add(15*time.Minute)) || !second.ExpiresAt.Equal(start.Add(20*time.Minute)) {
		t.Fatalf("ExpiresAt = %v, %v", first.ExpiresAt, second.ExpiresAt)
	}
}

func TestGetOtherEventTenantOrUnknownJobIsNotFound(t *testing.T) {
	ctx := context.Background()
	r := newRig(t, []uploads.Upload{upl(mb)})
	started, _ := r.svc.Start(ctx, "t1", "e1")
	for _, c := range []struct{ tenant, event, job string }{
		{"t2", "e1", started.ID}, {"t1", "e2", started.ID}, {"t1", "e1", "nope"},
	} {
		if _, err := r.svc.Get(ctx, c.tenant, c.event, c.job); apperr.CodeOf(err) != apperr.NotFound {
			t.Errorf("Get(%v) err = %v, want NotFound", c, err)
		}
	}
}

func TestPollAfterMsFollowsWeightAndAge(t *testing.T) {
	ctx := context.Background()
	many := func(n int, size int64) []uploads.Upload {
		l := make([]uploads.Upload, n)
		for i := range l {
			l[i] = upl(size)
		}
		return l
	}
	s := time.Second
	cases := []struct {
		name string
		ups  []uploads.Upload
		age  time.Duration
		want int
	}{
		{"light, new", many(3, mb), 0, 1000},
		{"light, just under 10 s", many(3, mb), 10*s - time.Millisecond, 1000},
		{"light, exactly 10 s", many(3, mb), 10 * s, 3000},
		{"light, old", many(3, mb), 5 * time.Minute, 3000},
		{"exactly 500 MB is light", many(1, 500*mb), 0, 1000},
		{"exactly 500 files is light", many(500, 1), 0, 1000},
		{"over 500 MB is heavy", many(1, 500*mb+1), 0, 5000},
		{"over 500 files is heavy", many(501, 1), 0, 5000},
		{"heavy, just under 60 s", many(501, 1), 60*s - time.Millisecond, 5000},
		{"heavy, exactly 60 s", many(501, 1), 60 * s, 15000},
		{"heavy, old", many(1, 600*mb), 10 * time.Minute, 15000},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newRig(t, c.ups)
			started, err := r.svc.Start(ctx, "t1", "e1")
			if err != nil {
				t.Fatal(err)
			}
			r.advance(c.age)
			got, err := r.svc.Get(ctx, "t1", "e1", started.ID)
			if err != nil || got.PollAfterMs != c.want {
				t.Fatalf("PollAfterMs = %d (err %v), want %d", got.PollAfterMs, err, c.want)
			}
		})
	}
}
