package uploads_test

import (
	"context"
	"testing"
	"time"

	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/events"
	"eventsnap/api/internal/uploads"
)

type fakeCounter struct{ calls, released []uploads.Kind }

func (f *fakeCounter) Reserve(_ context.Context, _, _ string, k uploads.Kind, _ int) error {
	f.calls = append(f.calls, k)
	return nil
}

func (f *fakeCounter) Release(_ context.Context, _, _ string, k uploads.Kind) error {
	f.released = append(f.released, k)
	return nil
}

type fakeEventStorage struct{ deltas, removed []int64 }

func (f *fakeEventStorage) AddStorageWithinCap(_ context.Context, _, _ string, d, _ int64) error {
	f.deltas = append(f.deltas, d)
	return nil
}

func (f *fakeEventStorage) RemoveStorage(_ context.Context, _, _ string, n int64) error {
	f.removed = append(f.removed, n)
	return nil
}

var (
	jpegHead = []byte{0xFF, 0xD8, 0xFF, 0xE0, 0, 0x10, 'J', 'F', 'I', 'F', 0, 1, 1, 0, 0, 1}
	pngHead  = []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A, 0, 0, 0, 0x0D, 'I', 'H', 'D', 'R'}
	webpHead = []byte("RIFF\x10\x00\x00\x00WEBPVP8 ")
	heicHead = []byte("\x00\x00\x00\x18ftypheic\x00\x00\x00\x00")
	mp4Head  = []byte("\x00\x00\x00\x18ftypisom\x00\x00\x02\x00")
	movHead  = []byte("\x00\x00\x00\x14ftypqt  \x00\x00\x00\x00")
	webmHead = []byte{0x1A, 0x45, 0xDF, 0xA3, 0x9F, 0x42, 0x86, 0x81, 1, 0x42, 0xF7, 0x81, 1, 0x42, 0xF2, 0x81}
	htmlHead = []byte("<html><body>hello</body></html>")
)

// body pads head to size bytes.
func body(head []byte, size int64) []byte {
	b := make([]byte, size)
	copy(b, head)
	return b
}

// beginAndPut runs Begin declaring `declared` bytes, then simulates the browser uploading data.
func (h *harness) beginAndPut(t *testing.T, kind uploads.Kind, ct string, declared int64, data []byte) uploads.Ticket {
	t.Helper()
	tk, err := h.begin(kind, ct, declared)
	if err != nil {
		t.Fatal(err)
	}
	h.storage.Put("tenants/t1/events/e1/"+tk.UploadID+"/original", data, ct)
	return tk
}

func (h *harness) complete(id string) (uploads.Upload, error) {
	return h.svc.Complete(context.Background(), slug, device, id)
}

func (h *harness) objectExists(id string) bool {
	_, err := h.storage.Head(context.Background(), "tenants/t1/events/e1/"+id+"/original")
	return err == nil
}

func TestCompleteMarksUploadReadyAndCounts(t *testing.T) {
	h := newHarness()
	tk := h.beginAndPut(t, uploads.KindPhoto, "image/jpeg", 3*mib, body(jpegHead, 2*mib))
	up, err := h.complete(tk.UploadID)
	if err != nil {
		t.Fatal(err)
	}
	if up.Status != uploads.StatusReady || up.SizeBytes != 2*mib {
		t.Errorf("upload = %+v, want ready with SizeBytes %d", up, 2*mib)
	}
	if len(h.counter.calls) != 1 || h.counter.calls[0] != uploads.KindPhoto {
		t.Errorf("counter calls = %v, want one photo", h.counter.calls)
	}
	if len(h.estore.deltas) != 1 || h.estore.deltas[0] != 2*mib {
		t.Errorf("AddStorage deltas = %v, want [%d]", h.estore.deltas, 2*mib)
	}
}

func TestCompleteTwiceIsIdempotent(t *testing.T) {
	h := newHarness()
	tk := h.beginAndPut(t, uploads.KindPhoto, "image/jpeg", mib, body(jpegHead, mib))
	if _, err := h.complete(tk.UploadID); err != nil {
		t.Fatal(err)
	}
	up, err := h.complete(tk.UploadID)
	if err != nil {
		t.Fatal(err)
	}
	if up.Status != uploads.StatusReady {
		t.Errorf("status = %q, want ready", up.Status)
	}
	if len(h.counter.calls) != 1 || len(h.estore.deltas) != 1 {
		t.Errorf("counted twice: counter %v, storage %v", h.counter.calls, h.estore.deltas)
	}
}

func TestCompleteHidesUnknownAndOthersUploads(t *testing.T) {
	h := newHarness()
	tk := h.beginAndPut(t, uploads.KindPhoto, "image/jpeg", mib, body(jpegHead, mib))
	_, err := h.complete("nope")
	wantCode(t, err, apperr.NotFound)
	_, err = h.svc.Complete(context.Background(), slug, "other-device", tk.UploadID)
	wantCode(t, err, apperr.NotFound)
	if len(h.counter.calls) != 0 {
		t.Error("must not count")
	}
}

func TestCompleteWithoutObjectIsNotUploaded(t *testing.T) {
	h := newHarness()
	tk, err := h.begin(uploads.KindPhoto, "image/jpeg", mib)
	if err != nil {
		t.Fatal(err)
	}
	_, err = h.complete(tk.UploadID)
	wantCode(t, err, apperr.NotUploaded)
}

func TestCompleteRejectsTooLargeObjects(t *testing.T) {
	cases := []struct {
		name     string
		kind     uploads.Kind
		ct       string
		head     []byte
		declared int64
		actual   int64
	}{
		{"above declared", uploads.KindPhoto, "image/jpeg", jpegHead, mib, mib + 1},
		{"above photo limit", uploads.KindPhoto, "image/jpeg", jpegHead, 15 * mib, 16 * mib},
		{"above video limit", uploads.KindVideo, "video/mp4", mp4Head, 50 * mib, 51 * mib},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness()
			tk := h.beginAndPut(t, c.kind, c.ct, c.declared, body(c.head, c.actual))
			_, err := h.complete(tk.UploadID)
			wantCode(t, err, apperr.FileTooLarge)
			if h.objectExists(tk.UploadID) {
				t.Error("object must be deleted")
			}
			_, err = h.complete(tk.UploadID)
			wantCode(t, err, apperr.NotFound)
			if len(h.counter.calls) != 0 || len(h.estore.deltas) != 0 {
				t.Error("must not count")
			}
		})
	}
}

func TestCompleteChecksMagicBytes(t *testing.T) {
	rejected := []struct {
		name string
		kind uploads.Kind
		ct   string
		head []byte
	}{
		{"jpeg declared, png bytes", uploads.KindPhoto, "image/jpeg", pngHead},
		{"png declared, html bytes", uploads.KindPhoto, "image/png", htmlHead},
		{"mp4 declared, jpeg bytes", uploads.KindVideo, "video/mp4", jpegHead},
	}
	for _, c := range rejected {
		t.Run("rejects "+c.name, func(t *testing.T) {
			h := newHarness()
			tk := h.beginAndPut(t, c.kind, c.ct, mib, body(c.head, 1024))
			_, err := h.complete(tk.UploadID)
			wantCode(t, err, apperr.FileTypeNotAllowed)
			if h.objectExists(tk.UploadID) {
				t.Error("object must be deleted")
			}
			if len(h.counter.calls) != 0 {
				t.Error("must not count")
			}
		})
	}
	accepted := []struct {
		name string
		kind uploads.Kind
		ct   string
		head []byte
	}{
		{"jpeg", uploads.KindPhoto, "image/jpeg", jpegHead},
		{"png", uploads.KindPhoto, "image/png", pngHead},
		{"webp", uploads.KindPhoto, "image/webp", webpHead},
		{"heic", uploads.KindPhoto, "image/heic", heicHead},
		{"mp4", uploads.KindVideo, "video/mp4", mp4Head},
		{"quicktime", uploads.KindVideo, "video/quicktime", movHead},
		{"webm", uploads.KindVideo, "video/webm", webmHead},
	}
	for _, c := range accepted {
		t.Run("accepts "+c.name, func(t *testing.T) {
			h := newHarness()
			tk := h.beginAndPut(t, c.kind, c.ct, mib, body(c.head, 1024))
			up, err := h.complete(tk.UploadID)
			if err != nil {
				t.Fatal(err)
			}
			if up.Status != uploads.StatusReady {
				t.Errorf("status = %q", up.Status)
			}
		})
	}
}

func TestCompleteGraceAfterWindowCloses(t *testing.T) {
	cases := []struct {
		name  string
		after time.Duration
		want  apperr.Code
	}{
		{"within the 15 minute ticket", 14 * time.Minute, ""},
		{"after the ticket expired", 16 * time.Minute, apperr.WindowClosed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness()
			tk := h.beginAndPut(t, uploads.KindPhoto, "image/jpeg", mib, body(jpegHead, mib))
			h.events.status = events.PublicClosed
			*h.clock = fixedNow.Add(c.after)
			_, err := h.complete(tk.UploadID)
			if c.want == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			wantCode(t, err, c.want)
		})
	}
}

func TestCompleteRechecksEventCapWithActualSize(t *testing.T) {
	h := newHarness()
	counter := newLimitedCounter()
	estore := &cappedStorage{used: 5*gib - mib} // another upload filled the event meanwhile
	svc := serviceWith(h, counter, estore)
	tk := beginAndPutWith(t, h, svc, 2*mib)
	_, err := svc.Complete(context.Background(), slug, device, tk.UploadID)
	wantCode(t, err, apperr.EventFull)
	if h.objectExists(tk.UploadID) {
		t.Error("object must be deleted")
	}
	if up, _ := h.repo.Get(context.Background(), "e1", tk.UploadID); up.Status == uploads.StatusReady {
		t.Error("upload must not be ready")
	}
	if got := counter.photoCount("e1", device); got != 0 {
		t.Errorf("guest used count = %d, want 0", got)
	}
	if estore.usedBytes() != 5*gib-mib || estore.adds != 0 {
		t.Errorf("storage = %d bytes, %d adds; want unchanged", estore.usedBytes(), estore.adds)
	}
}
