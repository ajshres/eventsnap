package zips_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"eventsnap/api/internal/events"
	"eventsnap/api/internal/notify"
	"eventsnap/api/internal/uploads"
	"eventsnap/api/internal/zips"
)

// Requirements: FR-C7, ADR 0017, ADR 0016.
//
// Interface these tests define (package zips):
//
//	type Option func(*Service)
//	func New(..., opts ...Option) *Service // existing arguments unchanged
//	func WithNotifier(m notify.Mailer, hostEmail func(ctx context.Context, tenantID string) (string, error), clientBaseURL string) Option
//
// When a job turns ready the Service sends the host one English email whose body links to
// {clientBaseURL}/events/{eventId}; no download, signed or zips/ link. A send error never fails the job.

type failingMailer struct{ calls int }

func (m *failingMailer) Send(context.Context, notify.Message) error {
	m.calls++
	return errors.New("smtp down")
}

type emailRig struct {
	svc  *zips.Service
	repo zips.Repo
}

func newEmailRig(t *testing.T, lister listUploads, mailer notify.Mailer) *emailRig {
	t.Helper()
	repo := zips.NewMemoryRepo()
	storage := uploads.NewFakeStorage()
	for _, u := range lister.list {
		storage.Put(u.Key, []byte("jpg-bytes"), u.ContentType)
	}
	ev := fakeEvents{byID: map[string]events.Event{"e1": {ID: "e1", TenantID: "t1", Slug: "anita-ram-wedding"}}}
	n := 0
	svc := zips.New(storage, repo, ev, lister, &recordRunner{},
		func() time.Time { return time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC) },
		func() string { n++; return fmt.Sprintf("job%d", n) },
		zips.WithNotifier(mailer, func(_ context.Context, tenantID string) (string, error) {
			if tenantID != "t1" {
				return "", errors.New("unknown tenant")
			}
			return "host@example.com", nil
		}, "https://app.eventsnap.test"))
	return &emailRig{svc: svc, repo: repo}
}

func oneUpload() []uploads.Upload {
	u, _ := finished("u1", "image/jpeg", uploads.KindPhoto, time.Date(2026, 12, 9, 18, 0, 0, 0, time.UTC), "jpg-bytes")
	return []uploads.Upload{u}
}

func TestReadyJobEmailsHostALinkToTheEventPage(t *testing.T) {
	mail := notify.NewFake()
	rig := newEmailRig(t, listUploads{list: oneUpload()}, mail)
	job, err := rig.svc.Start(context.Background(), "t1", "e1")
	if err != nil {
		t.Fatal(err)
	}
	if err := rig.svc.Build(context.Background(), job.ID); err != nil {
		t.Fatal(err)
	}
	sent := mail.Sent()
	if len(sent) != 1 {
		t.Fatalf("emails sent = %d, want 1", len(sent))
	}
	m := sent[0]
	if m.To != "host@example.com" {
		t.Errorf("To = %q, want host@example.com", m.To)
	}
	if m.Subject == "" || !strings.Contains(strings.ToLower(m.Subject), "zip") {
		t.Errorf("Subject = %q, want an English subject mentioning the ZIP", m.Subject)
	}
	link := "https://app.eventsnap.test/events/e1"
	for name, body := range map[string]string{"Text": m.Text, "HTML": m.HTML} {
		if !strings.Contains(body, link) {
			t.Errorf("%s body lacks the event page link %s: %q", name, link, body)
		}
		for _, bad := range []string{"zips/", "X-Amz", "Signature", ".zip", job.ID} {
			if strings.Contains(body, bad) {
				t.Errorf("%s body contains %q, which looks like a download link: %q", name, bad, body)
			}
		}
	}
}

func TestFailedJobSendsNoEmail(t *testing.T) {
	mail := notify.NewFake()
	rig := newEmailRig(t, listUploads{list: oneUpload(), err: errors.New("list failed"), n: new(int)}, mail)
	job, err := rig.svc.Start(context.Background(), "t1", "e1")
	if err != nil {
		t.Fatal(err)
	}
	if err := rig.svc.Build(context.Background(), job.ID); err == nil {
		t.Fatal("Build succeeded, want it to fail")
	}
	if n := len(mail.Sent()); n != 0 {
		t.Fatalf("emails sent for a failed job = %d, want 0", n)
	}
}

func TestMailerFailureDoesNotFailTheJob(t *testing.T) {
	mail := &failingMailer{}
	rig := newEmailRig(t, listUploads{list: oneUpload()}, mail)
	job, err := rig.svc.Start(context.Background(), "t1", "e1")
	if err != nil {
		t.Fatal(err)
	}
	if err := rig.svc.Build(context.Background(), job.ID); err != nil {
		t.Fatalf("Build = %v, want nil when only the email fails", err)
	}
	if mail.calls != 1 {
		t.Fatalf("send attempts = %d, want 1", mail.calls)
	}
	got, err := rig.svc.Get(context.Background(), "t1", "e1", job.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != zips.StatusReady {
		t.Fatalf("status = %s, want ready", got.Status)
	}
}

func TestSecondBuildOfTheSameJobSendsNoSecondEmail(t *testing.T) {
	mail := notify.NewFake()
	rig := newEmailRig(t, listUploads{list: oneUpload()}, mail)
	job, err := rig.svc.Start(context.Background(), "t1", "e1")
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := rig.svc.Build(context.Background(), job.ID); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(mail.Sent()); n != 1 {
		t.Fatalf("emails sent after two Builds = %d, want 1", n)
	}
}

// writeThenErrRepo performs the ready move and then reports an error: an ambiguous outcome.
type writeThenErrRepo struct{ zips.Repo }

func (r writeThenErrRepo) Transition(ctx context.Context, eventID, jobID string, from, to zips.Status, expireAt time.Time) (bool, error) {
	moved, err := r.Repo.Transition(ctx, eventID, jobID, from, to, expireAt)
	if to == zips.StatusReady {
		return moved, errors.New("connection reset after write")
	}
	return moved, err
}

// Interface this test defines (zips.Repo): ClaimNotify(ctx, eventID, jobID string) (bool, error),
// a conditional set of notifiedAt that is true only for the first caller.
func TestReadyEmailIsSentOnceEvenWhenTheReadyMoveReturnsAnErrorAfterWriting(t *testing.T) {
	ctx := context.Background()
	mail := notify.NewFake()
	rig := newEmailRig(t, listUploads{list: oneUpload()}, mail)
	storage := uploads.NewFakeStorage()
	lister := listUploads{list: oneUpload()}
	for _, u := range lister.list {
		storage.Put(u.Key, []byte("jpg-bytes"), u.ContentType)
	}
	ev := fakeEvents{byID: map[string]events.Event{"e1": {ID: "e1", TenantID: "t1", Slug: "anita-ram-wedding"}}}
	n := 0
	svc := zips.New(storage, writeThenErrRepo{rig.repo}, ev, lister, &recordRunner{},
		func() time.Time { return time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC) },
		func() string { n++; return fmt.Sprintf("job%d", n) },
		zips.WithNotifier(mail, func(context.Context, string) (string, error) { return "host@example.com", nil }, "https://app.eventsnap.test"))

	job, err := svc.Start(ctx, "t1", "e1")
	if err != nil {
		t.Fatal(err)
	}
	_ = svc.Build(ctx, job.ID) // may report the ambiguous error
	got, err := svc.Get(ctx, "t1", "e1", job.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != zips.StatusReady {
		t.Fatalf("status = %s, want ready", got.Status)
	}
	if c := len(mail.Sent()); c != 1 {
		t.Fatalf("emails after Build and Get = %d, want 1", c)
	}
	_ = svc.Build(ctx, job.ID)
	if _, err := svc.Get(ctx, "t1", "e1", job.ID); err != nil {
		t.Fatal(err)
	}
	if c := len(mail.Sent()); c != 1 {
		t.Fatalf("emails after a second Build and Get = %d, want still 1", c)
	}
}

func TestGetAfterTheReadyEmailWasSentSendsNothingMore(t *testing.T) {
	ctx := context.Background()
	mail := notify.NewFake()
	rig := newEmailRig(t, listUploads{list: oneUpload()}, mail)
	job, err := rig.svc.Start(ctx, "t1", "e1")
	if err != nil {
		t.Fatal(err)
	}
	if err := rig.svc.Build(ctx, job.ID); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if _, err := rig.svc.Get(ctx, "t1", "e1", job.ID); err != nil {
			t.Fatal(err)
		}
	}
	if c := len(mail.Sent()); c != 1 {
		t.Fatalf("emails after Build and two Gets = %d, want 1", c)
	}
}

type countingClaimRepo struct {
	zips.Repo
	claims int
}

func (r *countingClaimRepo) ClaimNotify(ctx context.Context, eventID, jobID string) (bool, error) {
	r.claims++
	return r.Repo.ClaimNotify(ctx, eventID, jobID)
}

func TestGetOfAnAlreadyNotifiedReadyJobDoesNotTryToClaimAgain(t *testing.T) {
	ctx := context.Background()
	mail := notify.NewFake()
	lister := listUploads{list: oneUpload()}
	storage := uploads.NewFakeStorage()
	for _, u := range lister.list {
		storage.Put(u.Key, []byte("jpg-bytes"), u.ContentType)
	}
	repo := &countingClaimRepo{Repo: zips.NewMemoryRepo()}
	ev := fakeEvents{byID: map[string]events.Event{"e1": {ID: "e1", TenantID: "t1", Slug: "anita-ram-wedding"}}}
	n := 0
	svc := zips.New(storage, repo, ev, lister, &recordRunner{},
		func() time.Time { return time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC) },
		func() string { n++; return fmt.Sprintf("job%d", n) },
		zips.WithNotifier(mail, func(context.Context, string) (string, error) { return "host@example.com", nil }, "https://app.eventsnap.test"))
	job, err := svc.Start(ctx, "t1", "e1")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Build(ctx, job.ID); err != nil {
		t.Fatal(err)
	}
	if len(mail.Sent()) != 1 {
		t.Fatalf("emails = %d, want 1", len(mail.Sent()))
	}
	before := repo.claims
	for i := 0; i < 3; i++ {
		if _, err := svc.Get(ctx, "t1", "e1", job.ID); err != nil {
			t.Fatal(err)
		}
	}
	if repo.claims != before {
		t.Fatalf("Gets of a notified ready job made %d ClaimNotify calls, want 0", repo.claims-before)
	}
}
