package httpapi

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/uploads"
)

type galleryUploadDTO struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"`
	ContentType string `json:"contentType"`
	SizeBytes   int64  `json:"sizeBytes"`
	CreatedAt   string `json:"createdAt"`
	Hidden      bool   `json:"hidden"`
	ThumbURL    string `json:"thumbUrl"`
	URL         string `json:"url"`
}

func toGalleryUpload(it uploads.GalleryItem) galleryUploadDTO {
	return galleryUploadDTO{ID: it.ID, Kind: string(it.Kind), ContentType: it.ContentType, SizeBytes: it.SizeBytes,
		CreatedAt: it.CreatedAt.UTC().Format(time.RFC3339), Hidden: it.Hidden, ThumbURL: it.ThumbURL, URL: it.URL}
}

func (s *server) listUploads(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := uploads.ListFilter{Cursor: q.Get("cursor")}
	switch k := q.Get("kind"); k {
	case "":
	case string(uploads.KindPhoto), string(uploads.KindVideo):
		f.Kind = uploads.Kind(k)
	default:
		writeError(w, apperr.New(apperr.InvalidRequest, "kind must be photo or video"))
		return
	}
	if l := q.Get("limit"); l != "" {
		n, err := strconv.Atoi(l)
		if err != nil {
			writeError(w, apperr.New(apperr.InvalidRequest, "limit must be an integer"))
			return
		}
		// The service reads 0 as "not given", so an explicit 0 or negative limit clamps to 1 here.
		f.Limit = max(n, 1)
	}
	page, err := s.uploads.List(r.Context(), principal(r).TenantID, chi.URLParam(r, "eventId"), f)
	if err != nil {
		writeError(w, err)
		return
	}
	items := make([]galleryUploadDTO, 0, len(page.Items))
	for _, it := range page.Items {
		items = append(items, toGalleryUpload(it))
	}
	out := struct {
		Items      []galleryUploadDTO `json:"items"`
		NextCursor string             `json:"nextCursor,omitempty"`
	}{items, page.NextCursor}
	writeJSON(w, http.StatusOK, out)
}

func (s *server) updateUpload(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Hidden *bool `json:"hidden"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		writeError(w, err)
		return
	}
	if body.Hidden == nil {
		writeError(w, apperr.New(apperr.InvalidRequest, "hidden is required"))
		return
	}
	it, err := s.uploads.SetHidden(r.Context(), principal(r).TenantID, chi.URLParam(r, "eventId"), chi.URLParam(r, "uploadId"), *body.Hidden)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toGalleryUpload(it))
}

func (s *server) deleteUpload(w http.ResponseWriter, r *http.Request) {
	if err := s.uploads.Delete(r.Context(), principal(r).TenantID, chi.URLParam(r, "eventId"), chi.URLParam(r, "uploadId")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) downloadUpload(w http.ResponseWriter, r *http.Request) {
	u, err := s.uploads.DownloadURL(r.Context(), principal(r).TenantID, chi.URLParam(r, "eventId"), chi.URLParam(r, "uploadId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		URL string `json:"url"`
	}{u})
}
