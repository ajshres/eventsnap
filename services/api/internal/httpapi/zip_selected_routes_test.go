package httpapi_test

import (
	"strconv"
	"strings"
	"testing"
)

func (a *api) wantMessage(r resp, status int, code, msg string) {
	a.t.Helper()
	a.wantError(r, status, code)
	if got := r.json(a.t)["message"]; got != msg {
		a.t.Fatalf("message = %v, want %q\n%s", got, msg, r.body)
	}
}

func TestStartZipWithoutASelectionStartsTheWholeEvent(t *testing.T) {
	for name, body := range map[string]string{
		"no body":         "",
		"whitespace body": " \n\t ",
		"null ids":        `{"uploadIds":null}`,
		"empty object":    `{}`,
	} {
		t.Run(name, func(t *testing.T) {
			a, release := newGatedAPI(t)
			slug, id := a.newEvent("")
			a.seedReadyPhoto(slug, devTok(1))
			a.seedReadyPhoto(slug, devTok(2))
			a.seedReadyPhoto(slug, devTok(3))
			job := a.mustStatus(a.do(owner, "POST", zipPath(id, ""), body), 202).json(t)
			if job["fileCount"] != float64(3) {
				t.Fatalf("fileCount = %v, want 3 (whole event)", job["fileCount"])
			}
			release()
		})
	}
}

func TestStartZipRejectsAnInvalidBody(t *testing.T) {
	ids := make([]string, 1001)
	for i := range ids {
		ids[i] = `"u` + strconv.Itoa(i) + `"`
	}
	for name, body := range map[string]string{
		"malformed json":   `{"uploadIds":[`,
		"unknown field":    `{"uploads":["x"]}`,
		"trailing garbage": `{"uploadIds":["x"]} junk`,
		"empty list":       `{"uploadIds":[]}`,
		"1001 ids":         `{"uploadIds":[` + strings.Join(ids, ",") + `]}`,
	} {
		t.Run(name, func(t *testing.T) {
			a, release := newGatedAPI(t)
			slug, id := a.newEvent("")
			a.seedReadyPhoto(slug, devTok(1))
			a.wantError(a.do(owner, "POST", zipPath(id, ""), body), 400, "invalid_request")
			release()
		})
	}
}

func TestStartZipWith1001IdsIsRejectedAsTooMany(t *testing.T) {
	ids := make([]string, 1001)
	for i := range ids {
		ids[i] = `"u` + strconv.Itoa(i) + `"`
	}
	a, release := newGatedAPI(t)
	_, id := a.newEvent("")
	a.wantMessage(a.do(owner, "POST", zipPath(id, ""), `{"uploadIds":[`+strings.Join(ids, ",")+`]}`),
		400, "invalid_request", "choose between 1 and 1000 uploads")
	release()
}

func TestStartZipWithAnUnknownUploadIdIsInvalidRequest(t *testing.T) {
	a, release := newGatedAPI(t)
	slug, id := a.newEvent("")
	ok := a.seedReadyPhoto(slug, devTok(1))
	a.wantMessage(a.do(owner, "POST", zipPath(id, ""), `{"uploadIds":["`+ok+`","nope"]}`),
		400, "invalid_request", "upload not found in this event")
	release()
}

func TestStartZipSkipsUploadsThatAreNotReady(t *testing.T) {
	a, release := newGatedAPI(t)
	slug, id := a.newEvent("")
	ready := a.seedReadyPhoto(slug, devTok(1))
	a.startSession(slug, devTok(2))
	pending := a.beginPhoto(slug, devTok(2))["uploadId"].(string)

	job := a.mustStatus(a.do(owner, "POST", zipPath(id, ""), `{"uploadIds":["`+ready+`","`+pending+`"]}`), 202).json(t)
	if job["fileCount"] != float64(1) {
		t.Fatalf("fileCount = %v, want 1 (pending skipped)", job["fileCount"])
	}
	a.wantMessage(a.do(owner, "POST", zipPath(id, ""), `{"uploadIds":["`+pending+`"]}`),
		400, "invalid_request", "nothing to download")
	release()
}

func TestStartZipCountsDuplicateIdsOnce(t *testing.T) {
	a, release := newGatedAPI(t)
	slug, id := a.newEvent("")
	one := a.seedReadyPhoto(slug, devTok(1))
	job := a.mustStatus(a.do(owner, "POST", zipPath(id, ""), `{"uploadIds":["`+one+`","`+one+`","`+one+`"]}`), 202).json(t)
	if job["fileCount"] != float64(1) {
		t.Fatalf("fileCount = %v, want 1", job["fileCount"])
	}
	release()
}

func TestStartZipFourthDifferentSelectionIsTooManyDownloads(t *testing.T) {
	a, release := newGatedAPI(t)
	slug, id := a.newEvent("")
	var sel []string
	for i := 1; i <= 4; i++ {
		sel = append(sel, `{"uploadIds":["`+a.seedReadyPhoto(slug, devTok(i))+`"]}`)
	}
	var first map[string]any
	for i := 0; i < 3; i++ {
		j := a.mustStatus(a.do(owner, "POST", zipPath(id, ""), sel[i]), 202).json(t)
		if i == 0 {
			first = j
		}
	}
	a.wantMessage(a.do(owner, "POST", zipPath(id, ""), sel[3]), 400, "invalid_request", "too many downloads in progress")
	again := a.mustStatus(a.do(owner, "POST", zipPath(id, ""), sel[0]), 202).json(t)
	if again["id"] != first["id"] {
		t.Fatalf("same selection at the cap id = %v, want %v", again["id"], first["id"])
	}
	release()
}
