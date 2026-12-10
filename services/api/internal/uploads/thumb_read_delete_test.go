package uploads_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"eventsnap/api/internal/uploads"
)

// seedWithThumb seeds a ready photo whose thumbnail was accepted, with both objects in storage.
func (h *harness) seedWithThumb(t *testing.T, id string) string {
	t.Helper()
	h.seedWithObject(t, id, uploads.StatusReady)
	key := thumbKeyOf(id)
	h.storage.Put(key, body(jpegHead, 30*1024), "image/jpeg")
	if err := h.repo.SetThumbKey(context.Background(), "e1", id, key); err != nil {
		t.Fatal(err)
	}
	return key
}

func TestListSignsThumbURLForTheThumbnailWhenTheUploadHasOne(t *testing.T) {
	h := newHarness()
	thumb := h.seedWithThumb(t, "with")
	h.seed(t, "without", uploads.KindPhoto, uploads.StatusReady, 0)

	p, err := h.list(uploads.ListFilter{})
	if err != nil || len(p.Items) != 2 {
		t.Fatalf("List = %+v, %v", p, err)
	}
	ctx := context.Background()
	wantThumb, _ := h.storage.PresignGet(ctx, thumb, 15*time.Minute, "")
	wantOrig, _ := h.storage.PresignGet(ctx, "tenants/t1/events/e1/with/original", 15*time.Minute, "")
	wantPlain, _ := h.storage.PresignGet(ctx, "tenants/t1/events/e1/without/original", 15*time.Minute, "")
	for _, it := range p.Items {
		switch it.ID {
		case "with":
			if it.ThumbURL != wantThumb {
				t.Errorf("ThumbURL = %q, want the thumbnail's signed link %q", it.ThumbURL, wantThumb)
			}
			if it.URL != wantOrig {
				t.Errorf("URL = %q, want the original's signed link %q", it.URL, wantOrig)
			}
		case "without":
			if it.ThumbURL != wantPlain || it.URL != wantPlain {
				t.Errorf("no thumbnail: ThumbURL = %q, URL = %q, want both %q", it.ThumbURL, it.URL, wantPlain)
			}
		}
	}
}

func TestDeleteRemovesTheThumbnailTooButGivesBackOnlyTheOriginalsBytes(t *testing.T) {
	h := newHarness()
	h.seedWithThumb(t, "u1")

	if err := h.del("t1", "e1", "u1"); err != nil {
		t.Fatal(err)
	}
	if h.objectExists("u1") {
		t.Error("original must be removed")
	}
	if h.thumbExists("u1") {
		t.Error("thumbnail must be removed")
	}
	if len(h.estore.removed) != 1 || h.estore.removed[0] != 100 {
		t.Errorf("RemoveStorage calls = %v, want [100] (original only)", h.estore.removed)
	}
}

func TestDeleteSucceedsEvenWhenTheThumbnailDeleteFails(t *testing.T) {
	h := newHarness()
	spy := h.withSpy()
	spy.deleteErr = errors.New("storage down") // fails for thumbs/ keys only
	h.seedWithThumb(t, "u1")

	if err := h.del("t1", "e1", "u1"); err != nil {
		t.Fatalf("Delete = %v, want nil", err)
	}
	if got := h.statusOf(t, "u1"); got != uploads.StatusDeleted {
		t.Errorf("status = %q, want deleted", got)
	}
	if h.objectExists("u1") {
		t.Error("original must still be removed")
	}
}
