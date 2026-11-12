package uploads

import (
	"context"
	"sync"
	"time"

	"eventsnap/api/internal/apperr"
)

type memoryRepo struct {
	mu      sync.Mutex
	uploads map[string]Upload // keyed by eventID + "/" + uploadID
}

// NewMemoryRepo returns an in-memory Repo for tests.
func NewMemoryRepo() Repo { return &memoryRepo{uploads: map[string]Upload{}} }

func repoKey(eventID, uploadID string) string { return eventID + "/" + uploadID }

func (r *memoryRepo) Insert(_ context.Context, u Upload) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.uploads[repoKey(u.EventID, u.ID)] = u
	return nil
}

func (r *memoryRepo) Get(_ context.Context, eventID, uploadID string) (Upload, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.uploads[repoKey(eventID, uploadID)]
	if !ok {
		return Upload{}, apperr.New(apperr.NotFound, "upload not found")
	}
	return u, nil
}

func (r *memoryRepo) Update(_ context.Context, u Upload) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	k := repoKey(u.EventID, u.ID)
	if _, ok := r.uploads[k]; !ok {
		return apperr.New(apperr.NotFound, "upload not found")
	}
	r.uploads[k] = u
	return nil
}

func (r *memoryRepo) transition(eventID, uploadID string, to Status, size int64) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	k := repoKey(eventID, uploadID)
	u, ok := r.uploads[k]
	if !ok {
		return false, apperr.New(apperr.NotFound, "upload not found")
	}
	if u.Status != StatusPending && u.Status != StatusCompleting {
		return false, nil
	}
	u.Status, u.ClaimedAt = to, time.Time{}
	if to == StatusReady {
		u.SizeBytes = size
	}
	r.uploads[k] = u
	return true, nil
}

func (r *memoryRepo) Claim(_ context.Context, eventID, uploadID string, now time.Time, lease time.Duration) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	k := repoKey(eventID, uploadID)
	u, ok := r.uploads[k]
	if !ok {
		return false, apperr.New(apperr.NotFound, "upload not found")
	}
	switch {
	case u.Status == StatusPending:
	case u.Status == StatusCompleting && !now.Before(u.ClaimedAt.Add(lease)):
	default:
		return false, nil
	}
	u.Status, u.ClaimedAt = StatusCompleting, now
	r.uploads[k] = u
	return true, nil
}

func (r *memoryRepo) Unclaim(_ context.Context, eventID, uploadID string, claimedAt time.Time) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	k := repoKey(eventID, uploadID)
	u, ok := r.uploads[k]
	if !ok {
		return false, apperr.New(apperr.NotFound, "upload not found")
	}
	if u.Status != StatusCompleting || !u.ClaimedAt.Equal(claimedAt) {
		return false, nil
	}
	u.Status, u.ClaimedAt = StatusPending, time.Time{}
	r.uploads[k] = u
	return true, nil
}

func (r *memoryRepo) MarkReady(_ context.Context, eventID, uploadID string, size int64) (bool, error) {
	return r.transition(eventID, uploadID, StatusReady, size)
}

func (r *memoryRepo) MarkDeleted(_ context.Context, eventID, uploadID string) (bool, error) {
	return r.transition(eventID, uploadID, StatusDeleted, 0)
}

func (r *memoryRepo) CountReady(_ context.Context, tenantID, eventID string) (photos, videos, guests int, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	devices := map[string]bool{}
	for _, u := range r.uploads {
		if u.TenantID != tenantID || u.EventID != eventID || u.Status != StatusReady {
			continue
		}
		if u.Kind == KindVideo {
			videos++
		} else {
			photos++
		}
		devices[u.DeviceToken] = true
	}
	return photos, videos, len(devices), nil
}
