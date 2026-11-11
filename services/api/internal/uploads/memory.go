package uploads

import (
	"context"
	"sync"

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
