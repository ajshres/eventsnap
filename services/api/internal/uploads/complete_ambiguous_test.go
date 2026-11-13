package uploads_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"eventsnap/api/internal/uploads"
)

// ambiguousRepo wraps a Repo so MarkReady behaves like a driver talking to a server.
type ambiguousRepo struct {
	uploads.Repo
	mode   string // "applyThenErr", "cancelThenCall", "failNoApply"
	cancel context.CancelFunc

	marked        bool
	markDeadline  time.Time
	markHasDL     bool
	getAfterMarks []time.Time // deadlines of Get calls made after MarkReady ran; zero = none
}

func (r *ambiguousRepo) Get(ctx context.Context, eventID, uploadID string) (uploads.Upload, error) {
	if r.marked {
		dl, _ := ctx.Deadline()
		r.getAfterMarks = append(r.getAfterMarks, dl)
		if r.mode == "applyThenErrGetFails" {
			return uploads.Upload{}, errors.New("re-read failed: connection still down")
		}
	}
	return r.Repo.Get(ctx, eventID, uploadID)
}

func (r *ambiguousRepo) MarkReady(ctx context.Context, eventID, uploadID string, size int64) (bool, error) {
	r.markDeadline, r.markHasDL = ctx.Deadline()
	defer func() { r.marked = true }()
	switch r.mode {
	case "applyThenErr", "applyThenErrGetFails":
		if _, err := r.Repo.MarkReady(context.WithoutCancel(ctx), eventID, uploadID, size); err != nil {
			return false, err
		}
		return false, errors.New("connection reset after the server applied the update")
	case "cancelThenCall":
		r.cancel()
		if ctx.Err() != nil {
			// the request was cancelled: the server still applies it, the client sees the error
			_, _ = r.Repo.MarkReady(context.WithoutCancel(ctx), eventID, uploadID, size)
			return false, ctx.Err()
		}
		return r.Repo.MarkReady(ctx, eventID, uploadID, size)
	default:
		return false, errors.New("write failed, nothing applied")
	}
}

func ambiguousSetup(t *testing.T, mode string) (*harness, *uploads.Service, *limitedCounter, *cappedStorage, uploads.Ticket, context.Context) {
	t.Helper()
	h := newHarness()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	h.repo = &ambiguousRepo{Repo: h.repo, mode: mode, cancel: cancel}
	counter, estore := newLimitedCounter(), &cappedStorage{}
	svc := serviceWith(h, counter, estore)
	tk := beginAndPutWith(t, h, svc, 2*mib)
	return h, svc, counter, estore, tk, ctx
}

func TestCompleteKeepsSlotAndBytesWhenMarkReadyAppliedThenErrored(t *testing.T) {
	h, svc, counter, estore, tk, _ := ambiguousSetup(t, "applyThenErr")

	up, err := svc.Complete(context.Background(), slug, device, tk.UploadID)
	if err != nil || up.Status != uploads.StatusReady {
		t.Fatalf("Complete = %+v, %v; want the ready upload and no error", up, err)
	}
	if got := counter.photoCount("e1", device); got != 1 {
		t.Errorf("guest photo count = %d, want 1 (slot kept)", got)
	}
	if estore.usedBytes() != 2*mib {
		t.Errorf("event bytes = %d, want %d (kept)", estore.usedBytes(), 2*mib)
	}
	_ = h
}

func TestCompleteCancelledBeforeMarkReadyStillFinishesTheMove(t *testing.T) {
	h, svc, counter, estore, tk, ctx := ambiguousSetup(t, "cancelThenCall")

	up, err := svc.Complete(ctx, slug, device, tk.UploadID)
	stored, gerr := h.repo.Get(context.Background(), "e1", tk.UploadID)
	if gerr != nil {
		t.Fatal(gerr)
	}
	if stored.Status != uploads.StatusReady {
		t.Errorf("stored status = %q, want ready", stored.Status)
	}
	if err == nil && up.Status != uploads.StatusReady {
		t.Errorf("Complete returned %+v without error, want a ready upload", up)
	}
	if got := counter.photoCount("e1", device); got != 1 {
		t.Errorf("guest photo count = %d, want 1 (ready implies counted)", got)
	}
	if estore.usedBytes() != 2*mib {
		t.Errorf("event bytes = %d, want %d (ready implies counted)", estore.usedBytes(), 2*mib)
	}
}

func TestCompleteReleasesSlotAndBytesWhenMarkReadyReallyFails(t *testing.T) {
	h, svc, counter, estore, tk, _ := ambiguousSetup(t, "failNoApply")

	if _, err := svc.Complete(context.Background(), slug, device, tk.UploadID); err == nil {
		t.Fatal("Complete succeeded, want the MarkReady error")
	}
	stored, _ := h.repo.Get(context.Background(), "e1", tk.UploadID)
	if stored.Status == uploads.StatusReady {
		t.Fatalf("stored status = ready, want pending")
	}
	if got := counter.photoCount("e1", device); got != 0 {
		t.Errorf("guest photo count = %d, want 0 (released)", got)
	}
	if estore.usedBytes() != 0 {
		t.Errorf("event bytes = %d, want 0 (released)", estore.usedBytes())
	}
}

func TestCompleteKeepsReservationsWhenMarkReadyAppliedThenErroredAndRereadFails(t *testing.T) {
	_, svc, counter, estore, tk, _ := ambiguousSetup(t, "applyThenErrGetFails")

	if _, err := svc.Complete(context.Background(), slug, device, tk.UploadID); err == nil {
		t.Fatal("Complete succeeded, want an error when the outcome cannot be confirmed")
	}
	if got := counter.photoCount("e1", device); got != 1 {
		t.Errorf("guest photo count = %d, want 1 (upload is ready, slot kept)", got)
	}
	if estore.usedBytes() != 2*mib {
		t.Errorf("event bytes = %d, want %d (upload is ready, bytes kept)", estore.usedBytes(), 2*mib)
	}
}

func TestCompleteGivesDetachedMarkReadyAndRereadADeadline(t *testing.T) {
	h, svc, _, _, tk, ctx := ambiguousSetup(t, "applyThenErr")
	repo := h.repo.(*ambiguousRepo)

	_, _ = svc.Complete(ctx, slug, device, tk.UploadID)

	if !repo.markHasDL {
		t.Fatal("ctx handed to MarkReady has no deadline")
	}
	if d := time.Until(repo.markDeadline); d <= 0 || d > 30*time.Second {
		t.Errorf("MarkReady deadline in %v, want within 30s", d)
	}
	if len(repo.getAfterMarks) == 0 {
		t.Fatal("no re-read after MarkReady errored")
	}
	for _, dl := range repo.getAfterMarks {
		if dl.IsZero() {
			t.Fatal("ctx handed to the re-read Get has no deadline")
		}
		if d := time.Until(dl); d <= 0 || d > 30*time.Second {
			t.Errorf("re-read deadline in %v, want within 30s", d)
		}
	}
}
