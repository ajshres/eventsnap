package uploads_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"eventsnap/api/internal/accounts"
	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/uploads"
)

func (h *harness) seedWithObject(t *testing.T, id string, st uploads.Status) {
	t.Helper()
	h.seed(t, id, uploads.KindPhoto, st, 1)
	h.storage.Put("tenants/t1/events/e1/"+id+"/original", body(jpegHead, 100), "image/jpeg")
}

func (h *harness) del(tenant, event, id string) error {
	return h.svc.Delete(context.Background(), tenant, event, id)
}

func TestDeleteRemovesAReadyOrHiddenUploadAndGivesBackStorageButNotTheAllowance(t *testing.T) {
	for _, st := range []uploads.Status{uploads.StatusReady, uploads.StatusHidden} {
		t.Run(string(st), func(t *testing.T) {
			h := newHarness()
			h.seedWithObject(t, "u1", st)
			h.seedWithObject(t, "keep", uploads.StatusReady)

			if err := h.del("t1", "e1", "u1"); err != nil {
				t.Fatal(err)
			}
			if got := h.statusOf(t, "u1"); got != uploads.StatusDeleted {
				t.Errorf("status = %q, want deleted", got)
			}
			if h.objectExists("u1") {
				t.Error("object must be removed from storage")
			}
			if !h.objectExists("keep") {
				t.Error("another upload's object must stay")
			}
			if len(h.estore.removed) != 1 || h.estore.removed[0] != 100 {
				t.Errorf("RemoveStorage calls = %v, want [100]", h.estore.removed)
			}
			if len(h.counter.released) != 0 {
				t.Errorf("guest allowance given back (%v); a deleted upload must stay counted against the guest", h.counter.released)
			}
			p, err := h.list(uploads.ListFilter{})
			if err != nil {
				t.Fatal(err)
			}
			if got := ids(p.Items); got != "keep" {
				t.Errorf("List after delete = %q, want keep", got)
			}
			wantCode(t, h.del("t1", "e1", "u1"), apperr.NotFound)
			if len(h.estore.removed) != 1 {
				t.Errorf("second Delete gave storage back again: %v", h.estore.removed)
			}
		})
	}
}

func TestDeleteOfAnythingElseIsNotFound(t *testing.T) {
	cases := []struct {
		name, tenant, event, id string
		st                      uploads.Status
	}{
		{"pending", "t1", "e1", "u1", uploads.StatusPending},
		{"completing", "t1", "e1", "u1", uploads.StatusCompleting},
		{"unknown upload", "t1", "e1", "nope", uploads.StatusReady},
		{"another tenant", "t2", "e1", "u1", uploads.StatusReady},
		{"another event", "t1", "e2", "u1", uploads.StatusReady},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness()
			h.seedWithObject(t, "u1", c.st)
			wantCode(t, h.del(c.tenant, c.event, c.id), apperr.NotFound)
			if got := h.statusOf(t, "u1"); got != c.st {
				t.Errorf("status = %q, want unchanged %q", got, c.st)
			}
			if !h.objectExists("u1") || len(h.estore.removed) != 0 {
				t.Error("a refused Delete touched storage")
			}
		})
	}
}

type failingDelete struct{ uploads.Storage }

func (failingDelete) Delete(context.Context, string) error { return errors.New("storage down") }

// The row is marked deleted first, so a failing object delete leaves at worst an orphan
// object (swept later), never a ready row pointing at a missing object. Delete reports
// success because the upload is gone for the host and a retry would be NotFound.
func TestDeleteStillDeletesTheUploadWhenRemovingTheObjectFails(t *testing.T) {
	h := newHarness()
	h.seedWithObject(t, "u1", uploads.StatusReady)
	free := accounts.Entitlements{PhotosPerGuest: 20, VideosPerGuest: 5, PhotoMaxMB: 15, VideoMaxMB: 50, EventCapGB: 5}
	svc := uploads.New(failingDelete{h.storage}, h.repo, h.events, h.guests, fakeEnts{free}, h.counter, h.estore,
		func() time.Time { return fixedNow }, func() string { return "x" })

	if err := svc.Delete(context.Background(), "t1", "e1", "u1"); err != nil {
		t.Fatalf("Delete = %v, want nil", err)
	}
	if got := h.statusOf(t, "u1"); got != uploads.StatusDeleted {
		t.Errorf("status = %q, want deleted", got)
	}
	if len(h.estore.removed) != 1 || h.estore.removed[0] != 100 {
		t.Errorf("RemoveStorage calls = %v, want [100]", h.estore.removed)
	}
}

type failOnceRemoveStorage struct {
	uploads.EventStorage
	failed bool
}

func (f *failOnceRemoveStorage) RemoveStorage(ctx context.Context, tenantID, eventID string, n int64) error {
	if !f.failed {
		f.failed = true
		return errors.New("db down")
	}
	return f.EventStorage.RemoveStorage(ctx, tenantID, eventID, n)
}

// A failed RemoveStorage must not leave the row deleted with its bytes still counted:
// the retry must succeed and give the storage back exactly once.
func TestDeleteRetryAfterRemoveStorageFailsGivesStorageBackOnce(t *testing.T) {
	h := newHarness()
	h.seedWithObject(t, "u1", uploads.StatusReady)
	free := accounts.Entitlements{PhotosPerGuest: 20, VideosPerGuest: 5, PhotoMaxMB: 15, VideoMaxMB: 50, EventCapGB: 5}
	svc := uploads.New(h.storage, h.repo, h.events, h.guests, fakeEnts{free}, h.counter, &failOnceRemoveStorage{EventStorage: h.estore},
		func() time.Time { return fixedNow }, func() string { return "x" })
	ctx := context.Background()

	if err := svc.Delete(ctx, "t1", "e1", "u1"); err == nil {
		t.Fatal("first Delete = nil, want the RemoveStorage error")
	}
	if err := svc.Delete(ctx, "t1", "e1", "u1"); err != nil {
		t.Fatalf("retry Delete = %v, want success", err)
	}
	if len(h.estore.removed) != 1 || h.estore.removed[0] != 100 {
		t.Errorf("RemoveStorage given back = %v, want exactly [100]", h.estore.removed)
	}
	if got := h.statusOf(t, "u1"); got != uploads.StatusDeleted {
		t.Errorf("status = %q, want deleted", got)
	}
	p, err := h.list(uploads.ListFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(p.Items); got != "" {
		t.Errorf("List after delete = %q, want empty", got)
	}
}

func (h *harness) download(tenant, event, id string) (string, error) {
	return h.svc.DownloadURL(context.Background(), tenant, event, id)
}

// The download name is "<event slug>-<upload id>.<ext>"; jpeg gives jpg and mp4 gives mp4.
func TestDownloadURLIsAnAttachmentLinkNamedAfterTheEventAndUpload(t *testing.T) {
	cases := []struct {
		name string
		kind uploads.Kind
		st   uploads.Status
		file string
	}{
		{"ready photo", uploads.KindPhoto, uploads.StatusReady, "anna-and-ravi-u1.jpg"},
		{"hidden photo", uploads.KindPhoto, uploads.StatusHidden, "anna-and-ravi-u1.jpg"},
		{"ready video", uploads.KindVideo, uploads.StatusReady, "anna-and-ravi-u1.mp4"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness()
			h.seed(t, "u1", c.kind, c.st, 1)
			got, err := h.download("t1", "e1", "u1")
			if err != nil {
				t.Fatal(err)
			}
			want, _ := h.storage.PresignGet(context.Background(), "tenants/t1/events/e1/u1/original", 15*time.Minute, c.file)
			if got != want {
				t.Errorf("url = %q, want %q", got, want)
			}
		})
	}
}

func TestDownloadURLOfAnythingElseIsNotFound(t *testing.T) {
	cases := []struct {
		name, tenant, event, id string
		st                      uploads.Status
	}{
		{"pending", "t1", "e1", "u1", uploads.StatusPending},
		{"completing", "t1", "e1", "u1", uploads.StatusCompleting},
		{"deleted", "t1", "e1", "u1", uploads.StatusDeleted},
		{"unknown upload", "t1", "e1", "nope", uploads.StatusReady},
		{"another tenant", "t2", "e1", "u1", uploads.StatusReady},
		{"another event", "t1", "e2", "u1", uploads.StatusReady},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness()
			h.seed(t, "u1", uploads.KindPhoto, c.st, 1)
			url, err := h.download(c.tenant, c.event, c.id)
			wantCode(t, err, apperr.NotFound)
			if url != "" {
				t.Errorf("url = %q, want empty", url)
			}
		})
	}
}

func TestCompleteRetryOfAnUploadTheHostHidIsDoneAndStaysHidden(t *testing.T) {
	h := newHarness()
	tk := h.beginAndPut(t, uploads.KindPhoto, "image/jpeg", mib, body(jpegHead, mib))
	if _, err := h.complete(tk.UploadID); err != nil {
		t.Fatal(err)
	}
	if _, err := h.setHidden("t1", "e1", tk.UploadID, true); err != nil {
		t.Fatal(err)
	}
	up, err := h.complete(tk.UploadID)
	if err != nil {
		t.Fatalf("Complete retry on a hidden upload = %v, want success", err)
	}
	if up.ID != tk.UploadID || up.Status != uploads.StatusHidden {
		t.Errorf("returned %+v, want the hidden upload", up)
	}
	if got := h.statusOf(t, tk.UploadID); got != uploads.StatusHidden {
		t.Errorf("stored status = %q, want hidden", got)
	}
	if len(h.counter.calls) != 1 || len(h.estore.deltas) != 1 {
		t.Errorf("retry counted again: counter %v, storage %v", h.counter.calls, h.estore.deltas)
	}
}
