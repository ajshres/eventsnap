package httpapi_test

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

// An unknown /api path must answer with the JSON error envelope, never chi's
// plain-text 404. Raw requests are used so the spec validation in the harness
// does not interfere.
func TestUnknownApiPathAnswersJSONNotFound(t *testing.T) {
	a := newAPI(t)
	for _, path := range []string{
		"/api/does-not-exist",
		"/api/events/some-id/no-such-subpath",
	} {
		t.Run(path, func(t *testing.T) {
			res, err := http.Get(a.srv.URL + path)
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			body, _ := io.ReadAll(res.Body)
			if res.StatusCode != http.StatusNotFound {
				t.Fatalf("status = %d, want 404; body %s", res.StatusCode, body)
			}
			if ct := res.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
				t.Fatalf("content type = %q, want application/json; body %q", ct, body)
			}
			var env map[string]any
			if err := json.Unmarshal(body, &env); err != nil || env["code"] != "not_found" {
				t.Fatalf("body = %q, want JSON with code not_found (err %v)", body, err)
			}
		})
	}
}
