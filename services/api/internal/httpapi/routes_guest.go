package httpapi

import (
	"context"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"eventsnap/api/internal/accounts"
	"eventsnap/api/internal/events"
	"eventsnap/api/internal/guests"
	"eventsnap/api/internal/uploads"
)

var deviceTokenRe = regexp.MustCompile(`^[A-Za-z0-9_-]{32,128}$`)

func (s *server) guestRoutes(r chi.Router) {
	r.Get("/api/public/events/{slug}", s.getPublicEvent)
	r.Group(func(r chi.Router) {
		r.Use(requireDeviceToken)
		r.Post("/api/public/events/{slug}/session", s.startGuestSession)
		r.Get("/api/public/events/{slug}/session", s.getGuestSession)
		r.Post("/api/public/events/{slug}/uploads", s.beginUpload)
		r.Post("/api/public/events/{slug}/uploads/{uploadId}/complete", s.completeUpload)
	})
}

type deviceKey struct{}

// requireDeviceToken validates X-Device-Token once and stores it in the
// request context. It is never logged.
func requireDeviceToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t := r.Header.Get("X-Device-Token")
		if !deviceTokenRe.MatchString(t) {
			writeError(w, bad("X-Device-Token header is missing or malformed"))
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), deviceKey{}, t)))
	})
}

// deviceToken returns the token the middleware validated.
func deviceToken(r *http.Request) string {
	t, _ := r.Context().Value(deviceKey{}).(string)
	return t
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
	Thumb     *thumbTicketDTO   `json:"thumb,omitempty"`
}

type thumbTicketDTO struct {
	URL      string            `json:"url"`
	Fields   map[string]string `json:"fields"`
	MaxBytes int64             `json:"maxBytes"`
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
	dev := deviceToken(r)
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

type sessionLookup func(ctx context.Context, eventID, dev string, ents accounts.Entitlements) (guests.Session, guests.Allowance, error)

// allowanceFor looks up the event and its entitlements, then the device's allowance.
func (s *server) allowanceFor(r *http.Request, slug, dev string, lookup sessionLookup) (guests.Allowance, error) {
	ev, err := s.events.Resolve(r.Context(), slug)
	if err != nil {
		return guests.Allowance{}, err
	}
	ents, err := s.accounts.Entitlements(r.Context(), ev.TenantID)
	if err != nil {
		return guests.Allowance{}, err
	}
	_, al, err := lookup(r.Context(), ev.ID, dev, ents)
	return al, err
}

func (s *server) getGuestSession(w http.ResponseWriter, r *http.Request) {
	dev := deviceToken(r)
	al, err := s.allowanceFor(r, chi.URLParam(r, "slug"), dev, s.guests.Session)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, guestSessionDTO{toAllowance(al)})
}

func (s *server) beginUpload(w http.ResponseWriter, r *http.Request) {
	dev := deviceToken(r)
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
	dto := uploadTicketDTO{
		UploadID: t.UploadID, URL: t.URL, Fields: t.Fields,
		ExpiresAt: t.ExpiresAt.UTC().Format(time.RFC3339), MaxBytes: t.MaxBytes,
	}
	if t.Thumb != nil {
		dto.Thumb = &thumbTicketDTO{URL: t.Thumb.URL, Fields: t.Thumb.Fields, MaxBytes: t.Thumb.MaxBytes}
	}
	writeJSON(w, http.StatusOK, dto)
}

func (s *server) completeUpload(w http.ResponseWriter, r *http.Request) {
	dev := deviceToken(r)
	slug := chi.URLParam(r, "slug")
	up, err := s.uploads.Complete(r.Context(), slug, dev, chi.URLParam(r, "uploadId"))
	if err != nil {
		writeError(w, err)
		return
	}
	al, err := s.allowanceFor(r, slug, dev, s.guests.Allowance)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, uploadDTO{
		UploadID: up.ID, Kind: string(up.Kind), SizeBytes: up.SizeBytes, ContentType: up.ContentType,
		Allowance: toAllowance(al),
	})
}
