package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"eventsnap/api/internal/apperr"
)

// ADR 0019: a sign-in without an email answers 403 email_required.
func TestEmailRequiredAnswers403WithItsCode(t *testing.T) {
	rec := httptest.NewRecorder()
	writeError(rec, apperr.New(apperr.EmailRequired, "no email"))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
	var body struct{ Code string }
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Code != "email_required" {
		t.Fatalf("code = %q, want email_required", body.Code)
	}
}
