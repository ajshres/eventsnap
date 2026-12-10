package httpapi_test

import (
	"strings"
	"testing"
)

// MT-9 / SEC-1: a selection of uploads never crosses tenants.

func ownerIDsBody(ids ...string) string {
	return `{"uploadIds":["` + strings.Join(ids, `","`) + `"]}`
}

func TestIntruderCannotStartASelectedZipOnTheOwnersEvent(t *testing.T) {
	a, release := newGatedAPI(t)
	slug, id := a.newEvent("")
	one := a.seedReadyPhoto(slug, devTok(1))
	two := a.seedReadyPhoto(slug, devTok(2))
	a.seedReadyPhoto(slug, devTok(3))

	a.wantError(a.do(intruder, "POST", zipPath(id, ""), ownerIDsBody(one, two)), 404, "not_found")

	// no job was created: the owner's whole-event start is a new job of all files
	job := a.mustStatus(a.do(owner, "POST", zipPath(id, ""), ""), 202).json(t)
	if job["fileCount"] != float64(3) {
		t.Fatalf("fileCount = %v, want 3 (whole event, no leftover selected job)", job["fileCount"])
	}
	release()
}

func TestIntruderGetsTheSameAnswerForAnotherEventsUploadIdAsForAMadeUpOne(t *testing.T) {
	a, release := newGatedAPI(t)
	slug, _ := a.newEvent("")
	ownersUpload := a.seedReadyPhoto(slug, devTok(1))
	mine := a.createEvent(intruder, validEvent)["id"].(string)

	foreign := a.do(intruder, "POST", zipPath(mine, ""), ownerIDsBody(ownersUpload))
	unknown := a.do(intruder, "POST", zipPath(mine, ""), ownerIDsBody("nope"))

	a.wantMessage(foreign, 400, "invalid_request", "upload not found in this event")
	if foreign.status != unknown.status || string(foreign.body) != string(unknown.body) {
		t.Fatalf("foreign id answers %d %s, unknown id answers %d %s; they must be identical",
			foreign.status, foreign.body, unknown.status, unknown.body)
	}
	release()
}

func TestIntruderCannotReadTheOwnersSelectedZipJob(t *testing.T) {
	a, release := newGatedAPI(t)
	slug, id := a.newEvent("")
	one := a.seedReadyPhoto(slug, devTok(1))
	a.seedReadyPhoto(slug, devTok(2))
	job := a.mustStatus(a.do(owner, "POST", zipPath(id, ""), ownerIDsBody(one)), 202).json(t)
	jobID := job["id"].(string)

	a.wantError(a.do(intruder, "GET", zipPath(id, "/"+jobID), ""), 404, "not_found")
	a.mustStatus(a.do(owner, "GET", zipPath(id, "/"+jobID), ""), 200)
	release()
}
