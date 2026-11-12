package httpapi

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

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
	j, err := s.zips.Start(r.Context(), principal(r).TenantID, chi.URLParam(r, "eventId"))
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
