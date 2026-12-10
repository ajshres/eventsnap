package uploads

import (
	"context"
	"encoding/base64"
	"strings"
	"time"

	"eventsnap/api/internal/apperr"
)

const (
	defaultListLimit = 30
	maxListLimit     = 60
	galleryLinkTTL   = 15 * time.Minute
)

// ListCursor is the position after which ListReady continues.
type ListCursor struct {
	CreatedAt time.Time
	ID        string
}

// ListFilter selects a page of the gallery. Cursor is the opaque NextCursor of the previous page.
type ListFilter struct {
	Kind   Kind
	Cursor string
	Limit  int
}

// GalleryItem is one ready upload with short-lived links.
type GalleryItem struct {
	ID          string
	Kind        Kind
	ContentType string
	SizeBytes   int64
	CreatedAt   time.Time
	Hidden      bool
	ThumbURL    string
	URL         string
}

// Page is one page of the gallery; NextCursor is empty on the last page.
type Page struct {
	Items      []GalleryItem
	NextCursor string
}

func encodeCursor(c ListCursor) string {
	return base64.RawURLEncoding.EncodeToString([]byte(c.CreatedAt.UTC().Format(time.RFC3339Nano) + "|" + c.ID))
}

func decodeCursor(s string) (ListCursor, error) {
	if s == "" {
		return ListCursor{}, nil
	}
	bad := apperr.New(apperr.InvalidRequest, "invalid cursor")
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return ListCursor{}, bad
	}
	ts, id, ok := strings.Cut(string(raw), "|")
	if !ok || id == "" {
		return ListCursor{}, bad
	}
	t, err := time.Parse(time.RFC3339Nano, ts)
	if err != nil {
		return ListCursor{}, bad
	}
	return ListCursor{CreatedAt: t, ID: id}, nil
}

// List returns a page of the event's ready uploads, newest first.
func (s *Service) List(ctx context.Context, tenantID, eventID string, f ListFilter) (Page, error) {
	if _, err := s.events.ForTenant(ctx, tenantID, eventID); err != nil {
		return Page{}, err
	}
	after, err := decodeCursor(f.Cursor)
	if err != nil {
		return Page{}, err
	}
	limit := f.Limit
	switch {
	case limit == 0:
		limit = defaultListLimit
	case limit < 1:
		limit = 1
	case limit > maxListLimit:
		limit = maxListLimit
	}
	rows, err := s.repo.ListReady(ctx, tenantID, eventID, f.Kind, after, limit+1)
	if err != nil {
		return Page{}, err
	}
	var next string
	if len(rows) > limit {
		rows = rows[:limit]
		last := rows[limit-1]
		next = encodeCursor(ListCursor{CreatedAt: last.CreatedAt, ID: last.ID})
	}
	items := make([]GalleryItem, 0, len(rows))
	for _, u := range rows {
		it, err := s.galleryItem(ctx, u)
		if err != nil {
			return Page{}, err
		}
		items = append(items, it)
	}
	return Page{Items: items, NextCursor: next}, nil
}

func (s *Service) galleryItem(ctx context.Context, u Upload) (GalleryItem, error) {
	url, err := s.storage.PresignGet(ctx, u.Key, galleryLinkTTL, "")
	if err != nil {
		return GalleryItem{}, err
	}
	thumbURL := url
	if u.ThumbKey != "" {
		if thumbURL, err = s.storage.PresignGet(ctx, u.ThumbKey, galleryLinkTTL, ""); err != nil {
			return GalleryItem{}, err
		}
	}
	return GalleryItem{ID: u.ID, Kind: u.Kind, ContentType: u.ContentType, SizeBytes: u.SizeBytes,
		CreatedAt: u.CreatedAt, Hidden: u.Status == StatusHidden, ThumbURL: thumbURL, URL: url}, nil
}

// SetHidden hides or shows a ready upload. Hiding frees no guest slot and no storage.
func (s *Service) SetHidden(ctx context.Context, tenantID, eventID, uploadID string, hidden bool) (GalleryItem, error) {
	if _, err := s.events.ForTenant(ctx, tenantID, eventID); err != nil {
		return GalleryItem{}, err
	}
	u, err := s.repo.MarkHidden(ctx, tenantID, eventID, uploadID, hidden)
	if err != nil {
		return GalleryItem{}, err
	}
	return s.galleryItem(ctx, u)
}
