package events

import (
	"context"
	"slices"
	"sort"
	"sync"

	"eventsnap/api/internal/apperr"
)

type memoryRepo struct {
	mu     sync.Mutex
	events []Event
}

// NewMemoryRepo returns an in-memory Repo for tests.
func NewMemoryRepo() Repo { return &memoryRepo{} }

func clone(e Event) Event {
	e.PreviousSlugs = slices.Clone(e.PreviousSlugs)
	return e
}

func notFound() error { return apperr.New(apperr.NotFound, "event not found") }

func (r *memoryRepo) Insert(ctx context.Context, e Event) error {
	return r.InsertWithinLimit(ctx, e, 0)
}

func (r *memoryRepo) InsertWithinLimit(_ context.Context, e Event, maxActive int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if maxActive > 0 {
		n := 0
		for _, x := range r.events {
			if x.TenantID == e.TenantID && x.Status != StatusDeleted {
				n++
			}
		}
		if n >= maxActive {
			return apperr.New(apperr.EventLimitReached, "event limit reached")
		}
	}
	for _, x := range r.events {
		if x.Slug == e.Slug || slices.Contains(x.PreviousSlugs, e.Slug) {
			return ErrSlugTaken
		}
	}
	e.Version = 1
	r.events = append(r.events, clone(e))
	return nil
}

func (r *memoryRepo) Get(_ context.Context, tenantID, id string) (Event, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, x := range r.events {
		if x.ID == id && x.TenantID == tenantID && x.Status != StatusDeleted {
			return clone(x), nil
		}
	}
	return Event{}, notFound()
}

func (r *memoryRepo) List(_ context.Context, tenantID string) ([]Event, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []Event
	for _, x := range r.events {
		if x.TenantID == tenantID && x.Status != StatusDeleted {
			out = append(out, clone(x))
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.After(out[j].CreatedAt)
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

// applyEdit copies the editable fields of src onto dst. StorageBytes,
// UploadCount, ID, TenantID and CreatedAt are never copied.
func applyEdit(dst *Event, src Event) {
	dst.Slug, dst.PreviousSlugs, dst.Name, dst.Type = src.Slug, slices.Clone(src.PreviousSlugs), src.Name, src.Type
	dst.EventDate, dst.WelcomeMessage, dst.AccentColor, dst.PinHash = src.EventDate, src.WelcomeMessage, src.AccentColor, src.PinHash
	dst.WindowStart, dst.WindowEnd, dst.ExpiresAt, dst.Status = src.WindowStart, src.WindowEnd, src.ExpiresAt, src.Status
	dst.GuestGalleryVisible, dst.ManuallyClosed, dst.Disabled = src.GuestGalleryVisible, src.ManuallyClosed, src.Disabled
}

func (r *memoryRepo) Update(_ context.Context, e Event) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, x := range r.events {
		if x.ID == e.ID && x.TenantID == e.TenantID && x.Status != StatusDeleted {
			if x.Version != e.Version {
				return ErrConflict
			}
			for _, o := range r.events {
				if o.ID == e.ID || o.Status == StatusDeleted {
					continue
				}
				if o.Slug == e.Slug || slices.Contains(o.PreviousSlugs, e.Slug) {
					return ErrSlugTaken
				}
				for _, p := range e.PreviousSlugs {
					if o.Slug == p || slices.Contains(o.PreviousSlugs, p) {
						return ErrSlugTaken
					}
				}
			}
			applyEdit(&r.events[i], e)
			r.events[i].Version++
			return nil
		}
	}
	return notFound()
}

func (r *memoryRepo) CountActive(_ context.Context, tenantID string) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for _, x := range r.events {
		if x.TenantID == tenantID && x.Status != StatusDeleted {
			n++
		}
	}
	return n, nil
}

func (r *memoryRepo) BySlug(_ context.Context, slug string) (Event, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, x := range r.events {
		if x.Status != StatusDeleted && (x.Slug == slug || slices.Contains(x.PreviousSlugs, slug)) {
			return clone(x), nil
		}
	}
	return Event{}, notFound()
}

func (r *memoryRepo) AddStorage(_ context.Context, tenantID, id string, delta int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, x := range r.events {
		if x.ID == id && x.TenantID == tenantID {
			r.events[i].StorageBytes += delta
			return nil
		}
	}
	return notFound()
}

func (r *memoryRepo) AddStorageWithinCap(_ context.Context, tenantID, id string, bytes, capBytes int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, x := range r.events {
		if x.ID == id && x.TenantID == tenantID && x.Status != StatusDeleted {
			if x.StorageBytes+bytes > capBytes {
				return apperr.New(apperr.EventFull, "this event has run out of storage")
			}
			r.events[i].StorageBytes += bytes
			return nil
		}
	}
	return notFound()
}

func (r *memoryRepo) RemoveStorage(_ context.Context, tenantID, id string, bytes int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, x := range r.events {
		if x.ID == id && x.TenantID == tenantID {
			r.events[i].StorageBytes -= bytes
			return nil
		}
	}
	return notFound()
}
