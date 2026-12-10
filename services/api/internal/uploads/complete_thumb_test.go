package uploads_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"eventsnap/api/internal/accounts"
	"eventsnap/api/internal/uploads"
)

// spyStorage records the thumbnail keys Complete touches through the Storage port.
type spyStorage struct {
	*uploads.FakeStorage
	mu    sync.Mutex
	calls []string // "head:<key>", "read:<key>", "delete:<key>" for thumbs/ keys only
	// errors injected for thumbs/ keys only
	headErr, readErr, deleteErr error
}

// failingSetThumbKeyRepo makes SetThumbKey fail; everything else is the wrapped repo.
type failingSetThumbKeyRepo struct {
	uploads.Repo
	err error
}

func (r failingSetThumbKeyRepo) SetThumbKey(context.Context, string, string, string) error {
	return r.err
}

func (s *spyStorage) note(op, key string) {
	if strings.HasPrefix(key, "thumbs/") {
		s.mu.Lock()
		s.calls = append(s.calls, op+":"+key)
		s.mu.Unlock()
	}
}

func (s *spyStorage) Head(ctx context.Context, key string) (uploads.Object, error) {
	s.note("head", key)
	if s.headErr != nil && strings.HasPrefix(key, "thumbs/") {
		return uploads.Object{}, s.headErr
	}
	return s.FakeStorage.Head(ctx, key)
}

func (s *spyStorage) ReadHead(ctx context.Context, key string, n int) ([]byte, error) {
	s.note("read", key)
	if s.readErr != nil && strings.HasPrefix(key, "thumbs/") {
		return nil, s.readErr
	}
	return s.FakeStorage.ReadHead(ctx, key, n)
}

func (s *spyStorage) Delete(ctx context.Context, key string) error {
	s.note("delete", key)
	if s.deleteErr != nil && strings.HasPrefix(key, "thumbs/") {
		return s.deleteErr
	}
	return s.FakeStorage.Delete(ctx, key)
}

func (s *spyStorage) thumbCalls() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.calls...)
}

// withSpy swaps the harness service for one whose storage is a spy over the same fake.
func (h *harness) withSpy() *spyStorage {
	spy := &spyStorage{FakeStorage: h.storage}
	free := accounts.Entitlements{PhotosPerGuest: 20, VideosPerGuest: 5, PhotoMaxMB: 15, VideoMaxMB: 50, EventCapGB: 5}
	n := 0
	h.svc = uploads.New(spy, h.repo, h.events, h.guests, fakeEnts{free}, h.counter, h.estore,
		func() time.Time { return fixedNow }, func() string { n++; return "up" + string(rune('0'+n)) })
	return spy
}

func thumbKeyOf(id string) string { return "thumbs/tenants/t1/events/e1/" + id + ".jpg" }

func (h *harness) thumbExists(id string) bool {
	_, err := h.storage.Head(context.Background(), thumbKeyOf(id))
	return err == nil
}

func TestCompleteRecordsThumbKeyWhenThumbnailIsAValidJPEG(t *testing.T) {
	h := newHarness()
	tk := h.beginAndPut(t, uploads.KindPhoto, "image/jpeg", 3*mib, body(jpegHead, 2*mib))
	thumbKey := "thumbs/tenants/t1/events/e1/" + tk.UploadID + ".jpg"
	h.storage.Put(thumbKey, body(jpegHead, 30*1024), "image/jpeg")

	up, err := h.complete(tk.UploadID)
	if err != nil {
		t.Fatal(err)
	}
	if up.Status != uploads.StatusReady {
		t.Errorf("status = %q, want ready", up.Status)
	}
	if up.ThumbKey != thumbKey {
		t.Errorf("ThumbKey = %q, want %q", up.ThumbKey, thumbKey)
	}
	if up.SizeBytes != 2*mib {
		t.Errorf("SizeBytes = %d, want the original's %d", up.SizeBytes, 2*mib)
	}
	if len(h.counter.calls) != 1 || h.counter.calls[0] != uploads.KindPhoto {
		t.Errorf("counter calls = %v, want one photo", h.counter.calls)
	}
	if len(h.estore.deltas) != 1 || h.estore.deltas[0] != 2*mib {
		t.Errorf("AddStorage deltas = %v, want [%d] (original only)", h.estore.deltas, 2*mib)
	}
}

func TestCompleteWithoutThumbnailIsReadyWithNoThumbKeyAndNoDelete(t *testing.T) {
	h := newHarness()
	spy := h.withSpy()
	tk := h.beginAndPut(t, uploads.KindPhoto, "image/jpeg", mib, body(jpegHead, mib))

	up, err := h.complete(tk.UploadID)
	if err != nil {
		t.Fatal(err)
	}
	if up.Status != uploads.StatusReady || up.ThumbKey != "" {
		t.Errorf("upload = %+v, want ready with empty ThumbKey", up)
	}
	for _, c := range spy.thumbCalls() {
		if strings.HasPrefix(c, "delete:") {
			t.Errorf("unexpected %s for a missing thumbnail", c)
		}
	}
	if len(spy.thumbCalls()) == 0 {
		t.Error("thumbnail was never checked (no HEAD of the thumb key)")
	}
}

func TestCompleteDropsBadThumbnailsButKeepsTheUploadReady(t *testing.T) {
	cases := []struct {
		name string
		data []byte
	}{
		{"too big (204801 bytes)", body(jpegHead, 204801)},
		{"not a JPEG", body(pngHead, 30*1024)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness()
			tk := h.beginAndPut(t, uploads.KindPhoto, "image/jpeg", 3*mib, body(jpegHead, 2*mib))
			h.storage.Put(thumbKeyOf(tk.UploadID), c.data, "image/jpeg")

			up, err := h.complete(tk.UploadID)
			if err != nil {
				t.Fatal(err)
			}
			if up.Status != uploads.StatusReady || up.ThumbKey != "" {
				t.Errorf("upload = %+v, want ready with empty ThumbKey", up)
			}
			if h.thumbExists(tk.UploadID) {
				t.Error("bad thumbnail object was not deleted")
			}
			if !h.objectExists(tk.UploadID) {
				t.Error("original must stay")
			}
			if len(h.estore.deltas) != 1 || h.estore.deltas[0] != 2*mib {
				t.Errorf("AddStorage deltas = %v, want [%d] (original only)", h.estore.deltas, 2*mib)
			}
		})
	}
}

func TestCompleteOfAVideoNeverChecksAThumbnail(t *testing.T) {
	h := newHarness()
	spy := h.withSpy()
	tk := h.beginAndPut(t, uploads.KindVideo, "video/mp4", mib, body(mp4Head, mib))

	up, err := h.complete(tk.UploadID)
	if err != nil {
		t.Fatal(err)
	}
	if up.Status != uploads.StatusReady || up.ThumbKey != "" {
		t.Errorf("upload = %+v, want ready with empty ThumbKey", up)
	}
	if got := spy.thumbCalls(); len(got) != 0 {
		t.Errorf("thumbnail calls for a video = %v, want none", got)
	}
}

func TestCompleteRetriedAfterReadyKeepsThumbKeyAndTouchesNothing(t *testing.T) {
	h := newHarness()
	spy := h.withSpy()
	tk := h.beginAndPut(t, uploads.KindPhoto, "image/jpeg", mib, body(jpegHead, mib))
	h.storage.Put(thumbKeyOf(tk.UploadID), body(jpegHead, 30*1024), "image/jpeg")
	if _, err := h.complete(tk.UploadID); err != nil {
		t.Fatal(err)
	}
	before := len(spy.thumbCalls())

	up, err := h.complete(tk.UploadID)
	if err != nil {
		t.Fatal(err)
	}
	if up.ThumbKey != thumbKeyOf(tk.UploadID) {
		t.Errorf("ThumbKey after retry = %q, want %q", up.ThumbKey, thumbKeyOf(tk.UploadID))
	}
	if !h.thumbExists(tk.UploadID) {
		t.Error("retry deleted the good thumbnail")
	}
	if after := spy.thumbCalls(); len(after) != before {
		t.Errorf("retry touched the thumbnail again: %v", after[before:])
	}
}

func TestCompleteNeverFailsBecauseOfAThumbnailStepError(t *testing.T) {
	boom := errors.New("storage unavailable")
	cases := []struct {
		name  string
		thumb []byte
		setup func(spy *spyStorage, h *harness)
	}{
		{"HEAD of the thumbnail fails", body(jpegHead, 30*1024), func(spy *spyStorage, _ *harness) { spy.headErr = boom }},
		{"reading the thumbnail's first bytes fails", body(jpegHead, 30*1024), func(spy *spyStorage, _ *harness) { spy.readErr = boom }},
		{"deleting a bad thumbnail fails", body(pngHead, 30*1024), func(spy *spyStorage, _ *harness) { spy.deleteErr = boom }},
		{"recording the thumb key fails", body(jpegHead, 30*1024), func(_ *spyStorage, h *harness) {
			h.repo = failingSetThumbKeyRepo{Repo: h.repo, err: boom}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness()
			spy := h.withSpy()
			c.setup(spy, h)
			if _, bad := h.repo.(failingSetThumbKeyRepo); bad {
				free := accounts.Entitlements{PhotosPerGuest: 20, VideosPerGuest: 5, PhotoMaxMB: 15, VideoMaxMB: 50, EventCapGB: 5}
				n := 0
				h.svc = uploads.New(spy, h.repo, h.events, h.guests, fakeEnts{free}, h.counter, h.estore,
					func() time.Time { return fixedNow }, func() string { n++; return "up" + string(rune('0'+n)) })
			}
			tk := h.beginAndPut(t, uploads.KindPhoto, "image/jpeg", mib, body(jpegHead, mib))
			h.storage.Put(thumbKeyOf(tk.UploadID), c.thumb, "image/jpeg")

			up, err := h.complete(tk.UploadID)
			if err != nil {
				t.Fatalf("Complete = %v, want nil", err)
			}
			if up.Status != uploads.StatusReady || up.ThumbKey != "" {
				t.Errorf("upload = %+v, want ready with empty ThumbKey", up)
			}
		})
	}
}
