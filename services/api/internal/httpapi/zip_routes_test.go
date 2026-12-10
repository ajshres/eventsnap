package httpapi_test

import (
	"testing"
	"time"
)

func zipPath(eventID, rest string) string { return "/api/events/" + eventID + "/zip" + rest }

// zipJobID starts the event's ZIP as the owner and returns the job id ("" when the route is missing).
func (a *api) zipJobID(eventID string) string {
	a.t.Helper()
	id, _ := a.do(owner, "POST", zipPath(eventID, ""), "").json(a.t)["id"].(string)
	return id
}

func TestStartZipReturnsPendingJobAndSecondStartReturnsSameJob(t *testing.T) {
	a, release := newGatedAPI(t)
	slug, id := a.newEvent("")
	a.seedReadyPhoto(slug, devTok(1))

	job := a.mustStatus(a.do(owner, "POST", zipPath(id, ""), ""), 202).json(t)
	if s := job["status"]; s != "pending" && s != "running" {
		t.Fatalf("status = %v, want pending or running", s)
	}
	if job["fileCount"] != float64(1) || job["pollAfterMs"] != float64(1000) {
		t.Fatalf("job = %v, want fileCount 1 and pollAfterMs 1000", job)
	}
	again := a.mustStatus(a.do(owner, "POST", zipPath(id, ""), ""), 202).json(t)
	if again["id"] != job["id"] {
		t.Fatalf("second start id = %v, want %v", again["id"], job["id"])
	}
	release()
}

func TestStartZipOnEventWithNoUploadsIsInvalidRequest(t *testing.T) {
	a := newAPI(t)
	_, id := a.newEvent("")
	a.wantError(a.do(owner, "POST", zipPath(id, ""), ""), 400, "invalid_request")
}

func TestPollingZipJobReachesReadyWithLink(t *testing.T) {
	a := newAPI(t)
	slug, id := a.newEvent("")
	a.seedReadyPhoto(slug, devTok(1))
	jobID := a.mustStatus(a.do(owner, "POST", zipPath(id, ""), ""), 202).json(t)["id"].(string)

	deadline := time.Now().Add(2 * time.Second)
	for {
		job := a.mustStatus(a.do(owner, "GET", zipPath(id, "/"+jobID), ""), 200).json(t)
		if job["status"] == "ready" {
			if u, _ := job["url"].(string); u == "" {
				t.Fatalf("ready job has no url: %v", job)
			}
			if e, _ := job["expiresAt"].(string); e == "" {
				t.Fatalf("ready job has no expiresAt: %v", job)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("job not ready within 2s: %v", job)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestGetUnknownZipJobIsNotFound(t *testing.T) {
	a := newAPI(t)
	_, id := a.newEvent("")
	a.wantError(a.do(owner, "GET", zipPath(id, "/nope"), ""), 404, "not_found")
}

func TestZipRoutesRequireSignIn(t *testing.T) {
	a := newAPI(t)
	_, id := a.newEvent("")
	a.wantError(a.do("", "POST", zipPath(id, ""), ""), 401, "unauthenticated")
	a.wantError(a.do("", "GET", zipPath(id, "/anyjob"), ""), 401, "unauthenticated")
}

func TestStartZipWithUploadIdsCoversOnlyThoseUploadsAndSecondStartReturnsSameJob(t *testing.T) {
	a, release := newGatedAPI(t)
	slug, id := a.newEvent("")
	first := a.seedReadyPhoto(slug, devTok(1))
	a.seedReadyPhoto(slug, devTok(2))
	third := a.seedReadyPhoto(slug, devTok(3))
	body := `{"uploadIds":["` + first + `","` + third + `"]}`

	job := a.mustStatus(a.do(owner, "POST", zipPath(id, ""), body), 202).json(t)
	if job["fileCount"] != float64(2) {
		t.Fatalf("fileCount = %v, want 2 (only the selected uploads)", job["fileCount"])
	}
	again := a.mustStatus(a.do(owner, "POST", zipPath(id, ""), body), 202).json(t)
	if again["id"] != job["id"] {
		t.Fatalf("second start id = %v, want %v", again["id"], job["id"])
	}
	release()
}
