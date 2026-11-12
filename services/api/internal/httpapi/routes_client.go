package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"eventsnap/api/internal/auth"
)

func (s *server) clientRoutes(r chi.Router) {
	r.Use(s.authenticate)
	r.Get("/api/me", s.getMe)
	r.Get("/api/events", s.listEvents)
	r.Post("/api/events", s.createEvent)
	r.Get("/api/events/{eventId}", s.getEvent)
	r.Patch("/api/events/{eventId}", s.updateEvent)
	r.Delete("/api/events/{eventId}", s.deleteEvent)
	r.Post("/api/events/{eventId}/regenerate-link", s.regenerateLink)
	r.Post("/api/events/{eventId}/close", s.closeEvent)
	r.Post("/api/events/{eventId}/reopen", s.reopenEvent)
	r.Get("/api/events/{eventId}/uploads", s.listUploads)
	r.Patch("/api/events/{eventId}/uploads/{uploadId}", s.updateUpload)
	r.Delete("/api/events/{eventId}/uploads/{uploadId}", s.deleteUpload)
	r.Get("/api/events/{eventId}/uploads/{uploadId}/download", s.downloadUpload)
	r.Post("/api/events/{eventId}/zip", s.startZip)
	r.Get("/api/events/{eventId}/zip/{jobId}", s.getZip)
}

// authenticate resolves the caller, ensures their account exists, and puts
// the principal in the request context.
func (s *server) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, err := s.auth.Authenticate(r)
		if err != nil {
			writeError(w, err)
			return
		}
		if _, err := s.accounts.Ensure(r.Context(), p); err != nil {
			writeError(w, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(auth.WithPrincipal(r.Context(), p)))
	})
}

func principal(r *http.Request) auth.Principal {
	p, _ := auth.FromContext(r.Context())
	return p
}

func (s *server) getMe(w http.ResponseWriter, r *http.Request) {
	me, err := s.accounts.Me(r.Context(), principal(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toMe(me))
}

func (s *server) listEvents(w http.ResponseWriter, r *http.Request) {
	list, err := s.events.List(r.Context(), principal(r))
	if err != nil {
		writeError(w, err)
		return
	}
	out := make([]eventDTO, 0, len(list))
	for _, e := range list {
		dto, err := s.eventDTO(r.Context(), e)
		if err != nil {
			writeError(w, err)
			return
		}
		out = append(out, dto)
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *server) createEvent(w http.ResponseWriter, r *http.Request) {
	var f eventFields
	if err := decodeJSON(w, r, &f); err != nil {
		writeError(w, err)
		return
	}
	in, err := f.toInput()
	if err != nil {
		writeError(w, err)
		return
	}
	ev, err := s.events.Create(r.Context(), principal(r), in)
	if err != nil {
		writeError(w, err)
		return
	}
	dto, err := s.eventDTO(r.Context(), ev)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, dto)
}

func (s *server) getEvent(w http.ResponseWriter, r *http.Request) {
	ev, err := s.events.Get(r.Context(), principal(r), chi.URLParam(r, "eventId"))
	if err != nil {
		writeError(w, err)
		return
	}
	dto, err := s.eventDTO(r.Context(), ev)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto)
}

func (s *server) updateEvent(w http.ResponseWriter, r *http.Request) {
	var f eventFields
	if err := decodeJSON(w, r, &f); err != nil {
		writeError(w, err)
		return
	}
	patch, err := f.toPatch()
	if err != nil {
		writeError(w, err)
		return
	}
	ev, err := s.events.Update(r.Context(), principal(r), chi.URLParam(r, "eventId"), patch)
	if err != nil {
		writeError(w, err)
		return
	}
	dto, err := s.eventDTO(r.Context(), ev)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto)
}

func (s *server) deleteEvent(w http.ResponseWriter, r *http.Request) {
	if err := s.events.Delete(r.Context(), principal(r), chi.URLParam(r, "eventId")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) regenerateLink(w http.ResponseWriter, r *http.Request) {
	s.lifecycle(w, r, s.events.RegenerateLink)
}
func (s *server) closeEvent(w http.ResponseWriter, r *http.Request) {
	s.lifecycle(w, r, s.events.Close)
}
func (s *server) reopenEvent(w http.ResponseWriter, r *http.Request) {
	s.lifecycle(w, r, s.events.Reopen)
}
