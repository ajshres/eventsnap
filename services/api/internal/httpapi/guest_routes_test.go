package httpapi_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

const mib = 1 << 20

func devTok(n int) string { return fmt.Sprintf("device-token-%020d", n) }

func jpegBytes(n int) []byte {
	b := make([]byte, n)
	copy(b, []byte{0xFF, 0xD8, 0xFF, 0xE0, 0, 0x10, 'J', 'F', 'I', 'F', 0, 1, 1, 0, 0, 1})
	return b
}

func (a *api) guest(dev, method, path, body string) resp {
	a.t.Helper()
	h := map[string]string{}
	if dev != "" {
		h["X-Device-Token"] = dev
	}
	return a.doHeaders(h, method, path, body)
}

// newEvent creates an event 3 days after the fixed clock; returns slug.
func (a *api) newEvent(pin string) (slug, id string) {
	a.t.Helper()
	body := `{"name":"Asha & Ram","type":"wedding","eventDate":"2026-06-04"`
	if pin != "" {
		body += `,"pin":"` + pin + `"`
	}
	ev := a.createEvent(client, body+"}")
	return ev["slug"].(string), ev["id"].(string)
}

func pubPath(slug, rest string) string { return "/api/public/events/" + slug + rest }

func allowance(t *testing.T, r resp) map[string]any {
	t.Helper()
	return r.json(t)["allowance"].(map[string]any)
}

func TestGetPublicEventShowsNameStatusAndLimitsWithoutSecrets(t *testing.T) {
	a := newAPI(t)
	slug, id := a.newEvent("4821")
	r := a.mustStatus(a.do("", "GET", pubPath(slug, ""), ""), 200)
	ev := r.json(t)
	if ev["name"] != "Asha & Ram" || ev["status"] != "open" || ev["pinRequired"] != true {
		t.Fatalf("event = %v", ev)
	}
	lim := ev["limits"].(map[string]any)
	if lim["photosPerGuest"] != float64(20) || lim["photoMaxMb"] != float64(15) {
		t.Fatalf("limits = %v", lim)
	}
	lower := strings.ToLower(string(r.body))
	for _, banned := range []string{`"pin"`, "pinhash", "tenantid", id, "4821"} {
		if strings.Contains(lower, strings.ToLower(banned)) {
			t.Fatalf("response leaks %s: %s", banned, r.body)
		}
	}
	a.wantError(a.do("", "GET", pubPath("no-such-event", ""), ""), 404, "not_found")
}

func TestSessionNeedsWellFormedDeviceToken(t *testing.T) {
	a := newAPI(t)
	slug, _ := a.newEvent("")
	for _, tok := range []string{"", "short", "has spaces in it but is long enough 1234567890", strings.Repeat("a", 129)} {
		a.wantError(a.guest(tok, "POST", pubPath(slug, "/session"), `{"displayName":"Asha"}`), 400, "invalid_request")
	}
}

func TestNoPinEventSessionStartsWithFullAllowance(t *testing.T) {
	a := newAPI(t)
	slug, _ := a.newEvent("")
	d := devTok(1)
	r := a.mustStatus(a.guest(d, "POST", pubPath(slug, "/session"), `{"displayName":"Asha"}`), 200)
	al := allowance(t, r)
	if al["photosLeft"] != float64(20) || al["videosLeft"] != float64(5) {
		t.Fatalf("allowance = %v", al)
	}
	g := a.mustStatus(a.guest(d, "GET", pubPath(slug, "/session"), ""), 200)
	if got := allowance(t, g); got["photosLeft"] != float64(20) || got["videosLeft"] != float64(5) {
		t.Fatalf("GET allowance = %v", got)
	}
}

func TestGetSessionBeforeStartIsForbidden(t *testing.T) {
	a := newAPI(t)
	slug, _ := a.newEvent("")
	a.wantError(a.guest(devTok(1), "GET", pubPath(slug, "/session"), ""), 403, "forbidden")
}

func TestPinEventRejectsMissingAndWrongPinThenLocks(t *testing.T) {
	a := newAPI(t)
	slug, _ := a.newEvent("4821")
	d := devTok(1)
	path := pubPath(slug, "/session")
	a.wantError(a.guest(d, "POST", path, `{"displayName":"Asha"}`), 403, "pin_required")
	for i := 0; i < 4; i++ {
		a.wantError(a.guest(d, "POST", path, `{"pin":"0000"}`), 422, "pin_invalid")
	}
	a.wantError(a.guest(d, "POST", path, `{"pin":"0000"}`), 423, "pin_locked")
	a.wantError(a.guest(d, "POST", path, `{"pin":"4821"}`), 423, "pin_locked")
}

func TestPinEventSessionWorksAfterCorrectPin(t *testing.T) {
	a := newAPI(t)
	slug, _ := a.newEvent("4821")
	d := devTok(1)
	a.mustStatus(a.guest(d, "POST", pubPath(slug, "/session"), `{"pin":"4821","displayName":"Asha"}`), 200)
	r := a.mustStatus(a.guest(d, "GET", pubPath(slug, "/session"), ""), 200)
	if allowance(t, r)["photosLeft"] != float64(20) {
		t.Fatalf("allowance = %v", allowance(t, r))
	}
}

func (a *api) startSession(slug, dev string) {
	a.t.Helper()
	a.mustStatus(a.guest(dev, "POST", pubPath(slug, "/session"), `{"displayName":"Asha"}`), 200)
}

// lastOriginalKey is the key of the most recent presign for an original file;
// a photo also presigns a thumbnail key, which this skips.
func (a *api) lastOriginalKey() string {
	a.t.Helper()
	calls := a.store.Presigns()
	for i := len(calls) - 1; i >= 0; i-- {
		if strings.HasSuffix(calls[i].Key, "/original") {
			return calls[i].Key
		}
	}
	a.t.Fatalf("no original presign in %v", calls)
	return ""
}

func (a *api) beginPhoto(slug, dev string) map[string]any {
	a.t.Helper()
	return a.mustStatus(a.guest(dev, "POST", pubPath(slug, "/uploads"),
		`{"kind":"photo","contentType":"image/jpeg","sizeBytes":1000}`), 200).json(a.t)
}

func TestFullUploadFlowUpdatesAllowance(t *testing.T) {
	a := newAPI(t)
	slug, _ := a.newEvent("")
	d := devTok(1)
	a.startSession(slug, d)
	tk := a.beginPhoto(slug, d)
	if tk["maxBytes"] != float64(15*mib) {
		t.Fatalf("ticket = %v", tk)
	}
	a.store.Put(a.lastOriginalKey(), jpegBytes(1000), "image/jpeg")
	r := a.mustStatus(a.guest(d, "POST", pubPath(slug, "/uploads/"+tk["uploadId"].(string)+"/complete"), ""), 200)
	if allowance(t, r)["photosLeft"] != float64(19) {
		t.Fatalf("complete = %s", r.body)
	}
	g := a.mustStatus(a.guest(d, "GET", pubPath(slug, "/session"), ""), 200)
	if allowance(t, g)["photosLeft"] != float64(19) {
		t.Fatalf("session = %s", g.body)
	}
}

func TestBeginRefusesBadTypeAndOversizePhoto(t *testing.T) {
	a := newAPI(t)
	slug, _ := a.newEvent("")
	d := devTok(1)
	a.startSession(slug, d)
	path := pubPath(slug, "/uploads")
	a.wantError(a.guest(d, "POST", path, `{"kind":"photo","contentType":"application/pdf","sizeBytes":1000}`), 415, "file_type_not_allowed")
	a.wantError(a.guest(d, "POST", path,
		fmt.Sprintf(`{"kind":"photo","contentType":"image/jpeg","sizeBytes":%d}`, 16*mib)), 413, "file_too_large")
}

func TestCompleteBeforePutIsNotUploadedAndOtherDeviceCannotComplete(t *testing.T) {
	a := newAPI(t)
	slug, _ := a.newEvent("")
	d, other := devTok(1), devTok(2)
	a.startSession(slug, d)
	a.startSession(slug, other)
	tk := a.beginPhoto(slug, d)
	path := pubPath(slug, "/uploads/"+tk["uploadId"].(string)+"/complete")
	a.wantError(a.guest(d, "POST", path, ""), 422, "not_uploaded")
	a.store.Put(a.lastOriginalKey(), bytes.Repeat([]byte{0}, 1), "image/jpeg")
	a.wantError(a.guest(other, "POST", path, ""), 404, "not_found")
}

func TestClosedEventShowsClosedAndRefusesUploads(t *testing.T) {
	a := newAPI(t)
	slug, id := a.newEvent("")
	d := devTok(1)
	a.startSession(slug, d)
	a.mustStatus(a.do(client, "POST", "/api/events/"+id+"/close", ""), 200)
	ev := a.mustStatus(a.do("", "GET", pubPath(slug, ""), ""), 200).json(t)
	if ev["status"] != "closed" {
		t.Fatalf("status = %v", ev["status"])
	}
	a.wantError(a.guest(d, "POST", pubPath(slug, "/uploads"),
		`{"kind":"photo","contentType":"image/jpeg","sizeBytes":1000}`), 409, "window_closed")
}

// All test requests share one RemoteAddr (127.0.0.1), so different devices
// guessing wrong PINs count against the same client IP. A device locks at 5
// wrong PINs, the IP at 20 counted across devices.
const ipPinLimit = 20

// wrongPinsFromDistinctDevices sends one wrong PIN from each of devices 1..n
// (each device stays under its own limit) and expects the first n-1 to be
// plain pin_invalid and the nth to hit the IP lock.
func wrongPinsFromDistinctDevices(a *api, n int, try func(i int, pin string) resp) {
	for i := 1; i < n; i++ {
		a.wantError(try(i, "0000"), 422, "pin_invalid")
	}
	a.wantError(try(n, "0000"), 423, "pin_locked")
}

func TestPinLockoutByIPLocksOtherDevices(t *testing.T) {
	a := newAPI(t)
	slug, _ := a.newEvent("4821")
	path := pubPath(slug, "/session")
	try := func(i int, pin string) resp {
		return a.guest(devTok(i), "POST", path, `{"pin":"`+pin+`"}`)
	}
	wrongPinsFromDistinctDevices(a, ipPinLimit, try)
	a.wantError(try(ipPinLimit+1, "4821"), 423, "pin_locked")
}

func TestPinLockoutIPComesFromLastForwardedHopWhenProxyTrusted(t *testing.T) {
	a := newAPIWith(t, true)
	slug, _ := a.newEvent("4821")
	path := pubPath(slug, "/session")
	try := func(i int, pin string) resp {
		return a.doHeaders(map[string]string{
			"X-Device-Token":  devTok(i),
			"X-Forwarded-For": fmt.Sprintf("198.51.100.%d, 203.0.113.9", i),
		}, "POST", path, `{"pin":"`+pin+`"}`)
	}
	wrongPinsFromDistinctDevices(a, ipPinLimit, try)
	a.wantError(try(ipPinLimit+1, "4821"), 423, "pin_locked")
}

func TestPinLockoutIgnoresForwardedForWhenProxyNotTrusted(t *testing.T) {
	a := newAPIWith(t, false)
	slug, _ := a.newEvent("4821")
	path := pubPath(slug, "/session")
	try := func(i int, pin string) resp {
		return a.doHeaders(map[string]string{
			"X-Device-Token":  devTok(i),
			"X-Forwarded-For": fmt.Sprintf("198.51.100.%d", i),
		}, "POST", path, `{"pin":"`+pin+`"}`)
	}
	wrongPinsFromDistinctDevices(a, ipPinLimit, try)
	a.wantError(try(ipPinLimit+1, "4821"), 423, "pin_locked")
}

var replacedOmitted = []string{"type", "accentColor", "compression", "limits", "pinRequired", "welcomeMessage", "eventDate"}

func TestReplacedSlugPublicEventCarriesOnlySlugNameAndStatus(t *testing.T) {
	a := newAPI(t)
	slug, id := a.newEvent("")
	open := a.mustStatus(a.do("", "GET", pubPath(slug, ""), ""), 200).json(t)
	for _, k := range replacedOmitted {
		if _, ok := open[k]; !ok {
			t.Fatalf("open event lacks %q: %v", k, open)
		}
	}
	a.mustStatus(a.do(client, "POST", "/api/events/"+id+"/regenerate-link", ""), 200)
	// a.do validates the response against openapi.yaml.
	ev := a.mustStatus(a.do("", "GET", pubPath(slug, ""), ""), 200).json(t)
	if ev["status"] != "replaced" || ev["name"] != "Asha & Ram" || ev["slug"] != slug {
		t.Fatalf("replaced event = %v", ev)
	}
	for _, k := range replacedOmitted {
		if _, ok := ev[k]; ok {
			t.Errorf("replaced event has %q: %v", k, ev)
		}
	}
}

func TestWrongPinCarriesAttemptsLeftOnlyOnPinInvalid(t *testing.T) {
	a := newAPI(t)
	slug, _ := a.newEvent("4821")
	d := devTok(1)
	path := pubPath(slug, "/session")

	req := a.guest(d, "POST", path, `{"displayName":"Asha"}`)
	a.wantError(req, 403, "pin_required")
	if _, has := req.json(t)["attemptsLeft"]; has {
		t.Fatalf("pin_required must have no attemptsLeft: %s", req.body)
	}

	r := a.guest(d, "POST", path, `{"pin":"0000"}`)
	a.wantError(r, 422, "pin_invalid")
	if got := r.json(t)["attemptsLeft"]; got != float64(4) {
		t.Fatalf("attemptsLeft = %v, want 4: %s", got, r.body)
	}
}

func TestBeginResponseHasThumbTicketForPhotoOnly(t *testing.T) {
	a := newAPI(t)
	slug, _ := a.newEvent("")
	d := devTok(1)
	a.startSession(slug, d)

	photo := a.beginPhoto(slug, d)
	th, ok := photo["thumb"].(map[string]any)
	if !ok {
		t.Fatalf("photo ticket has no thumb object: %v", photo)
	}
	if u, _ := th["url"].(string); u == "" {
		t.Errorf("thumb.url missing: %v", th)
	}
	if f, _ := th["fields"].(map[string]any); len(f) == 0 {
		t.Errorf("thumb.fields missing: %v", th)
	}
	if th["maxBytes"] != float64(200*1024) {
		t.Errorf("thumb.maxBytes = %v, want %d", th["maxBytes"], 200*1024)
	}

	video := a.mustStatus(a.guest(d, "POST", pubPath(slug, "/uploads"),
		`{"kind":"video","contentType":"video/mp4","sizeBytes":1000}`), 200).json(t)
	if _, has := video["thumb"]; has {
		t.Errorf("video ticket has a thumb key: %v", video)
	}
}
