// Package events owns event creation, listing and lookup for a tenant.
//
// Requirements: BR-1 and FR-C5 (event limit), BR-7 (retention), BR-8 (window
// bounds), BR-9 (deleted events do not count), SEC-5 (PIN stored only as a
// bcrypt hash), SEC-6 and MT-2 (tenant comes from the principal), MT-6 (global
// slug lookup), QR-1 (slug of at least 8 characters).
package events

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"

	"eventsnap/api/internal/accounts"
	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/auth"
)

// Type is the kind of event.
type Type string

// Status is an event's lifecycle state.
type Status string

// Event statuses. Open, closed and expired are derived at read time.
const (
	StatusDraft   Status = "draft"
	StatusOpen    Status = "open"
	StatusClosed  Status = "closed"
	StatusExpired Status = "expired"
	StatusDeleted Status = "deleted"
)

var validTypes = map[Type]bool{
	"wedding": true, "birthday": true, "graduation": true, "baby_shower": true,
	"corporate": true, "celebration": true, "other": true,
}

// Event is a stored event.
type Event struct {
	ID, TenantID, Slug, Name string
	Type                     Type
	EventDate                time.Time
	WelcomeMessage           string
	AccentColor              string
	PinHash                  string
	WindowStart, WindowEnd   time.Time
	ExpiresAt                time.Time
	Status                   Status
	GuestGalleryVisible      bool
	StorageBytes             int64
	UploadCount              int
	CreatedAt                time.Time
	ManuallyClosed           bool
	Disabled                 bool
	PreviousSlugs            []string
	// Version counts edits; Repo.Update succeeds only against the version read.
	// 0 means unversioned: Update then writes unconditionally. Never exposed over HTTP.
	Version int64
}

// PinSet reports whether the event is PIN protected.
func (e Event) PinSet() bool { return e.PinHash != "" }

// Input is the host-supplied data for a new event.
type Input struct {
	Name                   string
	Type                   Type
	EventDate              time.Time
	WelcomeMessage         string
	AccentColor            string
	Pin                    *string
	WindowStart, WindowEnd time.Time
	GuestGalleryVisible    bool
}

// ErrSlugTaken is returned by Repo.Insert when the slug already exists.
var ErrSlugTaken = errors.New("events: slug taken")

// ErrConflict is returned by Repo.Update when the stored event changed since e
// was read. The HTTP adapter reports it as 409 edit_conflict.
var ErrConflict = apperr.New(apperr.EditConflict, "the event changed while you were editing; try again")

// Repo stores events. Client methods take the tenant id; an event of another
// tenant is reported as not found.
type Repo interface {
	Insert(ctx context.Context, e Event) error
	// InsertWithinLimit inserts e unless the tenant already has maxActive active
	// events (EventLimitReached; 0 = unlimited). The check and insert are atomic.
	// A taken slug is ErrSlugTaken.
	InsertWithinLimit(ctx context.Context, e Event, maxActive int) error
	Get(ctx context.Context, tenantID, id string) (Event, error)
	List(ctx context.Context, tenantID string) ([]Event, error)
	// Update writes the editable fields of e only if the stored Version equals
	// e.Version (else ErrConflict), and bumps it; a slug held by another event is
	// ErrSlugTaken. It writes the editable fields of e (name, slugs, status, PIN, colours,
	// dates, flags) and never StorageBytes or UploadCount, so a concurrent
	// AddStorageWithinCap/RemoveStorage between Get and Update is kept.
	Update(ctx context.Context, e Event) error
	CountActive(ctx context.Context, tenantID string) (int, error)
	BySlug(ctx context.Context, slug string) (Event, error)
	// AddStorage atomically adds delta to the event's StorageBytes.
	AddStorage(ctx context.Context, tenantID, id string, delta int64) error
	// AddStorageWithinCap atomically adds bytes unless the total would pass capBytes (EventFull).
	AddStorageWithinCap(ctx context.Context, tenantID, id string, bytes, capBytes int64) error
	// RemoveStorage atomically subtracts bytes from the event's StorageBytes.
	RemoveStorage(ctx context.Context, tenantID, id string, bytes int64) error
}

// Tenants looks up a tenant's limits and compression mode.
type Tenants interface {
	Entitlements(ctx context.Context, tenantID string) (accounts.Entitlements, error)
	Compression(ctx context.Context, tenantID string) (string, error)
}

// Service is the events module interface.
type Service struct {
	repo  Repo
	ents  Tenants
	now   func() time.Time
	slugs func() string
}

// New returns a Service. slugs generates candidate slugs.
func New(repo Repo, ents Tenants, now func() time.Time, slugs func() string) *Service {
	if slugs == nil {
		slugs = RandomSlug
	}
	return &Service{repo: repo, ents: ents, now: now, slugs: slugs}
}

const maxSlugAttempts = 5

// Create validates in and stores a new event under the principal's tenant.
func (s *Service) Create(ctx context.Context, p auth.Principal, in Input) (Event, error) {
	ents, err := s.ents.Entitlements(ctx, p.TenantID)
	if err != nil {
		return Event{}, err
	}
	maxActive := ents.MaxEvents
	if p.Role == auth.RoleAdmin {
		maxActive = 0
	}
	// An omitted window opens 7 days before the event (or now, if that is past)
	// and closes at the end of the plan's upload window after the event date.
	if in.WindowStart.IsZero() {
		in.WindowStart = in.EventDate.AddDate(0, 0, -7)
		if now := s.now(); in.WindowStart.Before(now) {
			in.WindowStart = now
		}
	}
	if in.WindowEnd.IsZero() {
		in.WindowEnd = in.EventDate.AddDate(0, 0, ents.WindowDays)
	}
	if err := validate(in, ents); err != nil {
		return Event{}, err
	}
	var hash string
	if in.Pin != nil {
		b, err := bcrypt.GenerateFromPassword([]byte(*in.Pin), bcrypt.DefaultCost)
		if err != nil {
			return Event{}, err
		}
		hash = string(b)
	}
	now := s.now()
	ev := Event{
		ID:                  newID(),
		TenantID:            p.TenantID,
		Name:                in.Name,
		Type:                in.Type,
		EventDate:           in.EventDate,
		WelcomeMessage:      in.WelcomeMessage,
		AccentColor:         in.AccentColor,
		PinHash:             hash,
		WindowStart:         in.WindowStart,
		WindowEnd:           in.WindowEnd,
		ExpiresAt:           in.EventDate.AddDate(0, 0, ents.RetentionDays),
		GuestGalleryVisible: in.GuestGalleryVisible,
		CreatedAt:           now,
	}
	for i := 0; i < maxSlugAttempts; i++ {
		ev.Slug = s.slugs()
		ev.Status = StatusOpen
		if now.Before(ev.WindowStart) {
			ev.Status = StatusDraft
		}
		err := s.repo.InsertWithinLimit(ctx, ev, maxActive)
		if errors.Is(err, ErrSlugTaken) {
			continue
		}
		if err != nil {
			return Event{}, err
		}
		ev.Version = 1
		return ev, nil
	}
	return Event{}, errors.New("events: could not allocate a unique slug")
}

// List returns the tenant's events, newest first, with derived status.
func (s *Service) List(ctx context.Context, p auth.Principal) ([]Event, error) {
	list, err := s.repo.List(ctx, p.TenantID)
	if err != nil {
		return nil, err
	}
	now := s.now()
	for i := range list {
		list[i].Status = derive(list[i], now)
	}
	return list, nil
}

// Get returns one of the tenant's events with derived status.
func (s *Service) Get(ctx context.Context, p auth.Principal, id string) (Event, error) {
	ev, err := s.repo.Get(ctx, p.TenantID, id)
	if err != nil {
		return Event{}, err
	}
	ev.Status = derive(ev, s.now())
	return ev, nil
}

// ForTenant returns the tenant's event by id, or NotFound when it is unknown or
// belongs to another tenant (ADR 0013).
func (s *Service) ForTenant(ctx context.Context, tenantID, eventID string) (Event, error) {
	ev, err := s.repo.Get(ctx, tenantID, eventID)
	if err != nil {
		return Event{}, err
	}
	ev.Status = derive(ev, s.now())
	return ev, nil
}

// CountActive counts the tenant's non-deleted events (BR-9).
func (s *Service) CountActive(ctx context.Context, tenantID string) (int, error) {
	return s.repo.CountActive(ctx, tenantID)
}

func derive(e Event, now time.Time) Status {
	switch {
	case e.Status == StatusDeleted:
		return StatusDeleted
	case now.After(e.ExpiresAt):
		return StatusExpired
	case e.ManuallyClosed || now.After(e.WindowEnd):
		return StatusClosed
	case now.Before(e.WindowStart):
		return StatusDraft
	}
	return StatusOpen
}

func newID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// AddStorageWithinCap adds bytes to an event's stored total unless it would pass capBytes (EventFull).
func (s *Service) AddStorageWithinCap(ctx context.Context, tenantID, eventID string, bytes, capBytes int64) error {
	return s.repo.AddStorageWithinCap(ctx, tenantID, eventID, bytes, capBytes)
}

// RemoveStorage subtracts bytes from an event's stored total.
func (s *Service) RemoveStorage(ctx context.Context, tenantID, eventID string, bytes int64) error {
	return s.repo.RemoveStorage(ctx, tenantID, eventID, bytes)
}
