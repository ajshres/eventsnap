package uploads_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"eventsnap/api/internal/accounts"
	"eventsnap/api/internal/uploads"
)

type atomicCounter struct{ n atomic.Int32 }

func (c *atomicCounter) IncrementCounts(context.Context, string, string, uploads.Kind) error {
	c.n.Add(1)
	return nil
}

type atomicStorage struct{ n atomic.Int32 }

func (s *atomicStorage) AddStorage(context.Context, string, string, int64) error {
	s.n.Add(1)
	return nil
}

func TestConcurrentCompleteCountsOnce(t *testing.T) {
	h := newHarness()
	tk := h.beginAndPut(t, uploads.KindPhoto, "image/jpeg", 3*mib, body(jpegHead, 2*mib))
	counter, estore := &atomicCounter{}, &atomicStorage{}
	free := accounts.Entitlements{PhotosPerGuest: 20, VideosPerGuest: 5, PhotoMaxMB: 15, VideoMaxMB: 50, EventCapGB: 5}
	svc := uploads.New(h.storage, h.repo, h.events, h.guests, fakeEnts{free}, counter, estore,
		func() time.Time { return fixedNow }, func() string { return "x" })

	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := svc.Complete(context.Background(), slug, device, tk.UploadID); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if counter.n.Load() != 1 || estore.n.Load() != 1 {
		t.Errorf("Counter calls = %d, AddStorage calls = %d; want 1 and 1", counter.n.Load(), estore.n.Load())
	}
}
