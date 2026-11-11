package httpapi_test

import (
	"fmt"
	"strings"
	"testing"
)

const client = "dev-client"

func TestMissingOrUnknownTokenIsUnauthenticated(t *testing.T) {
	a := newAPI(t)
	for _, path := range []string{"/api/me", "/api/events"} {
		for _, token := range []string{"", "nope"} {
			t.Run(fmt.Sprintf("%s token=%q", path, token), func(t *testing.T) {
				a.wantError(a.do(token, "GET", path, ""), 401, "unauthenticated")
			})
		}
	}
}

func TestMeShowsCallerWithFreeEntitlements(t *testing.T) {
	a := newAPI(t)
	me := a.mustStatus(a.do(client, "GET", "/api/me", ""), 200).json(t)
	user := me["user"].(map[string]any)
	if user["email"] != "client@eventsnap.local" || user["role"] != "client" {
		t.Fatalf("user = %v", user)
	}
	if me["entitlements"].(map[string]any)["maxEvents"] != float64(2) {
		t.Fatalf("entitlements = %v", me["entitlements"])
	}
	if me["eventsUsed"] != float64(0) {
		t.Fatalf("eventsUsed = %v", me["eventsUsed"])
	}
}

func TestMeShowsAdminRoleForAdminEmail(t *testing.T) {
	a := newAPI(t)
	me := a.mustStatus(a.do("dev-admin", "GET", "/api/me", ""), 200).json(t)
	if role := me["user"].(map[string]any)["role"]; role != "admin" {
		t.Fatalf("role = %v", role)
	}
}

func TestCreateEventReturnsSpecShapedEventWithoutPin(t *testing.T) {
	a := newAPI(t)
	r := a.mustStatus(a.do(client, "POST", "/api/events",
		`{"name":"Asha & Ram","type":"wedding","eventDate":"2026-07-15","pin":"4821"}`), 201)
	ev := r.json(t)
	slug, _ := ev["slug"].(string)
	if slug == "" || ev["name"] != "Asha & Ram" {
		t.Fatalf("event = %v", ev)
	}
	if got := ev["guestUrl"]; !strings.HasSuffix(fmt.Sprint(got), "/e/"+slug) {
		t.Fatalf("guestUrl = %v, want suffix /e/%s", got, slug)
	}
	if ev["pinSet"] != true {
		t.Fatalf("pinSet = %v", ev["pinSet"])
	}
	lower := strings.ToLower(string(r.body))
	for _, banned := range []string{`"pin"`, "pinhash", "4821"} {
		if strings.Contains(lower, banned) {
			t.Fatalf("response leaks %s: %s", banned, r.body)
		}
	}

	list := a.mustStatus(a.do(client, "GET", "/api/events", ""), 200)
	if !strings.Contains(string(list.body), ev["id"].(string)) {
		t.Fatalf("list does not contain created event: %s", list.body)
	}
	me := a.mustStatus(a.do(client, "GET", "/api/me", ""), 200).json(t)
	if me["eventsUsed"] != float64(1) {
		t.Fatalf("eventsUsed = %v", me["eventsUsed"])
	}
}

func TestThirdEventOnFreePlanIsRefused(t *testing.T) {
	a := newAPI(t)
	a.createEvent(client, validEvent)
	a.createEvent(client, validEvent)
	a.wantError(a.do(client, "POST", "/api/events", validEvent), 409, "event_limit_reached")
}

func TestCreateEventRejectsBadInput(t *testing.T) {
	a := newAPI(t)
	cases := map[string]string{
		"unknown field": `{"name":"x","type":"wedding","eventDate":"2026-07-15","bogus":1}`,
		"missing name":  `{"type":"wedding","eventDate":"2026-07-15"}`,
		"long welcome":  `{"name":"x","type":"wedding","eventDate":"2026-07-15","welcomeMessage":"` + strings.Repeat("a", 281) + `"}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			a.wantError(a.do(client, "POST", "/api/events", body), 400, "invalid_request")
		})
	}
}

func TestEventLifecycle(t *testing.T) {
	a := newAPI(t)
	ev := a.createEvent(client, `{"name":"Asha & Ram","type":"wedding","eventDate":"2026-06-04"}`)
	path := "/api/events/" + ev["id"].(string)

	got := a.mustStatus(a.do(client, "PATCH", path, `{"name":"Renamed"}`), 200).json(t)
	if got["name"] != "Renamed" {
		t.Fatalf("name = %v", got["name"])
	}
	if got := a.mustStatus(a.do(client, "POST", path+"/close", ""), 200).json(t); got["status"] != "closed" {
		t.Fatalf("after close status = %v", got["status"])
	}
	if got := a.mustStatus(a.do(client, "POST", path+"/reopen", ""), 200).json(t); got["status"] != "open" {
		t.Fatalf("after reopen status = %v", got["status"])
	}
	if got := a.mustStatus(a.do(client, "POST", path+"/regenerate-link", ""), 200).json(t); got["slug"] == ev["slug"] {
		t.Fatalf("slug unchanged after regenerate-link: %v", got["slug"])
	}
	a.mustStatus(a.do(client, "DELETE", path, ""), 204)
	a.wantError(a.do(client, "GET", path, ""), 404, "not_found")
}

func TestEventsAreInvisibleToOtherTenants(t *testing.T) {
	a := newAPI(t)
	ev := a.createEvent(client, validEvent)
	path := "/api/events/" + ev["id"].(string)
	other := "dev-client-2"

	cases := []struct{ method, path, body string }{
		{"GET", path, ""},
		{"PATCH", path, `{"name":"Hijack"}`},
		{"DELETE", path, ""},
		{"POST", path + "/close", ""},
		{"POST", path + "/regenerate-link", ""},
	}
	for _, c := range cases {
		t.Run(c.method+" "+strings.TrimPrefix(c.path, "/api/events/"), func(t *testing.T) {
			a.wantError(a.do(other, c.method, c.path, c.body), 404, "not_found")
		})
	}
	list := a.mustStatus(a.do(other, "GET", "/api/events", ""), 200)
	if strings.Contains(string(list.body), ev["id"].(string)) {
		t.Fatalf("other tenant's list shows the event: %s", list.body)
	}
	// still intact for the owner
	a.mustStatus(a.do(client, "GET", path, ""), 200)
}

// Behaviour 8 (a 500 never leaks Go error text) is not tested here: the memory
// adapters and fake storage cannot be made to fail through the real services
// without injecting a faulty port, which the agreed Deps seam does not expose.

func TestCreateEventWithoutAccentColorGetsDefaultTeal(t *testing.T) {
	a := newAPI(t)
	ev := a.mustStatus(a.do(client, "POST", "/api/events",
		`{"name":"Asha & Ram","type":"wedding","eventDate":"2026-07-15"}`), 201).json(t)
	if ev["accentColor"] != "#0E6B5E" {
		t.Fatalf("accentColor = %v, want #0E6B5E", ev["accentColor"])
	}
}

func TestEventShowsPhotoVideoAndGuestCounts(t *testing.T) {
	a := newAPI(t)
	slug, id := a.newEvent("")
	path := "/api/events/" + id
	counts := func() [3]any {
		ev := a.mustStatus(a.do(client, "GET", path, ""), 200).json(t)
		return [3]any{ev["photoCount"], ev["videoCount"], ev["guestCount"]}
	}
	if got := counts(); got != [3]any{float64(0), float64(0), float64(0)} {
		t.Fatalf("fresh event counts = %v, want 0 0 0", got)
	}

	mp4 := make([]byte, 1000)
	copy(mp4, []byte{0, 0, 0, 0x18, 'f', 't', 'y', 'p', 'm', 'p', '4', '2'})
	complete := func(dev, body, contentType string, data []byte) {
		a.startSession(slug, dev)
		tk := a.mustStatus(a.guest(dev, "POST", pubPath(slug, "/uploads"), body), 200).json(t)
		calls := a.store.Presigns()
		a.store.Put(calls[len(calls)-1].Key, data, contentType)
		a.mustStatus(a.guest(dev, "POST", pubPath(slug, "/uploads/"+tk["uploadId"].(string)+"/complete"), ""), 200)
	}
	photo := `{"kind":"photo","contentType":"image/jpeg","sizeBytes":1000}`
	video := `{"kind":"video","contentType":"video/mp4","sizeBytes":1000}`
	complete(devTok(1), photo, "image/jpeg", jpegBytes(1000))
	complete(devTok(2), photo, "image/jpeg", jpegBytes(1000))
	complete(devTok(2), video, "video/mp4", mp4)

	if got := counts(); got != [3]any{float64(2), float64(1), float64(2)} {
		t.Fatalf("counts (photo, video, guest) = %v, want 2 1 2", got)
	}
}
