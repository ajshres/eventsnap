package events

import (
	"context"
	"errors"
	"slices"
	"time"

	"golang.org/x/crypto/bcrypt"

	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/auth"
)

// Patch is a partial update; nil fields are left unchanged.
type Patch struct {
	Name                   *string
	Type                   *Type
	EventDate              *time.Time
	WelcomeMessage         *string
	AccentColor            *string
	Pin                    *string
	ClearPin               bool
	WindowStart, WindowEnd *time.Time
	GuestGalleryVisible    *bool
}

func pick[T any](dst *T, src *T) {
	if src != nil {
		*dst = *src
	}
}

// Update applies p to the tenant's event after validating the merged result.
func (s *Service) Update(ctx context.Context, pr auth.Principal, id string, p Patch) (Event, error) {
	return s.updateWithRetry(ctx, pr, id, func(ev Event) (Event, error) { return s.applyPatch(ctx, pr, ev, p) })
}

// updateWithRetry reads the event, applies fn and stores the result. When the
// event changed in between (ErrConflict) it retries once from a fresh read.
func (s *Service) updateWithRetry(ctx context.Context, pr auth.Principal, id string, fn func(Event) (Event, error)) (Event, error) {
	var out Event
	err := retryOnConflict(func() error {
		ev, err := s.repo.Get(ctx, pr.TenantID, id)
		if err != nil {
			return err
		}
		out, err = fn(ev)
		return err
	})
	if err != nil {
		return Event{}, err
	}
	return out, nil
}

// retryOnConflict runs attempt, and once more when it fails with ErrConflict.
func retryOnConflict(attempt func() error) error {
	if err := attempt(); !errors.Is(err, ErrConflict) {
		return err
	}
	return attempt()
}

func (s *Service) applyPatch(ctx context.Context, pr auth.Principal, ev Event, p Patch) (Event, error) {
	ents, err := s.ents.Entitlements(ctx, pr.TenantID)
	if err != nil {
		return Event{}, err
	}
	in := Input{
		Name: ev.Name, Type: ev.Type, EventDate: ev.EventDate,
		WelcomeMessage: ev.WelcomeMessage, AccentColor: ev.AccentColor,
		WindowStart: ev.WindowStart, WindowEnd: ev.WindowEnd,
		GuestGalleryVisible: ev.GuestGalleryVisible,
	}
	pick(&in.Name, p.Name)
	pick(&in.Type, p.Type)
	pick(&in.EventDate, p.EventDate)
	pick(&in.WelcomeMessage, p.WelcomeMessage)
	pick(&in.AccentColor, p.AccentColor)
	pick(&in.WindowStart, p.WindowStart)
	pick(&in.WindowEnd, p.WindowEnd)
	pick(&in.GuestGalleryVisible, p.GuestGalleryVisible)
	if p.Pin != nil {
		in.Pin = p.Pin
	}
	if err := validate(in, ents); err != nil {
		return Event{}, err
	}
	switch {
	case p.Pin != nil:
		b, err := bcrypt.GenerateFromPassword([]byte(*p.Pin), bcrypt.DefaultCost)
		if err != nil {
			return Event{}, err
		}
		ev.PinHash = string(b)
	case p.ClearPin:
		ev.PinHash = ""
	}
	ev.Name, ev.Type, ev.WelcomeMessage, ev.AccentColor = in.Name, in.Type, in.WelcomeMessage, in.AccentColor
	ev.WindowStart, ev.WindowEnd, ev.GuestGalleryVisible = in.WindowStart, in.WindowEnd, in.GuestGalleryVisible
	if p.EventDate != nil {
		ev.EventDate = in.EventDate
		ev.ExpiresAt = in.EventDate.AddDate(0, 0, ents.RetentionDays)
	}
	if err := s.repo.Update(ctx, ev); err != nil {
		return Event{}, err
	}
	ev.Status = derive(ev, s.now())
	return ev, nil
}

// Delete soft-deletes the tenant's event (BR-9).
func (s *Service) Delete(ctx context.Context, pr auth.Principal, id string) error {
	return retryOnConflict(func() error {
		ev, err := s.repo.Get(ctx, pr.TenantID, id)
		if err != nil {
			return err
		}
		ev.Status = StatusDeleted
		return s.repo.Update(ctx, ev)
	})
}

// Close manually closes the event (FR-C8).
func (s *Service) Close(ctx context.Context, pr auth.Principal, id string) (Event, error) {
	return s.setClosed(ctx, pr, id, true)
}

// Reopen reopens a manually closed event unless it is past its window or expiry.
func (s *Service) Reopen(ctx context.Context, pr auth.Principal, id string) (Event, error) {
	return s.setClosed(ctx, pr, id, false)
}

func (s *Service) setClosed(ctx context.Context, pr auth.Principal, id string, closed bool) (Event, error) {
	return s.updateWithRetry(ctx, pr, id, func(ev Event) (Event, error) { return s.applyClosed(ctx, ev, closed) })
}

func (s *Service) applyClosed(ctx context.Context, ev Event, closed bool) (Event, error) {
	now := s.now()
	if !closed {
		if now.After(ev.ExpiresAt) {
			return Event{}, apperr.New(apperr.EventExpired, "event has expired")
		}
		if now.After(ev.WindowEnd) {
			return Event{}, apperr.New(apperr.WindowClosed, "extend the upload window first")
		}
	}
	ev.ManuallyClosed = closed
	if err := s.repo.Update(ctx, ev); err != nil {
		return Event{}, err
	}
	ev.Status = derive(ev, now)
	return ev, nil
}

// RegenerateLink gives the event a new slug; the old one stays resolvable (QR-7).
func (s *Service) RegenerateLink(ctx context.Context, pr auth.Principal, id string) (Event, error) {
	return s.updateWithRetry(ctx, pr, id, func(ev Event) (Event, error) { return s.regenerate(ctx, ev) })
}

func (s *Service) regenerate(ctx context.Context, ev Event) (Event, error) {
	for i := 0; i < maxSlugAttempts; i++ {
		cand := s.slugs()
		if cand == ev.Slug || slices.Contains(ev.PreviousSlugs, cand) {
			continue
		}
		if _, err := s.repo.BySlug(ctx, cand); err == nil {
			continue
		} else if apperr.CodeOf(err) != apperr.NotFound {
			return Event{}, err
		}
		ev.PreviousSlugs = append(ev.PreviousSlugs, ev.Slug)
		ev.Slug = cand
		err := s.repo.Update(ctx, ev)
		if errors.Is(err, ErrSlugTaken) {
			ev.Slug = ev.PreviousSlugs[len(ev.PreviousSlugs)-1]
			ev.PreviousSlugs = ev.PreviousSlugs[:len(ev.PreviousSlugs)-1]
			continue
		}
		if err != nil {
			return Event{}, err
		}
		ev.Status = derive(ev, s.now())
		return ev, nil
	}
	return Event{}, errors.New("events: could not allocate a unique slug")
}
