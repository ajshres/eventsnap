package httpapi

import (
	"context"
	"time"

	"eventsnap/api/internal/accounts"
	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/events"
)

const dateLayout = "2006-01-02"

type entitlementsDTO struct {
	MaxEvents      int `json:"maxEvents"`
	PhotosPerGuest int `json:"photosPerGuest"`
	VideosPerGuest int `json:"videosPerGuest"`
	PhotoMaxMB     int `json:"photoMaxMb"`
	VideoMaxMB     int `json:"videoMaxMb"`
	EventCapGB     int `json:"eventCapGb"`
	RetentionDays  int `json:"retentionDays"`
	WindowDays     int `json:"windowDays"`
	LiveWallMax    int `json:"liveWallMax"`
}

type meDTO struct {
	User struct {
		ID          string `json:"id"`
		Email       string `json:"email"`
		DisplayName string `json:"displayName"`
		Role        string `json:"role"`
	} `json:"user"`
	Tenant struct {
		ID   string `json:"id"`
		Type string `json:"type"`
		Plan string `json:"plan"`
	} `json:"tenant"`
	Entitlements entitlementsDTO `json:"entitlements"`
	Flags        struct {
		BypassCompression bool `json:"bypassCompression"`
	} `json:"flags"`
	EventsUsed int `json:"eventsUsed"`
}

func toMe(m accounts.Me) meDTO {
	var d meDTO
	d.User.ID, d.User.Email, d.User.DisplayName, d.User.Role = m.User.ID, m.User.Email, m.User.DisplayName, string(m.User.Role)
	d.Tenant.ID, d.Tenant.Type, d.Tenant.Plan = m.Tenant.ID, m.Tenant.Type, m.Tenant.Plan
	e := m.Tenant.Entitlements
	d.Entitlements = entitlementsDTO{e.MaxEvents, e.PhotosPerGuest, e.VideosPerGuest, e.PhotoMaxMB, e.VideoMaxMB,
		e.EventCapGB, e.RetentionDays, e.WindowDays, e.LiveWallMax}
	d.Flags.BypassCompression = m.Tenant.Flags.BypassCompression
	d.EventsUsed = m.EventsUsed
	return d
}

type eventDTO struct {
	ID                  string `json:"id"`
	Slug                string `json:"slug"`
	Name                string `json:"name"`
	Type                string `json:"type"`
	EventDate           string `json:"eventDate"`
	WelcomeMessage      string `json:"welcomeMessage"`
	AccentColor         string `json:"accentColor"`
	PinSet              bool   `json:"pinSet"`
	WindowStart         string `json:"windowStart"`
	WindowEnd           string `json:"windowEnd"`
	ExpiresAt           string `json:"expiresAt"`
	Status              string `json:"status"`
	GuestGalleryVisible bool   `json:"guestGalleryVisible"`
	UploadCount         int    `json:"uploadCount"`
	StorageBytes        int64  `json:"storageBytes"`
	PhotoCount          int    `json:"photoCount"`
	VideoCount          int    `json:"videoCount"`
	GuestCount          int    `json:"guestCount"`
	GuestURL            string `json:"guestUrl"`
}

func toEvent(e events.Event, publicURL string) eventDTO {
	return eventDTO{
		ID: e.ID, Slug: e.Slug, Name: e.Name, Type: string(e.Type),
		EventDate:      e.EventDate.UTC().Format(dateLayout),
		WelcomeMessage: e.WelcomeMessage, AccentColor: e.AccentColor, PinSet: e.PinSet(),
		WindowStart:         e.WindowStart.UTC().Format(time.RFC3339),
		WindowEnd:           e.WindowEnd.UTC().Format(time.RFC3339),
		ExpiresAt:           e.ExpiresAt.UTC().Format(time.RFC3339),
		Status:              string(e.Status),
		GuestGalleryVisible: e.GuestGalleryVisible,
		UploadCount:         e.UploadCount, StorageBytes: e.StorageBytes,
		GuestURL: publicURL + "/e/" + e.Slug,
	}
}

// eventDTO builds the event response, filling the ready-upload counts from the uploads module.
func (s *server) eventDTO(ctx context.Context, e events.Event) (eventDTO, error) {
	c, err := s.uploads.CountReady(ctx, e.TenantID, e.ID)
	if err != nil {
		return eventDTO{}, err
	}
	d := toEvent(e, s.cfg.PublicURL)
	d.PhotoCount, d.VideoCount, d.GuestCount = c.Photos, c.Videos, c.Guests
	return d, nil
}

// eventFields are the spec's EventInput/EventPatch fields; absent ones stay nil.
type eventFields struct {
	Name                *string `json:"name"`
	Type                *string `json:"type"`
	EventDate           *string `json:"eventDate"`
	WelcomeMessage      *string `json:"welcomeMessage"`
	AccentColor         *string `json:"accentColor"`
	Pin                 *string `json:"pin"`
	WindowStart         *string `json:"windowStart"`
	WindowEnd           *string `json:"windowEnd"`
	GuestGalleryVisible *bool   `json:"guestGalleryVisible"`
}

func bad(msg string) error { return apperr.New(apperr.InvalidRequest, msg) }

func parseDate(s *string, field string) (*time.Time, error) {
	if s == nil {
		return nil, nil
	}
	t, err := time.Parse(dateLayout, *s)
	if err != nil {
		return nil, bad(field + ": must be YYYY-MM-DD")
	}
	return &t, nil
}

func parseDateTime(s *string, field string) (*time.Time, error) {
	if s == nil {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, *s)
	if err != nil {
		return nil, bad(field + ": must be an RFC 3339 date-time")
	}
	t = t.UTC()
	return &t, nil
}

func (f eventFields) parsed() (date, start, end *time.Time, err error) {
	if date, err = parseDate(f.EventDate, "eventDate"); err != nil {
		return
	}
	if start, err = parseDateTime(f.WindowStart, "windowStart"); err != nil {
		return
	}
	end, err = parseDateTime(f.WindowEnd, "windowEnd")
	return
}

func (f eventFields) toInput() (events.Input, error) {
	date, start, end, err := f.parsed()
	if err != nil {
		return events.Input{}, err
	}
	in := events.Input{AccentColor: "#0E6B5E", Pin: f.Pin}
	if f.Name != nil {
		in.Name = *f.Name
	}
	if f.Type != nil {
		in.Type = events.Type(*f.Type)
	}
	if date == nil {
		return events.Input{}, bad("eventDate: required")
	}
	in.EventDate = *date
	if f.WelcomeMessage != nil {
		in.WelcomeMessage = *f.WelcomeMessage
	}
	if f.AccentColor != nil {
		in.AccentColor = *f.AccentColor
	}
	if start != nil {
		in.WindowStart = *start
	}
	if end != nil {
		in.WindowEnd = *end
	}
	if f.GuestGalleryVisible != nil {
		in.GuestGalleryVisible = *f.GuestGalleryVisible
	}
	return in, nil
}

func (f eventFields) toPatch() (events.Patch, error) {
	date, start, end, err := f.parsed()
	if err != nil {
		return events.Patch{}, err
	}
	p := events.Patch{
		Name: f.Name, EventDate: date, WelcomeMessage: f.WelcomeMessage, AccentColor: f.AccentColor,
		Pin: f.Pin, WindowStart: start, WindowEnd: end, GuestGalleryVisible: f.GuestGalleryVisible,
	}
	if f.Type != nil {
		t := events.Type(*f.Type)
		p.Type = &t
	}
	return p, nil
}
