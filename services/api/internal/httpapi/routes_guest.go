package httpapi

import (
	"errors"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/events"
	"eventsnap/api/internal/guests"
	"eventsnap/api/internal/uploads"
)

var deviceTokenRe = regexp.MustCompile(`^[A-Za-z0-9_-]{32,128}$`)

func (s *server) guestRoutes(r chi.Router) {
	r.Get("/api/public/events/{slug}", s.getPublicEvent)
	r.Post("/api/public/events/{slug}/session", s.startGuestSession)
	r.Get("/api/public/events/{slug}/session", s.getGuestSession)
	r.Post("/api/public/events/{slug}/uploads", s.beginUpload)
	r.Post("/api/public/events/{slug}/uploads/{uploadId}/complete", s.completeUpload)
}

// deviceToken reads and validates X-Device-Token. It is never logged.
func deviceToken(r *http.Request) (string, error) {
	t := r.Header.Get("X-Device-Token")
	if !deviceTokenRe.MatchString(t) {
		return "", bad("X-Device-Token header is missing or malformed")
	}
	return t, nil
}

// clientIP is the RemoteAddr host; behind a trusted proxy it is the last
// non-empty X-Forwarded-For hop, because the proxy appends the real peer last
// while earlier hops are client-supplied and spoofable.
func (s *server) clientIP(r *http.Request) string {
	if s.cfg.TrustProxy {
		hops := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
		for i := len(hops) - 1; i >= 0; i-- {
			if h := strings.TrimSpace(hops[i]); h != "" {
				return stripPort(h)
			}
		}
	}
	return stripPort(r.RemoteAddr)
}

func stripPort(addr string) string {
	if host, _, err := net.SplitHostPort(addr); err == nil {
		return host
	}
	return strings.Trim(addr, "[]")
}

type publicEventDTO struct {
	Slug           string `json:"slug"`
	Name           string `json:"name"`
	Type           string `json:"type"`
	EventDate      string `json:"eventDate"`
	WelcomeMessage string `json:"welcomeMessage"`
	AccentColor    string `json:"accentColor"`
	Status         string `json:"status"`
	PinRequired    bool   `json:"pinRequired"`
	Compression    string `json:"compression"`
	Limits         struct {
		PhotosPerGuest int `json:"photosPerGuest"`
		VideosPerGuest int `json:"videosPerGuest"`
		PhotoMaxMB     int `json:"photoMaxMb"`
		VideoMaxMB     int `json:"videoMaxMb"`
	} `json:"limits"`
}

// replacedEventDTO is all a replaced slug reveals (QR-7).
type replacedEventDTO struct {
	Slug   string `json:"slug"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

func toPublicEvent(p events.Public) any {
	if p.Status == events.PublicReplaced {
		return replacedEventDTO{Slug: p.Slug, Name: p.Name, Status: string(p.Status)}
	}
	d := publicEventDTO{
		Slug: p.Slug, Name: p.Name, Type: string(p.Type), EventDate: p.EventDate.UTC().Format(dateLayout),
		WelcomeMessage: p.WelcomeMessage, AccentColor: p.AccentColor, Status: string(p.Status),
		PinRequired: p.PinRequired, Compression: p.Compression,
	}
	if d.Type == "" {
		d.Type = "other"
	}
	if p.AccentColor == "" {
		d.AccentColor = "#0E6B5E"
	}
	if d.Compression == "" {
		d.Compression = "standard"
	}
	d.Limits.PhotosPerGuest, d.Limits.VideosPerGuest = p.Limits.PhotosPerGuest, p.Limits.VideosPerGuest
	d.Limits.PhotoMaxMB, d.Limits.VideoMaxMB = p.Limits.PhotoMaxMB, p.Limits.VideoMaxMB
	return d
}

type allowanceDTO struct {
	PhotosLeft int `json:"photosLeft"`
	VideosLeft int `json:"videosLeft"`
}

type guestSessionDTO struct {
	Allowance allowanceDTO `json:"allowance"`
}

type uploadTicketDTO struct {
	UploadID  string            `json:"uploadId"`
	URL       string            `json:"url"`
	Fields    map[string]string `json:"fields"`
	ExpiresAt string            `json:"expiresAt"`
	MaxBytes  int64             `json:"maxBytes"`
}

type uploadDTO struct {
	UploadID    string       `json:"uploadId"`
	Kind        string       `json:"kind"`
	SizeBytes   int64        `json:"sizeBytes"`
	ContentType string       `json:"contentType"`
	Allowance   allowanceDTO `json:"allowance"`
}

func (s *server) getPublicEvent(w http.ResponseWriter, r *http.Request) {
	p, err := s.events.Public(r.Context(), chi.URLParam(r, "slug"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toPublicEvent(p))
}

func (s *server) startGuestSession(w http.ResponseWriter, r *http.Request) {
	dev, err := deviceToken(r)
	if err != nil {
		writeError(w, err)
		return
	}
	var in struct {
		Pin         string `json:"pin"`
		DisplayName string `json:"displayName"`
	}
	if r.ContentLength != 0 {
		if err := decodeJSON(w, r, &in); err != nil {
			writeError(w, err)
			return
		}
	}
	_, al, err := s.guests.Start(r.Context(), chi.URLParam(r, "slug"), guests.StartInput{
		DeviceToken: dev, IP: s.clientIP(r), Pin: in.Pin, DisplayName: in.DisplayName,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, guestSessionDTO{toAllowance(al)})
}

func toAllowance(a guests.Allowance) allowanceDTO {
	return allowanceDTO{PhotosLeft: a.PhotosLeft, VideosLeft: a.VideosLeft}
}

// allowanceFor looks up the event and its entitlements, then the device's allowance.
func (s *server) allowanceFor(r *http.Request, slug, dev string) (guests.Allowance, error) {
	ev, err := s.events.Resolve(r.Context(), slug)
	if err != nil {
		return guests.Allowance{}, err
	}
	ents, err := s.accounts.Entitlements(r.Context(), ev.TenantID)
	if err != nil {
		return guests.Allowance{}, err
	}
	_, al, err := s.guests.Allowance(r.Context(), ev.ID, dev, ents)
	return al, err
}

func (s *server) getGuestSession(w http.ResponseWriter, r *http.Request) {
	dev, err := deviceToken(r)
	if err != nil {
		writeError(w, err)
		return
	}
	al, err := s.allowanceFor(r, chi.URLParam(r, "slug"), dev)
	if err != nil {
		var ae *apperr.Error
		if errors.As(err, &ae) && ae.Code == apperr.NotFound && s.noSession(r) {
			err = apperr.New(apperr.Forbidden, "no session for this device")
		}
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, guestSessionDTO{toAllowance(al)})
}

// noSession reports whether the event exists, so a NotFound from the
// allowance lookup means the device has no session rather than a bad slug.
func (s *server) noSession(r *http.Request) bool {
	_, err := s.events.Resolve(r.Context(), chi.URLParam(r, "slug"))
	return err == nil
}

func (s *server) beginUpload(w http.ResponseWriter, r *http.Request) {
	dev, err := deviceToken(r)
	if err != nil {
		writeError(w, err)
		return
	}
	var in struct {
		Kind        string `json:"kind"`
		ContentType string `json:"contentType"`
		SizeBytes   int64  `json:"sizeBytes"`
	}
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, err)
		return
	}
	t, err := s.uploads.Begin(r.Context(), chi.URLParam(r, "slug"), dev, uploads.BeginInput{
		Kind: uploads.Kind(in.Kind), ContentType: in.ContentType, SizeBytes: in.SizeBytes,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, uploadTicketDTO{
		UploadID: t.UploadID, URL: t.URL, Fields: t.Fields,
		ExpiresAt: t.ExpiresAt.UTC().Format(time.RFC3339), MaxBytes: t.MaxBytes,
	})
}

func (s *server) completeUpload(w http.ResponseWriter, r *http.Request) {
	dev, err := deviceToken(r)
	if err != nil {
		writeError(w, err)
		return
	}
	slug := chi.URLParam(r, "slug")
	up, err := s.uploads.Complete(r.Context(), slug, dev, chi.URLParam(r, "uploadId"))
	if err != nil {
		writeError(w, err)
		return
	}
	al, err := s.allowanceFor(r, slug, dev)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, uploadDTO{
		UploadID: up.ID, Kind: string(up.Kind), SizeBytes: up.SizeBytes, ContentType: up.ContentType,
		Allowance: toAllowance(al),
	})
}
