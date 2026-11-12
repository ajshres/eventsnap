package uploads_test

import (
	"context"
	"strings"
	"testing"

	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/uploads"
)

func (h *harness) setHidden(tenant, event, id string, hidden bool) (uploads.GalleryItem, error) {
	return h.svc.SetHidden(context.Background(), tenant, event, id, hidden)
}

func (h *harness) statusOf(t *testing.T, id string) uploads.Status {
	t.Helper()
	u, err := h.repo.Get(context.Background(), "e1", id)
	if err != nil {
		t.Fatal(err)
	}
	return u.Status
}

func TestSetHiddenHidesAReadyUploadAndShowsItAgain(t *testing.T) {
	h := newHarness()
	h.seed(t, "u1", uploads.KindPhoto, uploads.StatusReady, 1)

	it, err := h.setHidden("t1", "e1", "u1", true)
	if err != nil {
		t.Fatal(err)
	}
	if it.ID != "u1" || !it.Hidden || it.Kind != uploads.KindPhoto || it.SizeBytes != 100 ||
		!strings.Contains(it.URL, "expires=900") || it.ThumbURL == "" {
		t.Errorf("hidden item = %+v", it)
	}
	if got := h.statusOf(t, "u1"); got != uploads.StatusHidden {
		t.Errorf("status = %q, want hidden", got)
	}

	it, err = h.setHidden("t1", "e1", "u1", false)
	if err != nil {
		t.Fatal(err)
	}
	if it.Hidden || it.URL == "" {
		t.Errorf("shown item = %+v", it)
	}
	if got := h.statusOf(t, "u1"); got != uploads.StatusReady {
		t.Errorf("status = %q, want ready", got)
	}
}

func TestSetHiddenIsIdempotent(t *testing.T) {
	h := newHarness()
	h.seed(t, "hid", uploads.KindPhoto, uploads.StatusHidden, 1)
	h.seed(t, "rdy", uploads.KindPhoto, uploads.StatusReady, 2)
	if it, err := h.setHidden("t1", "e1", "hid", true); err != nil || !it.Hidden {
		t.Errorf("hide a hidden upload = %+v, %v; want success, Hidden", it, err)
	}
	if it, err := h.setHidden("t1", "e1", "rdy", false); err != nil || it.Hidden {
		t.Errorf("show a ready upload = %+v, %v; want success, not Hidden", it, err)
	}
}

func TestSetHiddenOfAnythingButAReadyOrHiddenUploadInTheTenantsEventIsNotFound(t *testing.T) {
	h := newHarness()
	h.seed(t, "pend", uploads.KindPhoto, uploads.StatusPending, 1)
	h.seed(t, "comp", uploads.KindPhoto, uploads.StatusCompleting, 2)
	h.seed(t, "gone", uploads.KindPhoto, uploads.StatusDeleted, 3)
	h.seed(t, "rdy", uploads.KindPhoto, uploads.StatusReady, 4)
	cases := []struct{ name, tenant, event, id string }{
		{"pending", "t1", "e1", "pend"},
		{"completing", "t1", "e1", "comp"},
		{"deleted", "t1", "e1", "gone"},
		{"unknown upload", "t1", "e1", "nope"},
		{"another event", "t1", "e2", "rdy"},
		{"another tenant", "t2", "e1", "rdy"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := h.setHidden(c.tenant, c.event, c.id, true)
			wantCode(t, err, apperr.NotFound)
		})
	}
	for _, id := range []string{"pend", "comp", "gone", "rdy"} {
		want := map[string]uploads.Status{"pend": uploads.StatusPending, "comp": uploads.StatusCompleting, "gone": uploads.StatusDeleted, "rdy": uploads.StatusReady}[id]
		if got := h.statusOf(t, id); got != want {
			t.Errorf("%s status changed to %q", id, got)
		}
	}
}

// Hidden is not deleted (FR-C15): hiding never frees a guest slot or event storage,
// so SetHidden must not release the guest's counter or remove event storage, and a
// hidden upload still counts in CountReady.
func TestHidingNeverFreesAGuestSlotOrEventStorage(t *testing.T) {
	h := newHarness()
	h.seed(t, "u1", uploads.KindPhoto, uploads.StatusReady, 1)
	if _, err := h.setHidden("t1", "e1", "u1", true); err != nil {
		t.Fatal(err)
	}
	if len(h.counter.released) != 0 || len(h.estore.removed) != 0 {
		t.Errorf("released %v, removed %v; want nothing freed", h.counter.released, h.estore.removed)
	}
	c, err := h.svc.CountReady(context.Background(), "t1", "e1")
	if err != nil || c.Photos != 1 || c.Guests != 1 {
		t.Errorf("CountReady = %+v, %v; want the hidden photo still counted", c, err)
	}
}
