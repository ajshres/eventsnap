package zips_test

import (
	"bytes"
	"context"
	"testing"
	"time"

	"eventsnap/api/internal/uploads"
	"eventsnap/api/internal/zips"
)

// Requirements: FR-C7, ADR 0020.
//
// Interface these tests define (package zips):
//
//	(*Service).StartSelected(ctx, tenantID, eventID string, uploadIDs []string) (Job, error)
//
// Start keeps meaning the whole event. A job started for a selection remembers it,
// so Build zips only those uploads and Job.FileCount / TotalBytes cover only them.

func TestStartSelectedBuildsZipOfOnlyTheChosenUploads(t *testing.T) {
	ctx := context.Background()
	at := time.Date(2026, 12, 9, 18, 5, 7, 0, time.UTC)
	a, ad := finished("up1", "image/jpeg", uploads.KindPhoto, at, "first-bytes")
	b, bd := finished("up2", "image/png", uploads.KindPhoto, at, "second-bytes-longer")
	c, cd := finished("up3", "video/mp4", uploads.KindVideo, at, "third")
	r := newBuildRig(t, []uploads.Upload{a, b, c}, nil)
	r.storage.Put(a.Key, ad, a.ContentType)
	r.storage.Put(b.Key, bd, b.ContentType)
	r.storage.Put(c.Key, cd, c.ContentType)

	job, err := r.svc.StartSelected(ctx, "t1", "e1", []string{"up1", "up3"})
	if err != nil {
		t.Fatalf("StartSelected: %v", err)
	}
	if job.FileCount != 2 || job.TotalBytes != int64(len(ad)+len(cd)) {
		t.Fatalf("FileCount, TotalBytes = %d, %d; want 2, %d", job.FileCount, job.TotalBytes, len(ad)+len(cd))
	}
	if err := r.svc.Build(ctx, job.ID); err != nil {
		t.Fatalf("Build: %v", err)
	}

	got := readZip(t, r.storage.FakeStorage, zips.Key("t1", "e1", job.ID))
	want := map[string][]byte{
		"20261209-180507-up1.jpg": ad,
		"20261209-180507-up3.mp4": cd,
	}
	if len(got) != len(want) {
		t.Fatalf("entries = %v, want exactly %d", keys(got), len(want))
	}
	for name, data := range want {
		if !bytes.Equal(got[name], data) {
			t.Errorf("entry %s = %q, want %q", name, got[name], data)
		}
	}
}
