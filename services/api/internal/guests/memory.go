package guests

import (
	"context"
	"sync"
	"time"

	"eventsnap/api/internal/apperr"
)

type memoryRepo struct {
	mu       sync.Mutex
	sessions map[string]Session
	failures map[string][]time.Time
	locks    map[string]time.Time
}

// NewMemoryRepo returns an in-memory Repo for tests and local runs.
func NewMemoryRepo() Repo {
	return &memoryRepo{
		sessions: map[string]Session{},
		failures: map[string][]time.Time{},
		locks:    map[string]time.Time{},
	}
}

func sessionKey(eventID, token string) string { return eventID + "\x00" + token }

func (m *memoryRepo) Get(_ context.Context, eventID, token string) (Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[sessionKey(eventID, token)]
	if !ok {
		return Session{}, apperr.New(apperr.NotFound, "session not found")
	}
	return s, nil
}

func (m *memoryRepo) Put(_ context.Context, s Session) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	k := sessionKey(s.EventID, s.DeviceToken)
	if old, ok := m.sessions[k]; ok {
		s.PhotoCount, s.VideoCount = old.PhotoCount, old.VideoCount
	}
	m.sessions[k] = s
	return nil
}

func (m *memoryRepo) IncrementCounts(_ context.Context, eventID, token string, photos, videos int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	k := sessionKey(eventID, token)
	s, ok := m.sessions[k]
	if !ok {
		return apperr.New(apperr.NotFound, "session not found")
	}
	s.PhotoCount += photos
	s.VideoCount += videos
	m.sessions[k] = s
	return nil
}

func (m *memoryRepo) Reserve(_ context.Context, eventID, token string, video bool, limit int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	k := sessionKey(eventID, token)
	s, ok := m.sessions[k]
	if !ok {
		return apperr.New(apperr.NotFound, "session not found")
	}
	if video {
		if s.VideoCount >= limit {
			return apperr.New(apperr.GuestVideoLimit, "you have used all your videos")
		}
		s.VideoCount++
	} else {
		if s.PhotoCount >= limit {
			return apperr.New(apperr.GuestPhotoLimit, "you have used all your photos")
		}
		s.PhotoCount++
	}
	m.sessions[k] = s
	return nil
}

func (m *memoryRepo) Release(_ context.Context, eventID, token string, video bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	k := sessionKey(eventID, token)
	s, ok := m.sessions[k]
	if !ok {
		return apperr.New(apperr.NotFound, "session not found")
	}
	if video && s.VideoCount > 0 {
		s.VideoCount--
	} else if !video && s.PhotoCount > 0 {
		s.PhotoCount--
	}
	m.sessions[k] = s
	return nil
}

func (m *memoryRepo) Failures(_ context.Context, key string) (int, time.Time, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.failures[key]), m.locks[key], nil
}

func (m *memoryRepo) RecordFailure(_ context.Context, key string, now time.Time, window time.Duration) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	kept := m.failures[key][:0:0]
	for _, t := range m.failures[key] {
		if now.Sub(t) < window {
			kept = append(kept, t)
		}
	}
	kept = append(kept, now)
	m.failures[key] = kept
	return len(kept), nil
}

func (m *memoryRepo) LockUntil(_ context.Context, key string, until time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.locks[key] = until
	return nil
}

func (m *memoryRepo) ClearFailures(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.failures, key)
	delete(m.locks, key)
	return nil
}

func (m *memoryRepo) ReserveAttempt(_ context.Context, key string, now time.Time, window time.Duration, limit int) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	kept := m.failures[key][:0:0]
	for _, t := range m.failures[key] {
		if now.Sub(t) < window {
			kept = append(kept, t)
		}
	}
	m.failures[key] = kept
	if m.locks[key].After(now) || len(kept) >= limit {
		return 0, apperr.New(apperr.PinLocked, "too many attempts, try again later")
	}
	kept = append(kept, now)
	m.failures[key] = kept
	return len(kept), nil
}

func (m *memoryRepo) RefundAttempt(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if n := len(m.failures[key]); n > 0 {
		m.failures[key] = m.failures[key][:n-1]
	}
	return nil
}
