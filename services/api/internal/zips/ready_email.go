package zips

import (
	"context"
	"fmt"
	"html"
	"log/slog"
	"time"

	"eventsnap/api/internal/notify"
)

const emailTimeout = 10 * time.Second

type notifier struct {
	mailer    notify.Mailer
	hostEmail func(ctx context.Context, tenantID string) (string, error)
	baseURL   string
}

// Option configures a Service.
type Option func(*Service)

// WithNotifier emails the host when a job turns ready, with a link to the event page under clientBaseURL.
func WithNotifier(m notify.Mailer, hostEmail func(ctx context.Context, tenantID string) (string, error), clientBaseURL string) Option {
	return func(s *Service) { s.notify = &notifier{mailer: m, hostEmail: hostEmail, baseURL: clientBaseURL} }
}

// notifyIfReady re-reads the job and, when it is ready, claims and sends the email.
func (s *Service) notifyIfReady(ctx context.Context, jobID string) {
	if s.notify == nil {
		return
	}
	job, err := s.repo.GetByID(ctx, jobID)
	if err != nil {
		slog.Error("zip ready email: reread failed", "job_id", jobID, "err", err.Error())
		return
	}
	if job.Status == StatusReady {
		s.notifyOnce(ctx, job)
	}
}

// notifyOnce claims the email and sends it only for the winning claim; errors are logged.
// The claim is taken before sending, so a failed send is logged and never retried: at-most-once by design.
func (s *Service) notifyOnce(ctx context.Context, job Job) {
	if s.notify == nil || !job.NotifiedAt.IsZero() {
		return
	}
	claimed, err := s.repo.ClaimNotify(ctx, job.EventID, job.ID)
	if err != nil {
		slog.Error("zip ready email: claim failed", "job_id", job.ID, "err", err.Error())
		return
	}
	if claimed {
		s.notifyReady(ctx, job)
	}
}

// notifyReady emails the host; a failure is logged and never fails the job.
func (s *Service) notifyReady(ctx context.Context, job Job) {
	if s.notify == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), emailTimeout)
	defer cancel()
	to, err := s.notify.hostEmail(ctx, job.TenantID)
	if err == nil {
		link := s.notify.baseURL + "/events/" + job.EventID
		err = s.notify.mailer.Send(ctx, notify.Message{
			To:      to,
			Subject: "Your ZIP is ready",
			Text:    "Your ZIP of all event photos and videos is ready. Open your event page to download it:\n" + link + "\n",
			HTML: fmt.Sprintf(`<p>Your ZIP of all event photos and videos is ready.</p><p><a href="%s">Open your event page to download it</a></p>`,
				html.EscapeString(link)),
		})
	}
	if err != nil {
		slog.Error("zip ready email failed", "job_id", job.ID, "err", err.Error())
	}
}
