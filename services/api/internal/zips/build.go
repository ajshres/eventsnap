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
	if err := s.store(ctx, job); err != nil {
		_, ferr := s.repo.Transition(context.WithoutCancel(ctx), job.EventID, jobID, StatusRunning, StatusFailed, s.now().Add(jobTTL))
		return errors.Join(err, ferr)
	}
	ready, err := s.repo.Transition(ctx, job.EventID, jobID, StatusRunning, StatusReady, s.now().Add(jobTTL))
	if err != nil {
		ready, err = s.repo.Transition(ctx, job.EventID, jobID, StatusRunning, StatusReady, s.now().Add(jobTTL))
	}
	if err != nil {
		_, ferr := s.repo.Transition(context.WithoutCancel(ctx), job.EventID, jobID, StatusRunning, StatusFailed, s.now().Add(jobTTL))
		s.notifyIfReady(ctx, jobID)
		return errors.Join(err, ferr)
	}
	_ = ready
	s.notifyIfReady(ctx, jobID)
	return nil
}

func (s *Service) store(ctx context.Context, job Job) error {
	list, err := s.uploads.ListFinished(ctx, job.TenantID, job.EventID)
	if err != nil {
		return err
	}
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
