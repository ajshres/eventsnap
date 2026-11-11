// Package uploads gets a guest's file into object storage.
//
// Begin checks the event window, the guest's allowance, the file type and size and the event's
// storage cap, then hands out a short-lived presigned POST and records a pending upload.
// The key layout (MT-3), the type allowlist (SEC-3) and the expiry policy (SEC-2) stay inside.
package uploads

import (
	"context"
	"fmt"
	"time"

	"eventsnap/api/internal/accounts"
	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/events"
	"eventsnap/api/internal/guests"
)

// ticketTTL is how long a presigned POST stays valid (SEC-2).
const ticketTTL = 15 * time.Minute

const (
	mib = int64(1) << 20
	gib = int64(1) << 30
)

// Kind is the sort of file being uploaded.
type Kind string

// Upload kinds.
const (
	KindPhoto Kind = "photo"
	KindVideo Kind = "video"
)

// Status is where an upload is in its life.
type Status string

// Upload statuses.
const (
	StatusPending Status = "pending"
	StatusReady   Status = "ready"
	StatusDeleted Status = "deleted"
)

// allowed is the content-type allowlist per kind (SEC-3).
var allowed = map[Kind]map[string]bool{
	KindPhoto: {"image/jpeg": true, "image/png": true, "image/webp": true, "image/heic": true, "image/heif": true},
	KindVideo: {"video/mp4": true, "video/quicktime": true, "video/webm": true, "video/3gpp": true},
}

// Upload is one file a guest uploads to an event.
type Upload struct {
	ID, TenantID, EventID, DeviceToken string
	Kind                               Kind
	Key, ContentType                   string
	DeclaredBytes, SizeBytes           int64
	Status                             Status
	CreatedAt                          time.Time
}

// Repo stores uploads. Get returns a NotFound apperr when the upload does not exist.
type Repo interface {
	Insert(ctx context.Context, u Upload) error
	Get(ctx context.Context, eventID, uploadID string) (Upload, error)
	Update(ctx context.Context, u Upload) error
	// MarkReady moves a pending upload to ready with its size. It reports true
	// only for the call that made the move; NotFound when the upload does not exist.
	MarkReady(ctx context.Context, eventID, uploadID string, size int64) (bool, error)
	// MarkDeleted moves a pending upload to deleted, with the same conditional rule.
	MarkDeleted(ctx context.Context, eventID, uploadID string) (bool, error)
	// CountReady counts the event's ready photos and videos and the distinct
	// devices with at least one ready upload. Scoped to the tenant: an event of
	// another tenant counts as zero.
	CountReady(ctx context.Context, tenantID, eventID string) (photos, videos, guests int, err error)
}

// Events is the slice of the events module uploads needs.
type Events interface {
	Resolve(ctx context.Context, slug string) (events.Event, error)
	GuestStatus(events.Event) events.PublicStatus
}

// Guests is the slice of the guests module uploads needs.
type Guests interface {
	Allowance(ctx context.Context, eventID, deviceToken string, ents accounts.Entitlements) (guests.Session, guests.Allowance, error)
}

// Entitlements is the slice of the accounts module uploads needs.
type Entitlements interface {
	Entitlements(ctx context.Context, tenantID string) (accounts.Entitlements, error)
}

// Counter bumps a guest's used photo or video count.
type Counter interface {
	IncrementCounts(ctx context.Context, eventID, deviceToken string, kind Kind) error
}

// EventStorage adds to an event's stored bytes.
type EventStorage interface {
	AddStorage(ctx context.Context, tenantID, eventID string, delta int64) error
}

// BeginInput is what a guest declares before uploading.
type BeginInput struct {
	Kind        Kind
	ContentType string
	SizeBytes   int64
}

// Ticket is everything the browser needs to POST the file straight to storage.
// Send Fields as form fields first, then the file as the last field named "file".
type Ticket struct {
	UploadID  string
	URL       string
	Fields    map[string]string
	ExpiresAt time.Time
	MaxBytes  int64
}

// Service is safe for concurrent use.
type Service struct {
	storage Storage
	repo    Repo
	events  Events
	guests  Guests
	ents    Entitlements
	counter Counter
	estore  EventStorage
	now     func() time.Time
	newID   func() string
}

// New builds a Service.
func New(storage Storage, repo Repo, ev Events, g Guests, ents Entitlements, counter Counter, estore EventStorage, now func() time.Time, newID func() string) *Service {
	return &Service{storage: storage, repo: repo, events: ev, guests: g, ents: ents, counter: counter, estore: estore, now: now, newID: newID}
}

// Counts is an event's ready-upload totals.
type Counts struct{ Photos, Videos, Guests int }

// CountReady returns the ready-upload totals of one of the tenant's events.
func (s *Service) CountReady(ctx context.Context, tenantID, eventID string) (Counts, error) {
	p, v, g, err := s.repo.CountReady(ctx, tenantID, eventID)
	return Counts{Photos: p, Videos: v, Guests: g}, err
}

// Ping reports whether object storage is reachable.
func (s *Service) Ping(ctx context.Context) error { return s.storage.Ping(ctx) }

// Begin validates an upload request and returns a presigned POST for it.
func (s *Service) Begin(ctx context.Context, slug, deviceToken string, in BeginInput) (Ticket, error) {
	ev, err := s.events.Resolve(ctx, slug)
	if err != nil {
		return Ticket{}, err
	}
	if err := statusError(s.events.GuestStatus(ev)); err != nil {
		return Ticket{}, err
	}

	ents, err := s.ents.Entitlements(ctx, ev.TenantID)
	if err != nil {
		return Ticket{}, err
	}
	_, allow, err := s.guests.Allowance(ctx, ev.ID, deviceToken, ents)
	if err != nil {
		if apperr.CodeOf(err) == apperr.NotFound {
			return Ticket{}, apperr.New(apperr.Forbidden, "start a guest session first")
		}
		return Ticket{}, err
	}

	if !allowed[in.Kind][in.ContentType] {
		return Ticket{}, apperr.New(apperr.FileTypeNotAllowed, "this file type is not allowed")
	}

	var maxBytes int64
	switch in.Kind {
	case KindPhoto:
		if allow.PhotosLeft <= 0 {
			return Ticket{}, apperr.New(apperr.GuestPhotoLimit, "you have used all your photos")
		}
		maxBytes = int64(ents.PhotoMaxMB) * mib
	case KindVideo:
		if allow.VideosLeft <= 0 {
			return Ticket{}, apperr.New(apperr.GuestVideoLimit, "you have used all your videos")
		}
		maxBytes = int64(ents.VideoMaxMB) * mib
	}

	if in.SizeBytes <= 0 {
		return Ticket{}, apperr.New(apperr.InvalidRequest, "file size must be greater than zero")
	}
	if in.SizeBytes > maxBytes {
		return Ticket{}, apperr.New(apperr.FileTooLarge, fmt.Sprintf("this file is over the %d MB limit", maxBytes/mib))
	}
	if ev.StorageBytes+in.SizeBytes > int64(ents.EventCapGB)*gib {
		return Ticket{}, apperr.New(apperr.EventFull, "this event has run out of storage")
	}

	id := s.newID()
	key := fmt.Sprintf("tenants/%s/events/%s/%s/original", ev.TenantID, ev.ID, id)
	p, err := s.storage.PresignPost(ctx, key, in.ContentType, maxBytes, ticketTTL)
	if err != nil {
		return Ticket{}, err
	}
	err = s.repo.Insert(ctx, Upload{
		ID: id, TenantID: ev.TenantID, EventID: ev.ID, DeviceToken: deviceToken,
		Kind: in.Kind, Key: key, ContentType: in.ContentType, DeclaredBytes: in.SizeBytes,
		Status: StatusPending, CreatedAt: s.now(),
	})
	if err != nil {
		return Ticket{}, err
	}
	return Ticket{UploadID: id, URL: p.URL, Fields: p.Fields, ExpiresAt: s.now().Add(ticketTTL), MaxBytes: maxBytes}, nil
}

func statusError(st events.PublicStatus) error {
	switch st {
	case events.PublicOpen:
		return nil
	case events.PublicNotOpen:
		return apperr.New(apperr.WindowNotOpen, "uploads have not opened yet")
	case events.PublicClosed:
		return apperr.New(apperr.WindowClosed, "uploads are closed")
	case events.PublicExpired:
		return apperr.New(apperr.EventExpired, "this event has expired")
	case events.PublicDisabled:
		return apperr.New(apperr.EventDisabled, "this event is disabled")
	default:
		return apperr.New(apperr.EventReplaced, "this event link has been replaced")
	}
}

// Complete checks the uploaded object and marks the upload ready. It is safe to call twice.
func (s *Service) Complete(ctx context.Context, slug, deviceToken, uploadID string) (Upload, error) {
	ev, err := s.events.Resolve(ctx, slug)
	if err != nil {
		return Upload{}, err
	}
	up, err := s.repo.Get(ctx, ev.ID, uploadID)
	if err != nil {
		return Upload{}, err
	}
	if up.DeviceToken != deviceToken || up.Status == StatusDeleted {
		return Upload{}, apperr.New(apperr.NotFound, "upload not found")
	}
	if up.Status == StatusReady {
		return up, nil
	}

	st := s.events.GuestStatus(ev)
	if st == events.PublicClosed && !s.now().After(up.CreatedAt.Add(ticketTTL)) {
		st = events.PublicOpen // grace: the ticket is still valid
	}
	if err := statusError(st); err != nil {
		return Upload{}, err
	}

	obj, err := s.storage.Head(ctx, up.Key)
	if err != nil {
		return Upload{}, err
	}
	ents, err := s.ents.Entitlements(ctx, ev.TenantID)
	if err != nil {
		return Upload{}, err
	}
	maxBytes := int64(ents.PhotoMaxMB) * mib
	if up.Kind == KindVideo {
		maxBytes = int64(ents.VideoMaxMB) * mib
	}
	if obj.Size > maxBytes || obj.Size > up.DeclaredBytes {
		return Upload{}, s.reject(ctx, up, apperr.FileTooLarge, "this file is too large")
	}
	head, err := s.storage.ReadHead(ctx, up.Key, 16)
	if err != nil {
		return Upload{}, err
	}
	if !matchesType(up.ContentType, head) {
		return Upload{}, s.reject(ctx, up, apperr.FileTypeNotAllowed, "this file is not the type it claims to be")
	}
	if ev.StorageBytes+obj.Size > int64(ents.EventCapGB)*gib {
		return Upload{}, s.reject(ctx, up, apperr.EventFull, "this event has run out of storage")
	}

	moved, err := s.repo.MarkReady(ctx, ev.ID, uploadID, obj.Size)
	if err != nil {
		return Upload{}, err
	}
	if !moved {
		cur, err := s.repo.Get(ctx, ev.ID, uploadID)
		if err != nil {
			return Upload{}, err
		}
		if cur.Status == StatusReady {
			return cur, nil
		}
		return Upload{}, apperr.New(apperr.NotFound, "upload not found")
	}
	up.Status, up.SizeBytes = StatusReady, obj.Size
	if err := s.counter.IncrementCounts(ctx, ev.ID, deviceToken, up.Kind); err != nil {
		return Upload{}, err
	}
	if err := s.estore.AddStorage(ctx, ev.TenantID, ev.ID, obj.Size); err != nil {
		return Upload{}, err
	}
	return up, nil
}

// reject deletes the object, marks the upload deleted and returns the apperr.
func (s *Service) reject(ctx context.Context, up Upload, code apperr.Code, msg string) error {
	if err := s.storage.Delete(ctx, up.Key); err != nil {
		return err
	}
	if _, err := s.repo.MarkDeleted(ctx, up.EventID, up.ID); err != nil {
		return err
	}
	return apperr.New(code, msg)
}
