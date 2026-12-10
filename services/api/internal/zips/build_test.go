package zips_test

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
	"testing"
	"time"

	"eventsnap/api/internal/events"
	"eventsnap/api/internal/uploads"
	"eventsnap/api/internal/zips"
)

// Requirements: FR-C7, ADR 0020.
//
// Interface these tests define (package zips):
//
//	(*Service).Build(ctx, jobID string) error   // what the Runner calls
//
// Entry names: <yyyymmdd-hhmmss>-<uploadID>.<ext>, time is createdAt in UTC,
// ext from the content type (image/jpeg jpg, image/png png, video/mp4 mp4).

type listUploads struct {
	list []uploads.Upload
	err  error // returned from the second ListFinished call on, so Start succeeds and Build fails
	n    *int
}

func (l listUploads) ListFinished(context.Context, string, string) ([]uploads.Upload, error) {
	if l.n != nil {
		*l.n++
		if *l.n >= 2 {
			return l.list, l.err
		}
		return l.list, nil
	}
	return l.list, l.err
}

func (l listUploads) ListByIDs(_ context.Context, tenantID, eventID string, ids []string) ([]uploads.Upload, error) {
	return byIDs(l.list, tenantID, eventID, ids), l.err
}

// recStorage records Upload calls and the job status seen while uploading.
type recStorage struct {
	*uploads.FakeStorage
	repo zips.Repo

	mu       sync.Mutex
	uploads  int
	readers  []io.Reader
	statuses []zips.Status
}

func (s *recStorage) Upload(ctx context.Context, key string, r io.Reader, ct string) error {
	s.mu.Lock()
	s.uploads++
	s.readers = append(s.readers, r)
	s.mu.Unlock()
	if j, ok, _ := s.repo.ActiveFor(ctx, "e1"); ok {
		s.mu.Lock()
		s.statuses = append(s.statuses, j.Status)
		s.mu.Unlock()
	}
	return s.FakeStorage.Upload(ctx, key, r, ct)
}

type buildRig struct {
	svc     *zips.Service
	repo    zips.Repo
	storage *recStorage
	runner  *recordRunner
}

func newBuildRig(t *testing.T, ups []uploads.Upload, listErr error) *buildRig {
	t.Helper()
	return newBuildRigWith(t, listUploads{list: ups, err: listErr})
}

// newBuildRigFailingBuildList lets Start's ListFinished succeed and fails the one Build makes.
func newBuildRigFailingBuildList(t *testing.T, ups []uploads.Upload, err error) *buildRig {
	t.Helper()
	return newBuildRigWith(t, listUploads{list: ups, err: err, n: new(int)})
}

func newBuildRigWith(t *testing.T, lister listUploads) *buildRig {
	t.Helper()
	repo := zips.NewMemoryRepo()
	st := &recStorage{FakeStorage: uploads.NewFakeStorage(), repo: repo}
	runner := &recordRunner{}
	ev := fakeEvents{byID: map[string]events.Event{"e1": {ID: "e1", TenantID: "t1", Slug: "anita-ram-wedding"}}}
	n := 0
	svc := zips.New(st, repo, ev, lister, runner,
		func() time.Time { return time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC) },
		func() string { n++; return fmt.Sprintf("job%d", n) })
	return &buildRig{svc: svc, repo: repo, storage: st, runner: runner}
}

func finished(id, ct string, kind uploads.Kind, created time.Time, data string) (uploads.Upload, []byte) {
	return uploads.Upload{ID: id, TenantID: "t1", EventID: "e1", Kind: kind, ContentType: ct,
		Key: "tenants/t1/events/e1/uploads/" + id, SizeBytes: int64(len(data)), CreatedAt: created,
		Status: uploads.StatusReady}, []byte(data)
}

func readZip(t *testing.T, st *uploads.FakeStorage, key string) map[string][]byte {
	t.Helper()
	rc, err := st.Open(context.Background(), key)
	if err != nil {
		t.Fatalf("ZIP not stored at %s: %v", key, err)
	}
	defer rc.Close()
	raw, _ := io.ReadAll(rc)
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][]byte{}
	for _, f := range zr.File {
		if _, dup := out[f.Name]; dup {
			t.Fatalf("duplicate entry name %s", f.Name)
		}
		r, _ := f.Open()
		b, _ := io.ReadAll(r)
		r.Close()
		out[f.Name] = b
	}
	return out
}

func TestBuildStoresZipOfReadyAndHiddenUploadsAndMarksJobReady(t *testing.T) {
	ctx := context.Background()
	t1 := time.Date(2026, 12, 9, 18, 5, 7, 0, time.UTC)
	t2 := time.Date(2026, 12, 9, 18, 5, 7, 0, time.UTC) // same second as t1: names stay unique through the ID
	t3 := time.Date(2026, 12, 10, 1, 2, 3, 0, time.UTC)
	a, ad := finished("up1", "image/jpeg", uploads.KindPhoto, t1, "jpeg-bytes\x00\xff")
	b, bd := finished("up2", "image/png", uploads.KindPhoto, t2, "png-bytes")
	c, cd := finished("up3", "video/mp4", uploads.KindVideo, t3, "mp4-bytes")
	c.Status = uploads.StatusHidden
	r := newBuildRig(t, []uploads.Upload{a, b, c}, nil)
	r.storage.Put(a.Key, ad, a.ContentType)
	r.storage.Put(b.Key, bd, b.ContentType)
	r.storage.Put(c.Key, cd, c.ContentType)

	job, err := r.svc.Start(ctx, "t1", "e1")
	if err != nil {
		t.Fatal(err)
	}
	if err := r.svc.Build(ctx, job.ID); err != nil {
		t.Fatalf("Build: %v", err)
	}

	got := readZip(t, r.storage.FakeStorage, zips.Key("t1", "e1", job.ID))
	want := map[string][]byte{
		"20261209-180507-up1.jpg": ad,
		"20261209-180507-up2.png": bd,
		"20261210-010203-up3.mp4": cd,
	}
	if len(got) != len(want) {
		t.Fatalf("entries = %d, want %d", len(got), len(want))
	}
	for name, data := range want {
		if !bytes.Equal(got[name], data) {
			t.Errorf("entry %s = %q, want %q", name, got[name], data)
		}
	}
	if len(r.storage.statuses) != 1 || r.storage.statuses[0] != zips.StatusRunning {
		t.Errorf("status while storing the ZIP = %v, want [running]", r.storage.statuses)
	}
	done, err := r.svc.Get(ctx, "t1", "e1", job.ID)
	if err != nil || done.Status != zips.StatusReady || done.URL == "" {
		t.Fatalf("Get after Build = %+v, %v; want ready with a URL", done, err)
	}
}

func TestBuildMissingObjectMarksJobFailedAndAllowsNewStart(t *testing.T) {
	ctx := context.Background()
	a, ad := finished("up1", "image/jpeg", uploads.KindPhoto, time.Now(), "ok")
	b, _ := finished("up2", "image/jpeg", uploads.KindPhoto, time.Now(), "gone")
	r := newBuildRig(t, []uploads.Upload{a, b}, nil)
	r.storage.Put(a.Key, ad, a.ContentType) // b's object is missing

	job, _ := r.svc.Start(ctx, "t1", "e1")
	r.svc.Build(ctx, job.ID) // the error value is not pinned; the job status is

	got, err := r.svc.Get(ctx, "t1", "e1", job.ID)
	if err != nil || got.Status != zips.StatusFailed || got.URL != "" {
		t.Fatalf("Get = %+v, %v; want failed with no URL", got, err)
	}
	next, err := r.svc.Start(ctx, "t1", "e1")
	if err != nil || next.ID == job.ID || next.Status != zips.StatusPending {
		t.Fatalf("Start after failure = %+v, %v; want a new pending job", next, err)
	}
}

func TestBuildOnJobThatIsNotPendingDoesNothing(t *testing.T) {
	ctx := context.Background()
	for _, state := range []zips.Status{zips.StatusRunning, zips.StatusReady, zips.StatusFailed} {
		t.Run(string(state), func(t *testing.T) {
			a, ad := finished("up1", "image/jpeg", uploads.KindPhoto, time.Now(), "x")
			r := newBuildRig(t, []uploads.Upload{a}, nil)
			r.storage.Put(a.Key, ad, a.ContentType)
			job, _ := r.svc.Start(ctx, "t1", "e1")
			r.repo.Transition(ctx, "e1", job.ID, zips.StatusPending, zips.StatusRunning, time.Time{})
			if state != zips.StatusRunning {
				r.repo.Transition(ctx, "e1", job.ID, zips.StatusRunning, state, time.Time{})
			}
			if err := r.svc.Build(ctx, job.ID); err != nil {
				t.Fatalf("Build err = %v, want nil", err)
			}
			if r.storage.uploads != 0 {
				t.Fatalf("Upload called %d times, want 0", r.storage.uploads)
			}
			if got, _ := r.svc.Get(ctx, "t1", "e1", job.ID); got.Status != state {
				t.Fatalf("status = %s, want unchanged %s", got.Status, state)
			}
		})
	}
}

func TestBuildTwiceStoresOneZip(t *testing.T) {
	ctx := context.Background()
	a, ad := finished("up1", "image/jpeg", uploads.KindPhoto, time.Now(), "x")
	r := newBuildRig(t, []uploads.Upload{a}, nil)
	r.storage.Put(a.Key, ad, a.ContentType)
	job, _ := r.svc.Start(ctx, "t1", "e1")
	if err := r.svc.Build(ctx, job.ID); err != nil {
		t.Fatal(err)
	}
	if err := r.svc.Build(ctx, job.ID); err != nil {
		t.Fatalf("second Build err = %v, want nil", err)
	}
	if r.storage.uploads != 1 {
		t.Fatalf("Upload called %d times, want 1", r.storage.uploads)
	}
}

func TestBuildStreamsTheZipInsteadOfBufferingIt(t *testing.T) {
	ctx := context.Background()
	a, ad := finished("up1", "image/jpeg", uploads.KindPhoto, time.Now(), "streamed")
	r := newBuildRig(t, []uploads.Upload{a}, nil)
	r.storage.Put(a.Key, ad, a.ContentType)
	job, _ := r.svc.Start(ctx, "t1", "e1")
	if err := r.svc.Build(ctx, job.ID); err != nil {
		t.Fatal(err)
	}
	if len(r.storage.readers) != 1 {
		t.Fatalf("Upload called %d times, want 1", len(r.storage.readers))
	}
	switch rd := r.storage.readers[0].(type) {
	case *bytes.Reader, *bytes.Buffer:
		t.Fatalf("Upload got a fully buffered %T, want a streaming reader", rd)
	}
}

func TestStartReturnsListerErrorAndCreatesNoJob(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("db down")
	r := newBuildRig(t, nil, boom)
	if _, err := r.svc.Start(ctx, "t1", "e1"); !errors.Is(err, boom) {
		t.Fatalf("Start err = %v, want %v", err, boom)
	}
	if _, ok, _ := r.repo.ActiveFor(ctx, "e1"); ok {
		t.Fatal("a job was created")
	}
	if len(r.runner.runs()) != 0 {
		t.Fatal("runner ran")
	}
}

func TestBuildNamesEntriesWithTheSharedExtensionMapping(t *testing.T) {
	ctx := context.Background()
	at := time.Date(2026, 12, 9, 18, 5, 7, 0, time.UTC)
	a, ad := finished("up1", "video/quicktime", uploads.KindVideo, at, "mov-bytes")
	b, bd := finished("up2", "image/heic", uploads.KindPhoto, at, "heic-bytes")
	r := newBuildRig(t, []uploads.Upload{a, b}, nil)
	r.storage.Put(a.Key, ad, a.ContentType)
	r.storage.Put(b.Key, bd, b.ContentType)
	job, err := r.svc.Start(ctx, "t1", "e1")
	if err != nil {
		t.Fatal(err)
	}
	if err := r.svc.Build(ctx, job.ID); err != nil {
		t.Fatal(err)
	}
	got := readZip(t, r.storage.FakeStorage, zips.Key("t1", "e1", job.ID))
	for _, name := range []string{"20261209-180507-up1.mov", "20261209-180507-up2.heic"} {
		if _, ok := got[name]; !ok {
			t.Errorf("entry %s missing; entries: %v", name, keys(got))
		}
	}
}

func keys(m map[string][]byte) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}

func TestBuildStoresZipUnderZipsTenantEventJobKey(t *testing.T) {
	ctx := context.Background()
	a, ad := finished("up1", "image/jpeg", uploads.KindPhoto, time.Date(2026, 12, 9, 18, 5, 7, 0, time.UTC), "jpeg-bytes")
	r := newBuildRig(t, []uploads.Upload{a}, nil)
	r.storage.Put(a.Key, ad, a.ContentType)
	job, err := r.svc.Start(ctx, "t1", "e1")
	if err != nil {
		t.Fatal(err)
	}
	if err := r.svc.Build(ctx, job.ID); err != nil {
		t.Fatalf("Build: %v", err)
	}

	got := readZip(t, r.storage.FakeStorage, "zips/t1/e1/"+job.ID+".zip")
	if len(got) != 1 {
		t.Fatalf("ZIP at zips/t1/e1/%s.zip has %d entries, want 1", job.ID, len(got))
	}
}

func TestBuildSetsExpireAtOneDayAfterJobFinishesOrFails(t *testing.T) {
	ctx := context.Background()
	wantExpire := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC) // injected clock 2026-12-10 09:00 + 24h
	a, ad := finished("up1", "image/jpeg", uploads.KindPhoto, time.Date(2026, 12, 9, 18, 5, 7, 0, time.UTC), "x")
	cases := []struct {
		name    string
		listErr error
		status  zips.Status
	}{
		{"ready", nil, zips.StatusReady},
		{"failed", errors.New("list down"), zips.StatusFailed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newBuildRig(t, []uploads.Upload{a}, nil)
			if c.listErr != nil {
				r = newBuildRigFailingBuildList(t, []uploads.Upload{a}, c.listErr)
			}
			r.storage.Put(a.Key, ad, a.ContentType)
			job, err := r.svc.Start(ctx, "t1", "e1")
			if err != nil {
				t.Fatal(err)
			}
			r.svc.Build(ctx, job.ID)
			got, err := r.repo.Get(ctx, "t1", "e1", job.ID)
			if err != nil {
				t.Fatal(err)
			}
			if got.Status != c.status {
				t.Fatalf("status = %s, want %s", got.Status, c.status)
			}
			if !got.ExpireAt.Equal(wantExpire) {
				t.Errorf("ExpireAt = %v, want %v", got.ExpireAt, wantExpire)
			}
		})
	}
}
