package httpapi

import (
	"bytes"
	"io"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/zips"
)

type zipJobDTO struct {
	ID          string `json:"id"`
	Status      string `json:"status"`
	FileCount   int    `json:"fileCount"`
	TotalBytes  int64  `json:"totalBytes"`
	PollAfterMs int    `json:"pollAfterMs"`
	URL         string `json:"url,omitempty"`
	ExpiresAt   string `json:"expiresAt,omitempty"`
}

func toZipJob(j zips.Job) zipJobDTO {
	d := zipJobDTO{ID: j.ID, Status: string(j.Status), FileCount: j.FileCount, TotalBytes: j.TotalBytes, PollAfterMs: j.PollAfterMs}
	if j.Status == zips.StatusReady {
		d.URL = j.URL
		if !j.ExpiresAt.IsZero() {
			d.ExpiresAt = j.ExpiresAt.UTC().Format(time.RFC3339)
		}
	}
	return d
}

func (s *server) startZip(w http.ResponseWriter, r *http.Request) {
	var body struct {
		UploadIDs *[]string `json:"uploadIds"`
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	if err != nil {
		writeError(w, apperr.New(apperr.InvalidRequest, "request body is not valid"))
		return
	}
	if len(bytes.TrimSpace(raw)) > 0 {
		r.Body = io.NopCloser(bytes.NewReader(raw))
		if err := decodeJSON(w, r, &body); err != nil {
			writeError(w, err)
			return
		}
	}
	tenantID, eventID := principal(r).TenantID, chi.URLParam(r, "eventId")
	var j zips.Job
	if body.UploadIDs == nil {
		j, err = s.zips.Start(r.Context(), tenantID, eventID)
	} else {
		j, err = s.zips.StartSelected(r.Context(), tenantID, eventID, *body.UploadIDs)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, toZipJob(j))
}

func (s *server) getZip(w http.ResponseWriter, r *http.Request) {
	j, err := s.zips.Get(r.Context(), principal(r).TenantID, chi.URLParam(r, "eventId"), chi.URLParam(r, "jobId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toZipJob(j))
}
