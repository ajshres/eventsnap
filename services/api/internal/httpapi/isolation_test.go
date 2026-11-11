package httpapi_test

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

// MT-9 / SEC-6: one host can never see or touch another host's event.
const (
	owner    = "dev-client"
	intruder = "dev-client-2"
)

type specRoute struct{ method, path string }

// eventRoutesFromSpec lists every bearer-protected route that takes {eventId}.
func eventRoutesFromSpec(t *testing.T) []specRoute {
	t.Helper()
	doc, err := openapi3.NewLoader().LoadFromFile(filepath.Join("..", "..", "openapi.yaml"))
	if err != nil {
		t.Fatalf("load spec: %v", err)
	}
	var out []specRoute
	for p, item := range doc.Paths.Map() {
		if !strings.Contains(p, "{eventId}") {
			continue
		}
		for m := range item.Operations() {
			out = append(out, specRoute{m, p})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].path+out[i].method < out[j].path+out[j].method
	})
	if len(out) == 0 {
		t.Fatal("spec has no {eventId} routes")
	}
	return out
}

func TestEveryEventRouteIs404ForAnotherTenant(t *testing.T) {
	a := newAPI(t)
	ev := a.createEvent(owner, validEvent)
	id := ev["id"].(string)
	for _, r := range eventRoutesFromSpec(t) {
		r := r
		t.Run(r.method+" "+r.path, func(t *testing.T) {
			a.t = t
			path := strings.ReplaceAll(r.path, "{eventId}", id)
			body := ""
			if r.method == http.MethodPatch {
				body = `{"name":"Hijack"}`
			}
			res := a.do(intruder, r.method, path, body)
			if res.status == http.StatusMethodNotAllowed || res.status == http.StatusNotFound && res.json(t)["code"] != "not_found" {
				t.Skipf("route not implemented yet (status %d); see the task that adds %s %s", res.status, r.method, r.path)
			}
			a.wantError(res, 404, "not_found")
		})
	}
	a.t = t
	// the owner's event is still there after all attempts (DELETE included)
	a.mustStatus(a.do(owner, "GET", "/api/events/"+id, ""), 200)
}

func TestEventListExcludesOtherTenantsEvents(t *testing.T) {
	a := newAPI(t)
	ev := a.createEvent(owner, validEvent)
	list := a.mustStatus(a.do(intruder, "GET", "/api/events", ""), 200)
	if strings.Contains(string(list.body), ev["id"].(string)) || strings.Contains(string(list.body), ev["slug"].(string)) {
		t.Fatalf("other tenant's list shows the event: %s", list.body)
	}
	if got := len(mustArray(t, list.body)); got != 0 {
		t.Fatalf("intruder list has %d events, want 0", got)
	}
}

func TestMeUsageIgnoresOtherTenantsEvents(t *testing.T) {
	a := newAPI(t)
	a.createEvent(owner, validEvent)
	me := a.mustStatus(a.do(intruder, "GET", "/api/me", ""), 200).json(t)
	if me["eventsUsed"] != float64(0) {
		t.Fatalf("eventsUsed = %v, want 0", me["eventsUsed"])
	}
	mine := a.mustStatus(a.do(owner, "GET", "/api/me", ""), 200).json(t)
	if mine["eventsUsed"] != float64(1) {
		t.Fatalf("owner eventsUsed = %v, want 1", mine["eventsUsed"])
	}
}

func TestUploadFromEventACannotBeCompletedThroughEventB(t *testing.T) {
	a := newAPI(t)
	slugA, _ := a.newEvent("")
	evB := a.createEvent(intruder, `{"name":"Other","type":"wedding","eventDate":"2026-06-04"}`)
	slugB := evB["slug"].(string)
	d := devTok(1)
	a.startSession(slugA, d)
	a.startSession(slugB, d)
	tk := a.beginPhoto(slugA, d)
	id := tk["uploadId"].(string)

	a.wantError(a.guest(d, "POST", pubPath(slugB, "/uploads/"+id+"/complete"), ""), 404, "not_found")
}

func mustArray(t *testing.T, body []byte) []any {
	t.Helper()
	var v []any
	if err := json.Unmarshal(body, &v); err != nil {
		t.Fatalf("body is not a JSON array: %v\n%s", err, body)
	}
	return v
}
