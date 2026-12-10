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

// claimLease is how long a Complete holds an upload in completing before another
// Complete may take it over (a crashed holder). Longer than one Complete can take.
const claimLease = 2 * time.Minute

// finishTimeout bounds the detached store calls that finish a Complete.
const finishTimeout = 10 * time.Second

// A Complete that loses the claim re-reads the upload, sleeping waitFirst and
// doubling, for at most waitBudget in total.
const (
	waitFirst  = 25 * time.Millisecond
	waitBudget = 5 * time.Second
)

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
	// StatusCompleting is internal: one Complete holds the upload. Never shown in
	// API responses; callers outside this module treat it as pending.
	StatusCompleting Status = "completing"
	StatusReady      Status = "ready"
	// StatusHidden is a ready upload the host hid from the gallery; it still counts
	// and still occupies storage, and it is a finished state like ready.
	StatusHidden  Status = "hidden"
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
	ClaimedAt                          time.Time // set while completing
	ThumbKey                           string    // gallery thumbnail object key; empty when none
}

// Repo stores uploads. Get returns a NotFound apperr when the upload does not exist.
type Repo interface {
	Insert(ctx context.Context, u Upload) error
	Get(ctx context.Context, eventID, uploadID string) (Upload, error)
	Update(ctx context.Context, u Upload) error
	// Claim atomically moves a pending upload to completing (ClaimedAt = now), or
	// takes over a completing one whose ClaimedAt+lease <= now. It reports true only
	// for the call that made the move; NotFound when the upload does not exist.
	Claim(ctx context.Context, eventID, uploadID string, now time.Time, lease time.Duration) (bool, error)
	// Unclaim moves a completing upload whose ClaimedAt equals claimedAt back to
	// pending. It reports false (and changes nothing) when the upload is not
	// completing or was claimed again since; NotFound when it does not exist.
	Unclaim(ctx context.Context, eventID, uploadID string, claimedAt time.Time) (bool, error)
	// MarkReady moves a pending or completing upload to ready with its size. It
	// reports true only for the call that made the move; NotFound when the upload
	// does not exist.
	MarkReady(ctx context.Context, eventID, uploadID string, size int64) (bool, error)
	// SetThumbKey records the gallery thumbnail's object key. NotFound when the upload
	// does not exist in that event.
	SetThumbKey(ctx context.Context, eventID, uploadID, key string) error
	// MarkDeleted moves a pending or completing upload to deleted, with the same conditional rule.
	MarkDeleted(ctx context.Context, eventID, uploadID string) (bool, error)
	// MarkHidden flips a ready upload to hidden (hidden=true) or a hidden one back to
	// ready, in one step; idempotent. NotFound for any other state or scope.
	MarkHidden(ctx context.Context, tenantID, eventID, uploadID string, hidden bool) (Upload, error)
	// MarkDeletedFinished moves a ready or hidden upload to deleted in one step and returns
	// it as it was just before. NotFound for any other state or scope.
	MarkDeletedFinished(ctx context.Context, tenantID, eventID, uploadID string) (Upload, error)
	// RestoreDeleted moves a deleted upload back to ready or hidden (to) in one step; it
	// undoes MarkDeletedFinished when the delete cannot finish. NotFound for any other state or scope.
	RestoreDeleted(ctx context.Context, tenantID, eventID, uploadID string, to Status) error
	// CountReady counts the event's ready (and hidden) photos and videos and the distinct
	// devices with at least one ready upload. Scoped to the tenant: an event of
	// another tenant counts as zero.
	CountReady(ctx context.Context, tenantID, eventID string) (photos, videos, guests int, err error)
	// ListReady returns the tenant's event's ready uploads, newest first (CreatedAt
	// desc, then ID desc), strictly after the cursor (zero = from the start), at most
	// limit, of one kind when kind is not empty.
	ListReady(ctx context.Context, tenantID, eventID string, kind Kind, after ListCursor, limit int) ([]Upload, error)
}

// Events is the slice of the events module uploads needs.
type Events interface {
	Resolve(ctx context.Context, slug string) (events.Event, error)
	GuestStatus(events.Event) events.PublicStatus
	// ForTenant returns the tenant's event, or NotFound when unknown or another tenant's.
	ForTenant(ctx context.Context, tenantID, eventID string) (events.Event, error)
}

// Guests is the slice of the guests module uploads needs.
type Guests interface {
	Allowance(ctx context.Context, eventID, deviceToken string, ents accounts.Entitlements) (guests.Session, guests.Allowance, error)
}

// Entitlements is the slice of the accounts module uploads needs.
type Entitlements interface {
	Entitlements(ctx context.Context, tenantID string) (accounts.Entitlements, error)
}

// Counter holds a guest's used photo and video counts. Reserve atomically takes
// one slot unless the count is already at limit (GuestPhotoLimit or
// GuestVideoLimit); Release gives it back.
type Counter interface {
	Reserve(ctx context.Context, eventID, deviceToken string, kind Kind, limit int) error
	Release(ctx context.Context, eventID, deviceToken string, kind Kind) error
}

// EventStorage holds an event's stored bytes. AddStorageWithinCap atomically
// adds unless the total would pass capBytes (EventFull); RemoveStorage subtracts.
type EventStorage interface {
	AddStorageWithinCap(ctx context.Context, tenantID, eventID string, bytes, capBytes int64) error
	RemoveStorage(ctx context.Context, tenantID, eventID string, bytes int64) error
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
	Thumb     *ThumbTicket // photos only
}

// ThumbTicket is the presigned POST for the browser-made JPEG thumbnail.
type ThumbTicket struct {
	URL      string
	Fields   map[string]string
	MaxBytes int64
}

// thumbMaxBytes caps a gallery thumbnail upload (ADR 0022).
const thumbMaxBytes = int64(200 * 1024)

func thumbKey(tenantID, eventID, uploadID string) string {
	return fmt.Sprintf("thumbs/tenants/%s/events/%s/%s.jpg", tenantID, eventID, uploadID)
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
	sleep   func(time.Duration)
}

// Option changes how a Service is built.
type Option func(*Service)

// WithSleeper replaces time.Sleep for the wait of a Complete that lost the claim.
func WithSleeper(sleep func(time.Duration)) Option { return func(s *Service) { s.sleep = sleep } }

// New builds a Service.
func New(storage Storage, repo Repo, ev Events, g Guests, ents Entitlements, counter Counter, estore EventStorage, now func() time.Time, newID func() string, opts ...Option) *Service {
	s := &Service{storage: storage, repo: repo, events: ev, guests: g, ents: ents, counter: counter, estore: estore, now: now, newID: newID, sleep: time.Sleep}
	for _, o := range opts {
		o(s)
	}
	return s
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
	var thumb *ThumbTicket
	if in.Kind == KindPhoto {
		tp, err := s.storage.PresignPost(ctx, thumbKey(ev.TenantID, ev.ID, id), "image/jpeg", thumbMaxBytes, ticketTTL)
		if err != nil {
			return Ticket{}, err
		}
		thumb = &ThumbTicket{URL: tp.URL, Fields: tp.Fields, MaxBytes: thumbMaxBytes}
	}
	err = s.repo.Insert(ctx, Upload{
		ID: id, TenantID: ev.TenantID, EventID: ev.ID, DeviceToken: deviceToken,
		Kind: in.Kind, Key: key, ContentType: in.ContentType, DeclaredBytes: in.SizeBytes,
		Status: StatusPending, CreatedAt: s.now(),
	})
	if err != nil {
		return Ticket{}, err
	}
	return Ticket{UploadID: id, URL: p.URL, Fields: p.Fields, ExpiresAt: s.now().Add(ticketTTL), MaxBytes: maxBytes, Thumb: thumb}, nil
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
	if up.Status == StatusReady || up.Status == StatusHidden {
		return up, nil
	}

	st := s.events.GuestStatus(ev)
	if st == events.PublicClosed && !s.now().After(up.CreatedAt.Add(ticketTTL)) {
		st = events.PublicOpen // grace: the ticket is still valid
	}
	if err := statusError(st); err != nil {
		return Upload{}, err
	}

	// Only the claim holder checks, counts, marks and rejects; others wait for it.
	claimedAt := s.now()
	held, err := s.repo.Claim(ctx, ev.ID, uploadID, claimedAt, claimLease)
	if err != nil {
		return Upload{}, err
	}
	if !held {
		return s.awaitHolder(ctx, ev.ID, uploadID)
	}
	// unclaim hands the claim back after a transient failure, so a retry can run;
	// it returns err unchanged. A holder whose lease was taken over changes nothing.
	unclaim := func(err error) (Upload, error) {
		_, _ = s.repo.Unclaim(context.WithoutCancel(ctx), ev.ID, uploadID, claimedAt)
		return Upload{}, err
	}

	obj, err := s.storage.Head(ctx, up.Key)
	if err != nil {
		return unclaim(err)
	}
	ents, err := s.ents.Entitlements(ctx, ev.TenantID)
	if err != nil {
		return unclaim(err)
	}
	maxBytes := int64(ents.PhotoMaxMB) * mib
	if up.Kind == KindVideo {
		maxBytes = int64(ents.VideoMaxMB) * mib
	}
	if obj.Size > maxBytes || obj.Size > up.DeclaredBytes {
		return s.reject(ctx, up, claimedAt, apperr.New(apperr.FileTooLarge, "this file is too large"))
	}
	head, err := s.storage.ReadHead(ctx, up.Key, 16)
	if err != nil {
		return unclaim(err)
	}
	if !matchesType(up.ContentType, head) {
		return s.reject(ctx, up, claimedAt, apperr.New(apperr.FileTypeNotAllowed, "this file is not the type it claims to be"))
	}

	// Reserve the guest's slot, then the event's bytes, then make the move; undo in
	// reverse order on any failure. A crash between steps can only leave a slot or
	// bytes held without a ready upload, never an upload past the limits.
	limit := ents.PhotosPerGuest
	if up.Kind == KindVideo {
		limit = ents.VideosPerGuest
	}
	if err := s.counter.Reserve(ctx, ev.ID, deviceToken, up.Kind, limit); err != nil {
		if c := apperr.CodeOf(err); c == apperr.GuestPhotoLimit || c == apperr.GuestVideoLimit {
			return s.reject(ctx, up, claimedAt, err)
		}
		return unclaim(err)
	}
	release := func() { _ = s.counter.Release(context.WithoutCancel(ctx), ev.ID, deviceToken, up.Kind) }
	if err := s.estore.AddStorageWithinCap(ctx, ev.TenantID, ev.ID, obj.Size, int64(ents.EventCapGB)*gib); err != nil {
		release()
		if apperr.CodeOf(err) == apperr.EventFull {
			return s.reject(ctx, up, claimedAt, apperr.New(apperr.EventFull, "this event has run out of storage"))
		}
		return unclaim(err)
	}
	unreserve := func() {
		_ = s.estore.RemoveStorage(context.WithoutCancel(ctx), ev.TenantID, ev.ID, obj.Size)
		release()
	}

	// The move runs detached from the request so a cancelled caller still finishes
	// it, but under a deadline so a hung store cannot hold the claim forever.
	fctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), finishTimeout)
	defer cancel()
	moved, err := s.repo.MarkReady(fctx, ev.ID, uploadID, obj.Size)
	if err != nil {
		// An errored write may still have been applied (ambiguous outcome). If the
		// upload is in fact ready or hidden, the reservations belong to it: keep them.
		cur, gerr := s.repo.Get(fctx, ev.ID, uploadID)
		if gerr != nil {
			// Unknown outcome: keep the reservations. A held slot is the accepted
			// direction (it only holds extra), never passing a limit.
			_, _ = unclaim(err)
			return Upload{}, err
		}
		if cur.Status == StatusReady || cur.Status == StatusHidden {
			// A lease takeover can make two holders both keep reservations for one
			// ready upload. That double count only holds extra, never passes a limit.
			return cur, nil
		}
		unreserve()
		return unclaim(err)
	}
	if !moved {
		unreserve()
		cur, err := s.repo.Get(ctx, ev.ID, uploadID)
		if err != nil {
			return Upload{}, err
		}
		if cur.Status == StatusReady || cur.Status == StatusHidden {
			return cur, nil
		}
		return Upload{}, apperr.New(apperr.NotFound, "upload not found")
	}
	up.Status, up.SizeBytes = StatusReady, obj.Size
	if up.Kind == KindPhoto {
		up.ThumbKey = s.acceptThumbnail(fctx, ev.TenantID, ev.ID, uploadID)
	}
	return up, nil
}

// acceptThumbnail records the browser-made thumbnail when it is a small JPEG and drops
// it otherwise. It never fails Complete: any error leaves the upload without a thumbnail.
func (s *Service) acceptThumbnail(ctx context.Context, tenantID, eventID, uploadID string) string {
	key := thumbKey(tenantID, eventID, uploadID)
	obj, err := s.storage.Head(ctx, key)
	if err != nil {
		return ""
	}
	if obj.Size <= thumbMaxBytes {
		head, err := s.storage.ReadHead(ctx, key, 3)
		if err != nil {
			return ""
		}
		if matchesType("image/jpeg", head) {
			if err := s.repo.SetThumbKey(ctx, eventID, uploadID, key); err != nil {
				return ""
			}
			return key
		}
	}
	_ = s.storage.Delete(ctx, key)
	return ""
}

// awaitHolder re-reads an upload another Complete holds, with doubling backoff,
// until it leaves completing: ready is returned, deleted is NotFound, and back to
// pending (holder failed) or still completing after waitBudget is UploadInProgress.
func (s *Service) awaitHolder(ctx context.Context, eventID, uploadID string) (Upload, error) {
	var slept time.Duration
	wait := waitFirst
	for {
		cur, err := s.repo.Get(ctx, eventID, uploadID)
		if err != nil {
			return Upload{}, err
		}
		switch cur.Status {
		case StatusReady, StatusHidden:
			return cur, nil
		case StatusPending:
			// The holder failed and handed the claim back; the caller may retry.
			return Upload{}, apperr.New(apperr.UploadInProgress, "this upload is still being confirmed, try again shortly")
		case StatusCompleting:
		default:
			return Upload{}, apperr.New(apperr.NotFound, "upload not found")
		}
		if slept >= waitBudget || ctx.Err() != nil {
			return Upload{}, apperr.New(apperr.UploadInProgress, "this upload is still being confirmed, try again shortly")
		}
		d := min(wait, waitBudget-slept)
		s.sleep(d)
		slept += d
		wait *= 2
	}
}

// reject marks the upload deleted and, only if that move happened, deletes the
// object and returns refusal. If a concurrent Complete made the upload ready
// first, the object is kept and the ready upload is returned. If MarkDeleted
// fails, the claim taken at claimedAt is handed back so a retry can run.
func (s *Service) reject(ctx context.Context, up Upload, claimedAt time.Time, refusal error) (Upload, error) {
	moved, err := s.repo.MarkDeleted(ctx, up.EventID, up.ID)
	if err != nil {
		_, _ = s.repo.Unclaim(context.WithoutCancel(ctx), up.EventID, up.ID, claimedAt)
		return Upload{}, err
	}
	if !moved {
		cur, err := s.repo.Get(ctx, up.EventID, up.ID)
		if err != nil {
			return Upload{}, err
		}
		if cur.Status == StatusReady || cur.Status == StatusHidden {
			return cur, nil
		}
		return Upload{}, refusal
	}
	if err := s.storage.Delete(ctx, up.Key); err != nil {
		return Upload{}, err
	}
	return Upload{}, refusal
}
