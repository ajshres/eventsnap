package zips

import (
	"archive/zip"
	"context"
	"errors"
	"io"
	"time"

	"eventsnap/api/internal/uploads"
)

// Build writes the job's ZIP to storage and marks it ready, or failed.
// It does nothing for a job that is not pending or was taken by another caller.
func (s *Service) Build(ctx context.Context, jobID string) error {
	job, err := s.repo.GetByID(ctx, jobID)
	if err != nil {
		return err
	}
	if job.Status != StatusPending {
		return nil
	}
	moved, err := s.repo.Transition(ctx, job.EventID, jobID, StatusPending, StatusRunning, time.Time{})
	if err != nil || !moved {
		return err
	}
	expires := s.now().Add(jobTTL)
	if err := s.store(ctx, job); err != nil {
		return errors.Join(err, s.fail(ctx, job, expires))
	}
	_, err = s.repo.Transition(ctx, job.EventID, jobID, StatusRunning, StatusReady, expires)
	if err != nil {
		_, err = s.repo.Transition(ctx, job.EventID, jobID, StatusRunning, StatusReady, expires)
	}
	if err != nil {
		ferr := s.fail(ctx, job, expires)
		s.notifyIfReady(ctx, jobID)
		return errors.Join(err, ferr)
	}
	s.notifyIfReady(ctx, jobID)
	return nil
}

// fail moves the running job to failed, even when ctx is already cancelled.
func (s *Service) fail(ctx context.Context, job Job, expires time.Time) error {
	_, err := s.repo.Transition(context.WithoutCancel(ctx), job.EventID, job.ID, StatusRunning, StatusFailed, expires)
	return err
}

func (s *Service) store(ctx context.Context, job Job) error {
	list, err := s.uploads.ListFinished(ctx, job.TenantID, job.EventID)
	if err != nil {
		return err
	}
	list = chosen(list, job.UploadIDs)
	pr, pw := io.Pipe()
	go func() { pw.CloseWithError(s.write(ctx, pw, list)) }()
	err = s.storage.Upload(ctx, Key(job.TenantID, job.EventID, job.ID), pr, "application/zip")
	pr.CloseWithError(err) // unblocks the writer if Upload stopped early; nil becomes io.ErrClosedPipe
	return err
}

func (s *Service) write(ctx context.Context, w io.Writer, list []uploads.Upload) error {
	zw := zip.NewWriter(w)
	for _, u := range list {
		fw, err := zw.CreateHeader(&zip.FileHeader{
			Name:   u.CreatedAt.UTC().Format("20060102-150405") + "-" + u.ID + ext(u.ContentType),
			Method: zip.Store,
		})
		if err != nil {
			return err
		}
		rc, err := s.storage.Open(ctx, u.Key)
		if err != nil {
			return err
		}
		_, err = io.Copy(fw, rc)
		rc.Close()
		if err != nil {
			return err
		}
	}
	return zw.Close()
}

func ext(contentType string) string {
	if e := uploads.ExtFor(contentType); e != "" {
		return "." + e
	}
	return ""
}
