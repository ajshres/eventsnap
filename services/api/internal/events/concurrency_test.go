package events_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"

	"eventsnap/api/internal/apperr"
)

func TestConcurrentCreateRespectsMaxEvents(t *testing.T) {
	svc, repo := newService(nil, fakeEnts{"t1": free}) // free.MaxEvents == 2
	var wg sync.WaitGroup
	var ok, limited atomic.Int32
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := svc.Create(context.Background(), client("t1"), input())
			switch {
			case err == nil:
				ok.Add(1)
			case apperr.CodeOf(err) == apperr.EventLimitReached:
				limited.Add(1)
			default:
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	list, _ := repo.List(context.Background(), "t1")
	if ok.Load() != 2 || limited.Load() != 8 || len(list) != 2 {
		t.Errorf("created=%d limited=%d stored=%d, want 2/8/2", ok.Load(), limited.Load(), len(list))
	}
}
