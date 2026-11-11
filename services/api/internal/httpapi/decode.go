package httpapi

import (
	"encoding/json"
	"io"
	"net/http"

	"eventsnap/api/internal/apperr"
)

const maxBodyBytes = 64 << 10

// decodeJSON strictly decodes the request body into v: unknown fields,
// trailing data and bodies over 64 KB are invalid_request.
func decodeJSON(w http.ResponseWriter, r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return apperr.New(apperr.InvalidRequest, "request body is not valid")
	}
	if _, err := dec.Token(); err != io.EOF {
		return apperr.New(apperr.InvalidRequest, "request body is not valid")
	}
	return nil
}
