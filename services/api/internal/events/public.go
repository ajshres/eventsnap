package events

import (
	"context"
	"slices"
	"time"
)

// PublicStatus is the state of an event as a guest sees it.
type PublicStatus string

// Guest-facing statuses.
const (
	PublicNotOpen  PublicStatus = "not_open"
	PublicOpen     PublicStatus = "open"
	PublicClosed   PublicStatus = "closed"
	PublicExpired  PublicStatus = "expired"
	PublicReplaced PublicStatus = "replaced"
	PublicDisabled PublicStatus = "disabled"
)

// GuestLimits are the per-guest upload limits from the tenant's entitlements.
type GuestLimits struct {
	PhotosPerGuest, VideosPerGuest, PhotoMaxMB, VideoMaxMB int
}

// Public is the guest view of an event. It never carries the PIN hash, the
// tenant id or the event id (SEC-5).
type Public struct {
	Slug, Name     string
	Type           Type
	EventDate      time.Time
	WelcomeMessage string
	AccentColor    string
	Status         PublicStatus
	PinRequired    bool
	Compression    string
	Limits         GuestLimits
}

// Public returns the guest view for a slug (FR-G1, FR-G2). An old slug yields
// only its slug and name with status replaced (QR-7).
func (s *Service) Public(ctx context.Context, slug string) (Public, error) {
	e, err := s.repo.BySlug(ctx, slug)
	if err != nil {
		return Public{}, err
	}
	if e.Slug != slug && slices.Contains(e.PreviousSlugs, slug) {
		return Public{Slug: slug, Name: e.Name, Status: PublicReplaced}, nil
	}
	ents, err := s.ents.Entitlements(ctx, e.TenantID)
	if err != nil {
		return Public{}, err
	}
	comp, err := s.ents.Compression(ctx, e.TenantID)
	if err != nil {
		return Public{}, err
	}
	p := Public{
		Slug: e.Slug, Name: e.Name, Type: e.Type, EventDate: e.EventDate,
		WelcomeMessage: e.WelcomeMessage, AccentColor: e.AccentColor,
		Status: s.GuestStatus(e), PinRequired: e.PinSet(), Compression: comp,
		Limits: GuestLimits{ents.PhotosPerGuest, ents.VideosPerGuest, ents.PhotoMaxMB, ents.VideoMaxMB},
	}
	if p.Type == "" {
		p.Type = "other"
	}
	if p.AccentColor == "" {
		p.AccentColor = "#0E6B5E"
	}
	if p.Compression == "" {
		p.Compression = "standard"
	}
	return p, nil
}

// Resolve returns the full event for its current slug, for the guests and
// uploads modules. Old slugs are not found.
func (s *Service) Resolve(ctx context.Context, slug string) (Event, error) {
	e, err := s.repo.BySlug(ctx, slug)
	if err != nil {
		return Event{}, err
	}
	if e.Slug != slug {
		return Event{}, notFound()
	}
	return e, nil
}

// GuestStatus is the one status rule for guests (QR-8, FR-G9).
func (s *Service) GuestStatus(e Event) PublicStatus {
	now := s.now()
	switch {
	case e.Disabled:
		return PublicDisabled
	case now.After(e.ExpiresAt):
		return PublicExpired
	case e.ManuallyClosed || now.After(e.WindowEnd):
		return PublicClosed
	case now.Before(e.WindowStart):
		return PublicNotOpen
	}
	return PublicOpen
}
