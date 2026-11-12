package uploads_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"eventsnap/api/internal/accounts"
	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/uploads"
)

func TestCompleteBeforePutCanBeRetriedAfterPut(t *testing.T) {
	h := newHarness()
	tk, err := h.begin(uploads.KindPhoto, "image/jpeg", mib)
	if err != nil {
		t.Fatal(err)
	}
	_, err = h.complete(tk.UploadID)
	wantCode(t, err, apperr.NotUploaded)

	h.storage.Put("tenants/t1/events/e1/"+tk.UploadID+"/original", body(jpegHead, mib), "image/jpeg")
	up, err := h.complete(tk.UploadID)
	if err != nil {
		t.Fatalf("second Complete after Put: %v, want success", err)
	}
	if up.Status != uploads.StatusReady {
		t.Errorf("status = %q, want ready", up.Status)
	}
}

func TestCompleteAtGuestPhotoLimitIsFinal(t *testing.T) {
	h := newHarness()
	counter, estore := newLimitedCounter(), &cappedStorage{}
	counter.photos["e1"+device] = 20
	svc := serviceWith(h, counter, estore)
	tk := beginAndPutWith(t, h, svc, 1024)

	_, err := svc.Complete(context.Background(), slug, device, tk.UploadID)
	wantCode(t, err, apperr.GuestPhotoLimit)
	if h.objectExists(tk.UploadID) {
		t.Error("object must be deleted")
	}
	if up, _ := h.repo.Get(context.Background(), "e1", tk.UploadID); up.Status == uploads.StatusReady {
		t.Error("upload must not be ready")
	}
	_, err = svc.Complete(context.Background(), slug, device, tk.UploadID)
	wantCode(t, err, apperr.NotFound)
}

// flakyEnts fails Entitlements once when armed.
type flakyEnts struct {
	mu    sync.Mutex
	e     accounts.Entitlements
	failN int
}

func (f *flakyEnts) Entitlements(context.Context, string) (accounts.Entitlements, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failN > 0 {
		f.failN--
		return accounts.Entitlements{}, errors.New("entitlements unavailable")
	}
	return f.e, nil
}

func TestCompleteRetriesAfterTransientEntitlementsError(t *testing.T) {
	h := newHarness()
	counter, estore := newLimitedCounter(), &cappedStorage{}
	ents := &flakyEnts{e: accounts.Entitlements{PhotosPerGuest: 20, VideosPerGuest: 5, PhotoMaxMB: 15, VideoMaxMB: 50, EventCapGB: 5}}
	n := 0
	svc := uploads.New(h.storage, h.repo, h.events, h.guests, ents, counter, estore,
		func() time.Time { return fixedNow }, func() string { n++; return fmt.Sprint("u", n) })
	tk := beginAndPutWith(t, h, svc, 2*mib)

	ents.mu.Lock()
	ents.failN = 1
	ents.mu.Unlock()
	if _, err := svc.Complete(context.Background(), slug, device, tk.UploadID); err == nil {
		t.Fatal("first Complete succeeded, want the injected error")
	}
	up, err := svc.Complete(context.Background(), slug, device, tk.UploadID)
	if err != nil || up.Status != uploads.StatusReady {
		t.Fatalf("retry = %+v, %v; want the ready upload", up, err)
	}
	if got := counter.photoCount("e1", device); got != 1 {
		t.Errorf("guest used count = %d, want 1", got)
	}
	if estore.usedBytes() != 2*mib || estore.adds != 1 {
		t.Errorf("storage = %d bytes, %d adds; want %d and 1", estore.usedBytes(), estore.adds, 2*mib)
	}
}
