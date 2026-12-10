package uploads_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"eventsnap/api/internal/accounts"
	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/events"
	"eventsnap/api/internal/guests"
	"eventsnap/api/internal/uploads"
)

const (
	mib = int64(1) << 20
	gib = int64(1) << 30

	slug   = "anna-and-ravi"
	device = "device-1"
)

var fixedNow = time.Date(2026, 11, 11, 12, 0, 0, 0, time.UTC)

// fakeEvents resolves slugs to events and reports a settable guest status.
type fakeEvents struct {
	byslug map[string]events.Event
	status events.PublicStatus
}

func (f *fakeEvents) Resolve(_ context.Context, s string) (events.Event, error) {
	e, ok := f.byslug[s]
	if !ok {
		return events.Event{}, apperr.New(apperr.NotFound, "event not found")
	}
	return e, nil
}
func (f *fakeEvents) GuestStatus(events.Event) events.PublicStatus { return f.status }

// fakeGuests maps device token to allowance; unknown devices have no session.
type fakeGuests struct{ byDevice map[string]guests.Allowance }

func (f *fakeGuests) Allowance(_ context.Context, eventID, dev string, _ accounts.Entitlements) (guests.Session, guests.Allowance, error) {
	a, ok := f.byDevice[dev]
	if !ok {
		return guests.Session{}, guests.Allowance{}, apperr.New(apperr.NotFound, "no session")
	}
	return guests.Session{EventID: eventID, TenantID: "t1", DeviceToken: dev}, a, nil
}

type fakeEnts struct{ e accounts.Entitlements }

func (f fakeEnts) Entitlements(context.Context, string) (accounts.Entitlements, error) {
	return f.e, nil
}

type harness struct {
	svc     *uploads.Service
	storage *uploads.FakeStorage
	repo    uploads.Repo
	events  *fakeEvents
	guests  *fakeGuests
	counter *fakeCounter
	estore  *fakeEventStorage
	clock   *time.Time
}

func newHarness() *harness {
	ev := &fakeEvents{
		byslug: map[string]events.Event{slug: {ID: "e1", TenantID: "t1", Slug: slug}},
		status: events.PublicOpen,
	}
	g := &fakeGuests{byDevice: map[string]guests.Allowance{device: {PhotosLeft: 20, VideosLeft: 5}}}
	free := accounts.Entitlements{PhotosPerGuest: 20, VideosPerGuest: 5, PhotoMaxMB: 15, VideoMaxMB: 50, EventCapGB: 5}
	st, repo := uploads.NewFakeStorage(), uploads.NewMemoryRepo()
	n := 0
	clock := fixedNow
	counter, estore := &fakeCounter{}, &fakeEventStorage{}
	newID := func() string { n++; return "up" + string(rune('0'+n)) }
	return &harness{
		svc:     uploads.New(st, repo, ev, g, fakeEnts{free}, counter, estore, func() time.Time { return clock }, newID),
		storage: st, repo: repo, events: ev, guests: g, counter: counter, estore: estore, clock: &clock,
	}
}

func (h *harness) setStorageBytes(n int64) {
	e := h.events.byslug[slug]
	e.StorageBytes = n
	h.events.byslug[slug] = e
}

func (h *harness) begin(kind uploads.Kind, ct string, size int64) (uploads.Ticket, error) {
	return h.svc.Begin(context.Background(), slug, device, uploads.BeginInput{Kind: kind, ContentType: ct, SizeBytes: size})
}

func wantCode(t *testing.T, err error, want apperr.Code) {
	t.Helper()
	if got := apperr.CodeOf(err); got != want {
		t.Fatalf("want error code %q, got %q (err %v)", want, got, err)
	}
}

func TestBeginPhotoReturnsTicketAndRecordsPendingUpload(t *testing.T) {
	h := newHarness()
	tk, err := h.begin(uploads.KindPhoto, "image/jpeg", 3*mib)
	if err != nil {
		t.Fatal(err)
	}
	if tk.UploadID == "" || tk.URL == "" || len(tk.Fields) == 0 {
		t.Fatalf("incomplete ticket: %+v", tk)
	}
	if want := fixedNow.Add(15 * time.Minute); !tk.ExpiresAt.Equal(want) {
		t.Errorf("ExpiresAt = %v, want %v", tk.ExpiresAt, want)
	}
	if tk.MaxBytes != 15*mib {
		t.Errorf("MaxBytes = %d, want %d", tk.MaxBytes, 15*mib)
	}
	wantKey := "tenants/t1/events/e1/" + tk.UploadID + "/original"
	ps := h.storage.Presigns()
	var orig *uploads.PresignCall
	for i := range ps {
		if ps[i].Key == wantKey {
			orig = &ps[i]
		}
	}
	if orig == nil {
		t.Fatalf("no presign for key %q, got %+v", wantKey, ps)
	}
	if orig.ContentType != "image/jpeg" || orig.MaxBytes != 15*mib {
		t.Errorf("presign = %+v, want key %q, image/jpeg, %d", *orig, wantKey, 15*mib)
	}
	up, err := h.repo.Get(context.Background(), "e1", tk.UploadID)
	if err != nil {
		t.Fatal(err)
	}
	if up.Status != uploads.StatusPending || up.DeclaredBytes != 3*mib || up.Key != wantKey ||
		up.TenantID != "t1" || up.EventID != "e1" || up.DeviceToken != device || up.Kind != uploads.KindPhoto {
		t.Errorf("pending upload = %+v", up)
	}
}

func TestBeginMapsEventStatusToErrors(t *testing.T) {
	cases := []struct {
		status events.PublicStatus
		want   apperr.Code
	}{
		{events.PublicNotOpen, apperr.WindowNotOpen},
		{events.PublicClosed, apperr.WindowClosed},
		{events.PublicExpired, apperr.EventExpired},
		{events.PublicDisabled, apperr.EventDisabled},
	}
	for _, c := range cases {
		t.Run(string(c.status), func(t *testing.T) {
			h := newHarness()
			h.events.status = c.status
			_, err := h.begin(uploads.KindPhoto, "image/jpeg", mib)
			wantCode(t, err, c.want)
		})
	}
	t.Run("unknown slug", func(t *testing.T) {
		h := newHarness()
		_, err := h.svc.Begin(context.Background(), "nope", device, uploads.BeginInput{Kind: uploads.KindPhoto, ContentType: "image/jpeg", SizeBytes: mib})
		wantCode(t, err, apperr.NotFound)
	})
}

func TestBeginWithoutGuestSessionIsForbidden(t *testing.T) {
	h := newHarness()
	_, err := h.svc.Begin(context.Background(), slug, "stranger", uploads.BeginInput{Kind: uploads.KindPhoto, ContentType: "image/jpeg", SizeBytes: mib})
	wantCode(t, err, apperr.Forbidden)
}

func TestBeginContentTypeAllowlist(t *testing.T) {
	photos := []string{"image/jpeg", "image/png", "image/webp", "image/heic", "image/heif"}
	videos := []string{"video/mp4", "video/quicktime", "video/webm", "video/3gpp"}
	for _, ct := range photos {
		t.Run("photo "+ct, func(t *testing.T) {
			if _, err := newHarness().begin(uploads.KindPhoto, ct, mib); err != nil {
				t.Fatal(err)
			}
		})
	}
	for _, ct := range videos {
		t.Run("video "+ct, func(t *testing.T) {
			if _, err := newHarness().begin(uploads.KindVideo, ct, mib); err != nil {
				t.Fatal(err)
			}
		})
	}
	rejected := []struct {
		name string
		kind uploads.Kind
		ct   string
	}{
		{"gif", uploads.KindPhoto, "image/gif"},
		{"pdf", uploads.KindPhoto, "application/pdf"},
		{"html", uploads.KindPhoto, "text/html"},
		{"video as gif", uploads.KindVideo, "image/gif"},
		{"photo kind with video type", uploads.KindPhoto, "video/mp4"},
		{"video kind with image type", uploads.KindVideo, "image/jpeg"},
	}
	for _, c := range rejected {
		t.Run("rejects "+c.name, func(t *testing.T) {
			h := newHarness()
			_, err := h.begin(c.kind, c.ct, mib)
			wantCode(t, err, apperr.FileTypeNotAllowed)
			if len(h.storage.Presigns()) != 0 {
				t.Error("rejected request must not presign")
			}
		})
	}
}

func TestBeginPerGuestCounts(t *testing.T) {
	t.Run("no photos left", func(t *testing.T) {
		h := newHarness()
		h.guests.byDevice[device] = guests.Allowance{PhotosLeft: 0, VideosLeft: 5}
		_, err := h.begin(uploads.KindPhoto, "image/jpeg", mib)
		wantCode(t, err, apperr.GuestPhotoLimit)
	})
	t.Run("no videos left", func(t *testing.T) {
		h := newHarness()
		h.guests.byDevice[device] = guests.Allowance{PhotosLeft: 20, VideosLeft: 0}
		_, err := h.begin(uploads.KindVideo, "video/mp4", mib)
		wantCode(t, err, apperr.GuestVideoLimit)
	})
	t.Run("photo still allowed when only videos are used up", func(t *testing.T) {
		h := newHarness()
		h.guests.byDevice[device] = guests.Allowance{PhotosLeft: 20, VideosLeft: 0}
		if _, err := h.begin(uploads.KindPhoto, "image/jpeg", mib); err != nil {
			t.Fatal(err)
		}
	})
}

func TestBeginSizeLimits(t *testing.T) {
	t.Run("zero and negative are invalid", func(t *testing.T) {
		for _, n := range []int64{0, -1} {
			_, err := newHarness().begin(uploads.KindPhoto, "image/jpeg", n)
			wantCode(t, err, apperr.InvalidRequest)
		}
	})
	t.Run("photo at exactly 15 MiB is OK", func(t *testing.T) {
		if _, err := newHarness().begin(uploads.KindPhoto, "image/jpeg", 15*mib); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("photo over 15 MiB names the limit", func(t *testing.T) {
		_, err := newHarness().begin(uploads.KindPhoto, "image/jpeg", 15*mib+1)
		wantCode(t, err, apperr.FileTooLarge)
		if !strings.Contains(err.Error(), "15") {
			t.Errorf("message should name the 15 MB limit: %v", err)
		}
	})
	t.Run("video over 50 MiB is too large", func(t *testing.T) {
		_, err := newHarness().begin(uploads.KindVideo, "video/mp4", 50*mib+1)
		wantCode(t, err, apperr.FileTooLarge)
	})
	t.Run("video ticket MaxBytes is 50 MiB", func(t *testing.T) {
		tk, err := newHarness().begin(uploads.KindVideo, "video/mp4", 50*mib)
		if err != nil {
			t.Fatal(err)
		}
		if tk.MaxBytes != 50*mib {
			t.Errorf("MaxBytes = %d, want %d", tk.MaxBytes, 50*mib)
		}
	})
}

func TestBeginEventStorageCap(t *testing.T) {
	t.Run("2 MiB over the remaining space is EventFull", func(t *testing.T) {
		h := newHarness()
		h.setStorageBytes(5*gib - mib)
		_, err := h.begin(uploads.KindPhoto, "image/jpeg", 2*mib)
		wantCode(t, err, apperr.EventFull)
	})
	t.Run("exactly the remaining space is OK", func(t *testing.T) {
		h := newHarness()
		h.setStorageBytes(5*gib - mib)
		if _, err := h.begin(uploads.KindPhoto, "image/jpeg", mib); err != nil {
			t.Fatal(err)
		}
	})
}

func TestBeginChecksEventStatusBeforeSize(t *testing.T) {
	h := newHarness()
	h.events.status = events.PublicClosed
	_, err := h.begin(uploads.KindPhoto, "image/jpeg", 100*mib)
	wantCode(t, err, apperr.WindowClosed)
}

func TestBeginPhotoAlsoIssuesThumbTicketForTheThumbKey(t *testing.T) {
	h := newHarness()
	tk, err := h.begin(uploads.KindPhoto, "image/heic", 3*mib)
	if err != nil {
		t.Fatal(err)
	}
	if tk.Thumb == nil {
		t.Fatal("photo ticket has no Thumb")
	}
	if tk.Thumb.URL == "" || len(tk.Thumb.Fields) == 0 {
		t.Errorf("incomplete thumb ticket: %+v", tk.Thumb)
	}
	if want := int64(200 * 1024); tk.Thumb.MaxBytes != want {
		t.Errorf("Thumb.MaxBytes = %d, want %d", tk.Thumb.MaxBytes, want)
	}
	wantOrig := "tenants/t1/events/e1/" + tk.UploadID + "/original"
	wantThumb := "thumbs/tenants/t1/events/e1/" + tk.UploadID + ".jpg"
	var orig, thumb *uploads.PresignCall
	ps := h.storage.Presigns()
	for i := range ps {
		switch ps[i].Key {
		case wantOrig:
			orig = &ps[i]
		case wantThumb:
			thumb = &ps[i]
		}
	}
	if thumb == nil {
		t.Fatalf("no presign for key %q, got %+v", wantThumb, ps)
	}
	if thumb.ContentType != "image/jpeg" || thumb.MaxBytes != 200*1024 {
		t.Errorf("thumb presign = %+v, want image/jpeg, %d", *thumb, 200*1024)
	}
	if orig == nil || orig.ContentType != "image/heic" || orig.MaxBytes != 15*mib {
		t.Errorf("original presign = %+v, want key %q, image/heic, %d", orig, wantOrig, 15*mib)
	}
	if tk.MaxBytes != 15*mib || tk.URL == "" {
		t.Errorf("original ticket changed: %+v", tk)
	}
}

func TestBeginVideoHasNoThumbTicketAndOnePresign(t *testing.T) {
	h := newHarness()
	tk, err := h.begin(uploads.KindVideo, "video/mp4", 10*mib)
	if err != nil {
		t.Fatal(err)
	}
	if tk.Thumb != nil {
		t.Errorf("video ticket has Thumb %+v, want nil", tk.Thumb)
	}
	if ps := h.storage.Presigns(); len(ps) != 1 {
		t.Errorf("want 1 presign for a video, got %+v", ps)
	}
}
