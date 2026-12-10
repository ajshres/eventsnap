package zips

import (
	"context"
	"sync"
	"time"

	"eventsnap/api/internal/apperr"
)

type memoryRepo struct {
	mu   sync.Mutex
	jobs map[string]Job // by job id
}

// NewMemoryRepo returns an in-memory Repo.
func NewMemoryRepo() Repo { return &memoryRepo{jobs: map[string]Job{}} }

func active(j Job) bool { return j.Status == StatusPending || j.Status == StatusRunning }

func (r *memoryRepo) activeLocked(eventID string) (Job, bool) {
	for _, j := range r.jobs {
		if j.EventID == eventID && active(j) {
			return j, true
		}
	}
	return Job{}, false
}

func (r *memoryRepo) activeSelectionLocked(eventID, key string) (Job, bool) {
	for _, j := range r.jobs {
		if j.EventID == eventID && j.SelectionKey == key && active(j) {
			return j, true
		}
	}
	return Job{}, false
}

func (r *memoryRepo) Insert(_ context.Context, j Job) (Job, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if cur, ok := r.activeSelectionLocked(j.EventID, j.SelectionKey); ok {
		return cur, false, nil
	}
	r.jobs[j.ID] = j
	return j, true, nil
}

func (r *memoryRepo) InsertWithinCap(_ context.Context, j Job, maxActive int, staleBefore time.Time) (Job, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if cur, ok := r.activeSelectionLocked(j.EventID, j.SelectionKey); ok {
		return cur, false, nil
	}
	n := 0
	for _, c := range r.jobs {
		if c.EventID == j.EventID && active(c) && c.CreatedAt.After(staleBefore) {
			n++
		}
	}
	if n >= maxActive {
		return Job{}, false, apperr.New(apperr.InvalidRequest, "too many downloads in progress")
	}
	r.jobs[j.ID] = j
	return j, true, nil
}

func (r *memoryRepo) Get(_ context.Context, tenantID, eventID, jobID string) (Job, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	j, ok := r.jobs[jobID]
	if !ok || j.TenantID != tenantID || j.EventID != eventID {
		return Job{}, apperr.New(apperr.NotFound, "zip job not found")
	}
	return j, nil
}

func (r *memoryRepo) GetByID(_ context.Context, jobID string) (Job, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	j, ok := r.jobs[jobID]
	if !ok {
		return Job{}, apperr.New(apperr.NotFound, "zip job not found")
	}
	return j, nil
}

func (r *memoryRepo) ActiveFor(_ context.Context, eventID string) (Job, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	j, ok := r.activeLocked(eventID)
	return j, ok, nil
}

func (r *memoryRepo) ActiveForSelection(_ context.Context, eventID, key string) (Job, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	j, ok := r.activeSelectionLocked(eventID, key)
	return j, ok, nil
}

func (r *memoryRepo) ClaimNotify(_ context.Context, eventID, jobID string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	j, ok := r.jobs[jobID]
	if !ok || j.EventID != eventID {
		return false, apperr.New(apperr.NotFound, "zip job not found")
	}
	if !j.NotifiedAt.IsZero() {
		return false, nil
	}
	j.NotifiedAt = time.Now()
	r.jobs[jobID] = j
	return true, nil
}

func (r *memoryRepo) Transition(_ context.Context, eventID, jobID string, from, to Status, expireAt time.Time) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	j, ok := r.jobs[jobID]
	if !ok || j.EventID != eventID {
		return false, apperr.New(apperr.NotFound, "zip job not found")
	}
	if j.Status != from {
		return false, nil
	}
	j.Status = to
	if !expireAt.IsZero() {
		j.ExpireAt = expireAt
	}
	r.jobs[jobID] = j
	return true, nil
}

func (r *memoryRepo) ListActive(_ context.Context, eventID string) ([]Job, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []Job
	for _, j := range r.jobs {
		if j.EventID == eventID && active(j) {
			out = append(out, j)
		}
	}
	return out, nil
}
