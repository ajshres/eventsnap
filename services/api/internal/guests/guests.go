// Package guests owns guest sessions: joining an event (PIN check, lockout)
// and per-guest upload allowance.
package guests

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/netip"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"eventsnap/api/internal/accounts"
	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/events"
)

const (
	minDeviceTokenLen = 16
	maxDisplayName    = 60
	maxPinFailures    = 5
	maxIPPinFailures  = 20
	pinWindow         = 15 * time.Minute
	pinLockout        = 15 * time.Minute
)

// Session is one guest device's membership of one event.
type Session struct {
	ID, EventID, TenantID, DeviceToken, DisplayName string
	PhotoCount, VideoCount                          int
	LastSeenAt                                      time.Time
}

// Allowance is what a guest may still upload.
type Allowance struct{ PhotosLeft, VideosLeft int }

// Events is the slice of the events module guests needs.
type Events interface {
	Resolve(ctx context.Context, slug string) (events.Event, error)
	GuestStatus(events.Event) events.PublicStatus
}

// Entitlements is the slice of the accounts module guests needs.
type Entitlements interface {
	Entitlements(ctx context.Context, tenantID string) (accounts.Entitlements, error)
}

// Repo stores sessions and PIN failure counters. Get returns a NotFound
// apperr when no session exists.
type Repo interface {
	Get(ctx context.Context, eventID, deviceToken string) (Session, error)
	// Put stores the session. Put never changes the photo or video counts of an
	// existing session; only Reserve, Release and IncrementCounts do.
	Put(ctx context.Context, s Session) error
	IncrementCounts(ctx context.Context, eventID, deviceToken string, photos, videos int) error
	// Reserve atomically adds one to the guest's photo (or video) count unless it
	// is already at limit (GuestPhotoLimit / GuestVideoLimit). NotFound without a session.
	Reserve(ctx context.Context, eventID, deviceToken string, video bool, limit int) error
	// Release gives back one reserved photo (or video).
	Release(ctx context.Context, eventID, deviceToken string, video bool) error
	Failures(ctx context.Context, key string) (count int, lockedUntil time.Time, err error)
	// ReserveAttempt atomically counts one try unless the key is locked or already
	// at limit failures in the window (PinLocked, nothing counted). Returns the new count.
	ReserveAttempt(ctx context.Context, key string, now time.Time, window time.Duration, limit int) (int, error)
	// RefundAttempt gives back one counted try, never below zero.
	RefundAttempt(ctx context.Context, key string) error
	RecordFailure(ctx context.Context, key string, now time.Time, window time.Duration) (count int, err error)
	LockUntil(ctx context.Context, key string, until time.Time) error
	ClearFailures(ctx context.Context, key string) error
}

// StartInput is what a guest sends to join an event.
type StartInput struct{ DeviceToken, IP, Pin, DisplayName string }

// Service is the guests module.
type Service struct {
	repo   Repo
	events Events
	ents   Entitlements
	now    func() time.Time
}

// New builds a Service.
func New(repo Repo, ev Events, ents Entitlements, now func() time.Time) *Service {
	return &Service{repo: repo, events: ev, ents: ents, now: now}
}

// Start joins (or rejoins) an event and returns the session and allowance.
func (s *Service) Start(ctx context.Context, slug string, in StartInput) (Session, Allowance, error) {
	if len(in.DeviceToken) < minDeviceTokenLen {
		return Session{}, Allowance{}, apperr.New(apperr.InvalidRequest, "device token required")
	}
	if utf8.RuneCountInString(in.DisplayName) > maxDisplayName {
		return Session{}, Allowance{}, apperr.New(apperr.InvalidRequest, "display name too long")
	}
	ev, err := s.events.Resolve(ctx, slug)
	if err != nil {
		return Session{}, Allowance{}, err
	}
	if err := statusError(s.events.GuestStatus(ev)); err != nil {
		return Session{}, Allowance{}, err
	}
	now := s.now()
	if ev.PinHash != "" {
		if err := s.checkPin(ctx, ev, in, now); err != nil {
			return Session{}, Allowance{}, err
		}
	}

	sess, err := s.repo.Get(ctx, ev.ID, in.DeviceToken)
	switch {
	case err == nil:
	case apperr.CodeOf(err) == apperr.NotFound:
		id, ierr := newID()
		if ierr != nil {
			return Session{}, Allowance{}, ierr
		}
		sess = Session{ID: id, EventID: ev.ID, TenantID: ev.TenantID, DeviceToken: in.DeviceToken}
	default:
		return Session{}, Allowance{}, err
	}
	sess.LastSeenAt = now
	if in.DisplayName != "" {
		sess.DisplayName = in.DisplayName
	}
	if err := s.repo.Put(ctx, sess); err != nil {
		return Session{}, Allowance{}, err
	}
	ents, err := s.ents.Entitlements(ctx, ev.TenantID)
	if err != nil {
		return Session{}, Allowance{}, err
	}
	return sess, allowanceOf(sess, ents), nil
}

// Allowance returns an existing session and what it may still upload.
func (s *Service) Allowance(ctx context.Context, eventID, deviceToken string, ents accounts.Entitlements) (Session, Allowance, error) {
	sess, err := s.repo.Get(ctx, eventID, deviceToken)
	if err != nil {
		return Session{}, Allowance{}, err
	}
	return sess, allowanceOf(sess, ents), nil
}

// Session returns the device's session and allowance, or Forbidden when the
// device has no session for the event.
func (s *Service) Session(ctx context.Context, eventID, deviceToken string, ents accounts.Entitlements) (Session, Allowance, error) {
	sess, al, err := s.Allowance(ctx, eventID, deviceToken, ents)
	if apperr.CodeOf(err) == apperr.NotFound {
		return Session{}, Allowance{}, apperr.New(apperr.Forbidden, "no session for this device")
	}
	return sess, al, err
}

func (s *Service) checkPin(ctx context.Context, ev events.Event, in StartInput, now time.Time) error {
	devKey := "pin:" + ev.ID + ":dev:" + in.DeviceToken
	ipKey := "pin:" + ev.ID + ":ip:" + ipGroup(in.IP)
	if in.Pin == "" {
		for _, k := range []string{devKey, ipKey} {
			_, until, err := s.repo.Failures(ctx, k)
			if err != nil {
				return err
			}
			if until.After(now) {
				return apperr.New(apperr.PinLocked, "too many attempts, try again later")
			}
		}
		return apperr.New(apperr.PinRequired, "PIN required")
	}
	devN, err := s.repo.ReserveAttempt(ctx, devKey, now, pinWindow, maxPinFailures)
	if err != nil {
		return err
	}
	ipN, err := s.repo.ReserveAttempt(ctx, ipKey, now, pinWindow, maxIPPinFailures)
	if err != nil {
		if rerr := s.repo.RefundAttempt(ctx, devKey); rerr != nil {
			return rerr
		}
		return err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(ev.PinHash), []byte(in.Pin)); err != nil {
		if !errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return err
		}
		locked := false
		for _, k := range []struct {
			key      string
			n, limit int
		}{{devKey, devN, maxPinFailures}, {ipKey, ipN, maxIPPinFailures}} {
			if k.n >= k.limit {
				if err := s.repo.LockUntil(ctx, k.key, now.Add(pinLockout)); err != nil {
					return err
				}
				locked = true
			}
		}
		if locked {
			return apperr.New(apperr.PinLocked, "too many attempts, try again later")
		}
		left := min(maxPinFailures-devN, maxIPPinFailures-ipN)
		return apperr.New(apperr.PinInvalid, "wrong PIN").WithAttemptsLeft(left)
	}
	if err := s.repo.RefundAttempt(ctx, ipKey); err != nil {
		return err
	}
	return s.repo.ClearFailures(ctx, devKey)
}

func statusError(st events.PublicStatus) error {
	switch st {
	case events.PublicOpen:
		return nil
	case events.PublicNotOpen:
		return apperr.New(apperr.WindowNotOpen, "event is not open yet")
	case events.PublicClosed:
		return apperr.New(apperr.WindowClosed, "event is closed")
	case events.PublicExpired:
		return apperr.New(apperr.EventExpired, "event has expired")
	case events.PublicDisabled:
		return apperr.New(apperr.EventDisabled, "event is disabled")
	default:
		return apperr.New(apperr.NotFound, "event not found")
	}
}

func allowanceOf(s Session, e accounts.Entitlements) Allowance {
	return Allowance{
		PhotosLeft: max(0, e.PhotosPerGuest-s.PhotoCount),
		VideosLeft: max(0, e.VideosPerGuest-s.VideoCount),
	}
}

func newID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// Reserve takes one photo (or video) slot from the guest's allowance, refusing at limit.
func (s *Service) Reserve(ctx context.Context, eventID, deviceToken string, video bool, limit int) error {
	return s.repo.Reserve(ctx, eventID, deviceToken, video, limit)
}

// Release gives back a slot taken by Reserve.
func (s *Service) Release(ctx context.Context, eventID, deviceToken string, video bool) error {
	return s.repo.Release(ctx, eventID, deviceToken, video)
}

// ipGroup is the IP lockout identity: IPv4 (or IPv4-mapped IPv6) as itself,
// any other IPv6 by its /64 prefix, an unparsable value unchanged.
func ipGroup(ip string) string {
	a, err := netip.ParseAddr(ip)
	if err != nil {
		return ip
	}
	a = a.Unmap()
	if a.Is4() {
		return a.String()
	}
	return netip.PrefixFrom(a, 64).Masked().String()
}
