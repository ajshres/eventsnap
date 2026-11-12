package zips_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"eventsnap/api/internal/events"
	"eventsnap/api/internal/uploads"
	"eventsnap/api/internal/zips"
)

// Interface under test (package zips): NewInProcessRunner(build func(ctx, jobID) error) Runner.

func TestInProcessRunnerRunReturnsImmediatelyEvenWhenBuildBlocks(t *testing.T) {
	release := make(chan struct{})
	started := make(chan string, 1)
	r := zips.NewInProcessRunner(func(_ context.Context, id string) error {
		started <- id
		<-release
		return nil
	})
	returned := make(chan struct{})
	go func() { r.Run("job1"); close(returned) }()
	select {
	case <-returned:
	case <-time.After(time.Second):
		t.Fatal("Run blocked on the build")
	}
	select {
	case id := <-started:
		if id != "job1" {
			t.Fatalf("build got %q, want job1", id)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("build never started")
	}
	close(release)
}

func TestInProcessRunnerBuildsStartedJobUntilGetReportsReady(t *testing.T) {
	ctx := context.Background()
	a, ad := finished("up1", "image/jpeg", uploads.KindPhoto, time.Date(2026, 12, 9, 18, 5, 7, 0, time.UTC), "bytes")
	repo := zips.NewMemoryRepo()
	st := &recStorage{FakeStorage: uploads.NewFakeStorage(), repo: repo}
	st.Put(a.Key, ad, a.ContentType)
	ev := fakeEvents{byID: map[string]events.Event{"e1": {ID: "e1", TenantID: "t1", Slug: "anita-ram-wedding"}}}
	var svc *zips.Service
	runner := zips.NewInProcessRunner(func(c context.Context, id string) error { return svc.Build(c, id) })
	n := 0
	svc = zips.New(st, repo, ev, listUploads{list: []uploads.Upload{a}}, runner,
		func() time.Time { return time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC) },
		func() string { n++; return fmt.Sprintf("job%d", n) })

	job, err := svc.Start(ctx, "t1", "e1")
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		got, err := svc.Get(ctx, "t1", "e1", job.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.Status == zips.StatusReady {
			if got.URL == "" {
				t.Fatal("ready job has no link")
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("job still %s after 2s", got.Status)
		}
		time.Sleep(5 * time.Millisecond)
	}
}
