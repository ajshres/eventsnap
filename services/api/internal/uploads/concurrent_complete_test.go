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

// limitedCounter is a stateful Counter: Reserve is conditional on the limit.
type limitedCounter struct {
	mu     sync.Mutex
	photos map[string]int
	videos map[string]int
}

func newLimitedCounter() *limitedCounter {
	return &limitedCounter{photos: map[string]int{}, videos: map[string]int{}}
}

func (c *limitedCounter) Reserve(_ context.Context, eventID, dev string, k uploads.Kind, limit int) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	m, code := c.photos, apperr.GuestPhotoLimit
	if k == uploads.KindVideo {
		m, code = c.videos, apperr.GuestVideoLimit
	}
	if m[eventID+dev] >= limit {
		return apperr.New(code, "limit reached")
	}
	m[eventID+dev]++
	return nil
}

func (c *limitedCounter) Release(_ context.Context, eventID, dev string, k uploads.Kind) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	m := c.photos
	if k == uploads.KindVideo {
		m = c.videos
	}
	m[eventID+dev]--
	return nil
}

func (c *limitedCounter) photoCount(eventID, dev string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.photos[eventID+dev]
}

// cappedStorage is a stateful EventStorage: AddStorageWithinCap is conditional on the cap.
type cappedStorage struct {
	mu   sync.Mutex
	used int64
	adds int
	err  error // returned by AddStorageWithinCap when set
}

func (s *cappedStorage) AddStorageWithinCap(_ context.Context, _, _ string, bytes, capBytes int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		return s.err
	}
	if s.used+bytes > capBytes {
		return apperr.New(apperr.EventFull, "event full")
	}
	s.used += bytes
	s.adds++
	return nil
}

func (s *cappedStorage) RemoveStorage(_ context.Context, _, _ string, bytes int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.used -= bytes
	return nil
}

func (s *cappedStorage) usedBytes() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.used
}

// serviceWith builds a Service over the harness fakes with the given counter and event storage.
func serviceWith(h *harness, c uploads.Counter, es uploads.EventStorage) *uploads.Service {
	free := accounts.Entitlements{PhotosPerGuest: 20, VideosPerGuest: 5, PhotoMaxMB: 15, VideoMaxMB: 50, EventCapGB: 5}
	n := 0
	var mu sync.Mutex
	newID := func() string { mu.Lock(); defer mu.Unlock(); n++; return fmt.Sprint("u", n) }
	return uploads.New(h.storage, h.repo, h.events, h.guests, fakeEnts{free}, c, es,
		func() time.Time { return fixedNow }, newID)
}

func beginAndPutWith(t *testing.T, h *harness, svc *uploads.Service, size int64) uploads.Ticket {
	t.Helper()
	tk, err := svc.Begin(context.Background(), slug, device, uploads.BeginInput{Kind: uploads.KindPhoto, ContentType: "image/jpeg", SizeBytes: size})
	if err != nil {
		t.Fatal(err)
	}
	h.storage.Put("tenants/t1/events/e1/"+tk.UploadID+"/original", body(jpegHead, size), "image/jpeg")
	return tk
}

func TestConcurrentCompletesNeverPassGuestPhotoLimit(t *testing.T) {
	h := newHarness()
	counter, estore := newLimitedCounter(), &cappedStorage{}
	svc := serviceWith(h, counter, estore)

	ids := make([]string, 25)
	for i := range ids {
		ids[i] = beginAndPutWith(t, h, svc, 1024).UploadID
	}
	var wg sync.WaitGroup
	errs := make([]error, len(ids))
	for i, id := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = svc.Complete(context.Background(), slug, device, id)
		}()
	}
	wg.Wait()

	ok, limited := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			ok++
		case apperr.CodeOf(err) == apperr.GuestPhotoLimit:
			limited++
		default:
			t.Errorf("unexpected error: %v", err)
		}
	}
	if ok != 20 || limited != 5 {
		t.Errorf("succeeded %d, guest_photo_limit %d; want 20 and 5", ok, limited)
	}
	if got := counter.photoCount("e1", device); got != 20 {
		t.Errorf("guest used count = %d, want 20", got)
	}
}

func TestConcurrentCompletesOfSameUploadCountOnce(t *testing.T) {
	h := newHarness()
	counter, estore := newLimitedCounter(), &cappedStorage{}
	svc := serviceWith(h, counter, estore)
	tk := beginAndPutWith(t, h, svc, 2*mib)

	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			up, err := svc.Complete(context.Background(), slug, device, tk.UploadID)
			if err != nil || up.Status != uploads.StatusReady {
				t.Errorf("Complete = %+v, %v; want the ready upload", up, err)
			}
		}()
	}
	wg.Wait()
	if got := counter.photoCount("e1", device); got != 1 {
		t.Errorf("guest used count = %d, want 1", got)
	}
	if estore.usedBytes() != 2*mib {
		t.Errorf("event bytes = %d, want %d (added once)", estore.usedBytes(), 2*mib)
	}
}

func TestCompleteOverEventCapReleasesGuestReservation(t *testing.T) {
	h := newHarness()
	counter := newLimitedCounter()
	estore := &cappedStorage{used: 5*gib - mib}
	svc := serviceWith(h, counter, estore)
	tk := beginAndPutWith(t, h, svc, 2*mib)

	_, err := svc.Complete(context.Background(), slug, device, tk.UploadID)
	wantCode(t, err, apperr.EventFull)
	if got := counter.photoCount("e1", device); got != 0 {
		t.Errorf("guest used count = %d, want 0 (reservation released)", got)
	}
	if estore.usedBytes() != 5*gib-mib {
		t.Errorf("event bytes changed to %d", estore.usedBytes())
	}
	up, err := h.repo.Get(context.Background(), "e1", tk.UploadID)
	if err != nil {
		t.Fatal(err)
	}
	if up.Status == uploads.StatusReady {
		t.Error("upload must not be ready")
	}
}

func TestCompleteWhenEventStorageFailsReleasesGuestReservation(t *testing.T) {
	h := newHarness()
	counter := newLimitedCounter()
	boom := errors.New("storage unavailable")
	estore := &cappedStorage{err: boom}
	svc := serviceWith(h, counter, estore)
	tk := beginAndPutWith(t, h, svc, 2*mib)

	_, err := svc.Complete(context.Background(), slug, device, tk.UploadID)
	if err == nil {
		t.Fatal("Complete succeeded, want an error")
	}
	if got := counter.photoCount("e1", device); got != 0 {
		t.Errorf("guest used count = %d, want 0 (compensated)", got)
	}
	up, _ := h.repo.Get(context.Background(), "e1", tk.UploadID)
	if up.Status == uploads.StatusReady {
		t.Error("upload must not be ready")
	}
}
