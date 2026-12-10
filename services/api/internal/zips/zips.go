// Package zips builds and serves the event's "download all" ZIP (ADR 0020).
package zips

import (
	"context"
	"time"

	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/events"
	"eventsnap/api/internal/uploads"
)

// Status is where a job is in its life.
type Status string

const (
	StatusPending Status = "pending"
	StatusRunning Status = "running"
	StatusReady   Status = "ready"
	StatusFailed  Status = "failed"
)

const linkTTL = 15 * time.Minute

// staleAfter is how long a job may stay pending or running before it counts as failed (ADR 0020).
const staleAfter = 15 * time.Minute

func (s *Service) isStale(j Job) bool {
	return (j.Status == StatusPending || j.Status == StatusRunning) && s.now().Sub(j.CreatedAt) >= staleAfter
}

// failStale marks a stale job failed (a lost race is fine) and returns its current state.
func (s *Service) failStale(ctx context.Context, j Job) (Job, error) {
	if _, err := s.repo.Transition(ctx, j.EventID, j.ID, j.Status, StatusFailed, s.now().Add(jobTTL)); err != nil {
		return Job{}, err
	}
	return s.repo.Get(ctx, j.TenantID, j.EventID, j.ID)
}

// jobTTL is how long a finished or failed job record is kept (ADR 0020).
const jobTTL = 24 * time.Hour

// Job is one ZIP build. PollAfterMs is filled by Start and Get; URL and ExpiresAt by Get.
type Job struct {
	ID          string
	TenantID    string
	EventID     string
	Status      Status
	FileCount   int
	TotalBytes  int64
	CreatedAt   time.Time
	PollAfterMs int
	URL         string
	ExpiresAt   time.Time
	NotifiedAt  time.Time
	ExpireAt    time.Time // start + 15 min + 24 h, reset to finish + 24 h; the TTL index removes the record then
}

// Repo stores jobs.
type Repo interface {
	// Insert stores j unless the event already has an active job; then it returns that one and false.
	Insert(ctx context.Context, j Job) (Job, bool, error)
	// Get is tenant- and event-scoped; NotFound otherwise.
	Get(ctx context.Context, tenantID, eventID, jobID string) (Job, error)
	// GetByID finds a job by id alone (for the Runner); NotFound otherwise.
	GetByID(ctx context.Context, jobID string) (Job, error)
	// ActiveFor returns the event's pending or running job.
	ActiveFor(ctx context.Context, eventID string) (Job, bool, error)
	// Transition moves a job from one status to another; true only for the call that made the move.
	// A non-zero expireAt is stored as the job's ExpireAt; zero leaves it unchanged.
	Transition(ctx context.Context, eventID, jobID string, from, to Status, expireAt time.Time) (bool, error)
	// ClaimNotify sets notifiedAt once; true only for the first caller. NotFound for an unknown job.
	ClaimNotify(ctx context.Context, eventID, jobID string) (bool, error)
}

// Events is the slice of the events module zips needs.
type Events interface {
	ForTenant(ctx context.Context, tenantID, eventID string) (events.Event, error)
}

// Uploads lists the ready and hidden uploads of an event.
type Uploads interface {
	ListFinished(ctx context.Context, tenantID, eventID string) ([]uploads.Upload, error)
}

// Runner builds a job in the background.
type Runner interface {
	Run(jobID string)
}

// Service starts and reports ZIP jobs.
type Service struct {
	storage uploads.Storage
	repo    Repo
	events  Events
	uploads Uploads
	runner  Runner
	now     func() time.Time
	newID   func() string
	notify  *notifier
}

// New builds a Service.
func New(storage uploads.Storage, repo Repo, ev Events, up Uploads, runner Runner, now func() time.Time, newID func() string, opts ...Option) *Service {
	s := &Service{storage: storage, repo: repo, events: ev, uploads: up, runner: runner, now: now, newID: newID}
	for _, o := range opts {
		o(s)
	}
	return s
}

// Start returns the event's active job, or creates one and runs it.
func (s *Service) Start(ctx context.Context, tenantID, eventID string) (Job, error) {
	if _, err := s.events.ForTenant(ctx, tenantID, eventID); err != nil {
		return Job{}, err
	}
	list, err := s.uploads.ListFinished(ctx, tenantID, eventID)
	if err != nil {
		return Job{}, err
	}
	if len(list) == 0 {
		return Job{}, apperr.New(apperr.InvalidRequest, "nothing to download")
	}
	if active, ok, err := s.repo.ActiveFor(ctx, eventID); err != nil {
		return Job{}, err
	} else if ok && s.isStale(active) {
		if _, err := s.failStale(ctx, active); err != nil {
			return Job{}, err
		}
	}
	var total int64
	for _, u := range list {
		total += u.SizeBytes
	}
	job, created, err := s.repo.Insert(ctx, Job{ID: s.newID(), TenantID: tenantID, EventID: eventID,
		Status: StatusPending, FileCount: len(list), TotalBytes: total, CreatedAt: s.now(),
		ExpireAt: s.now().Add(staleAfter + jobTTL)})
	if err != nil {
		return Job{}, err
	}
	if created {
		s.runner.Run(job.ID)
	}
	job.PollAfterMs = pollAfterMs(job, s.now().Sub(job.CreatedAt))
	return job, nil
}

// Get returns a job with its poll interval and, when ready, a fresh download link.
func (s *Service) Get(ctx context.Context, tenantID, eventID, jobID string) (Job, error) {
	ev, err := s.events.ForTenant(ctx, tenantID, eventID)
	if err != nil {
		return Job{}, err
	}
	job, err := s.repo.Get(ctx, tenantID, eventID, jobID)
	if err != nil {
		return Job{}, err
	}
	if s.isStale(job) {
		if job, err = s.failStale(ctx, job); err != nil {
			return Job{}, err
		}
	}
	now := s.now()
	job.PollAfterMs = pollAfterMs(job, now.Sub(job.CreatedAt))
	if job.Status == StatusReady {
		url, err := s.storage.PresignGet(ctx, Key(tenantID, eventID, jobID), linkTTL, ev.Slug+".zip")
		if err != nil {
			return Job{}, err
		}
		job.URL, job.ExpiresAt = url, now.Add(linkTTL)
		s.notifyOnce(ctx, job)
	}
	return job, nil
}

// Key is the storage key of a job's ZIP.
func Key(tenantID, eventID, jobID string) string {
	return "zips/" + tenantID + "/" + eventID + "/" + jobID + ".zip"
}

// Poll rule constants (ADR 0020). Heavy jobs are those over heavyBytes or heavyFiles.
const (
	heavyBytes     = 500_000_000
	heavyFiles     = 500
	heavyWindow    = 60 * time.Second
	heavyPollEarly = 5000
	heavyPollLate  = 15000
	lightWindow    = 10 * time.Second
	lightPollEarly = 1000
	lightPollLate  = 3000
)

// pollAfterMs: heavy jobs (over heavyBytes or heavyFiles) are polled every heavyPollEarly ms for
// their first heavyWindow, then heavyPollLate; light ones every lightPollEarly ms for lightWindow, then lightPollLate.
func pollAfterMs(j Job, age time.Duration) int {
	if j.TotalBytes > heavyBytes || j.FileCount > heavyFiles {
		if age < heavyWindow {
			return heavyPollEarly
		}
		return heavyPollLate
	}
	if age < lightWindow {
		return lightPollEarly
	}
	return lightPollLate
}
