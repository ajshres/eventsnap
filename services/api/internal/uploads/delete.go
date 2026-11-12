package uploads

import (
	"context"
	"log/slog"
	"time"

	"eventsnap/api/internal/apperr"
)

var downloadExt = map[string]string{
	"image/jpeg": "jpg", "image/png": "png", "image/webp": "webp", "image/heic": "heic", "image/heif": "heic",
	"video/mp4": "mp4", "video/quicktime": "mov", "video/webm": "webm", "video/3gpp": "3gp",
}

// Delete removes a ready or hidden upload. The row is marked deleted first, then the event's
// storage is given back, then the object is removed; a failing object delete leaves only an
// orphan object. The guest's allowance is never given back.
func (s *Service) Delete(ctx context.Context, tenantID, eventID, uploadID string) error {
	if _, err := s.events.ForTenant(ctx, tenantID, eventID); err != nil {
		return err
	}
	u, err := s.repo.MarkDeletedFinished(ctx, tenantID, eventID, uploadID)
	if err != nil {
		return err
	}
	if err := s.estore.RemoveStorage(ctx, tenantID, eventID, u.SizeBytes); err != nil {
		// The object is still there, so the row goes back and a retry can finish the delete.
		if rerr := s.repo.RestoreDeleted(ctx, tenantID, eventID, uploadID, u.Status); rerr != nil {
			slog.Error("restore after failed storage give-back", "upload_id", u.ID, "err", rerr.Error())
		}
		return err
	}
	if err := s.storage.Delete(ctx, u.Key); err != nil {
		slog.Error("orphan object after upload delete", "key", u.Key, "upload_id", u.ID, "err", err.Error())
	}
	return nil
}

// DownloadURL returns a short-lived attachment link for a ready or hidden upload.
func (s *Service) DownloadURL(ctx context.Context, tenantID, eventID, uploadID string) (string, error) {
	ev, err := s.events.ForTenant(ctx, tenantID, eventID)
	if err != nil {
		return "", err
	}
	u, err := s.repo.Get(ctx, eventID, uploadID)
	if err != nil {
		return "", err
	}
	if u.TenantID != tenantID || (u.Status != StatusReady && u.Status != StatusHidden) {
		return "", apperr.New(apperr.NotFound, "upload not found")
	}
	name := ev.Slug + "-" + u.ID + "." + downloadExt[u.ContentType]
	return s.storage.PresignGet(ctx, u.Key, 15*time.Minute, name)
}
