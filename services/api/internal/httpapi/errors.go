package httpapi

import (
	"errors"
	"net/http"

	"eventsnap/api/internal/apperr"
)

var statusByCode = map[apperr.Code]int{
	apperr.Unauthenticated:    http.StatusUnauthorized,
	apperr.Forbidden:          http.StatusForbidden,
	apperr.NotFound:           http.StatusNotFound,
	apperr.InvalidRequest:     http.StatusBadRequest,
	apperr.EventLimitReached:  http.StatusConflict,
	apperr.EventReplaced:      http.StatusGone,
	apperr.EventExpired:       http.StatusGone,
	apperr.PinRequired:        http.StatusForbidden,
	apperr.PinInvalid:         http.StatusUnprocessableEntity,
	apperr.PinLocked:          http.StatusLocked,
	apperr.GuestPhotoLimit:    http.StatusConflict,
	apperr.GuestVideoLimit:    http.StatusConflict,
	apperr.FileTooLarge:       http.StatusRequestEntityTooLarge,
	apperr.FileTypeNotAllowed: http.StatusUnsupportedMediaType,
	apperr.EventFull:          http.StatusConflict,
	apperr.WindowNotOpen:      http.StatusConflict,
	apperr.WindowClosed:       http.StatusConflict,
	apperr.EventDisabled:      http.StatusGone,
	apperr.NotUploaded:        http.StatusUnprocessableEntity,
	apperr.UploadInProgress:   http.StatusConflict,
	apperr.EditConflict:       http.StatusConflict,
	apperr.EmailRequired:      http.StatusForbidden,
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`

	AttemptsLeft *int `json:"attemptsLeft,omitempty"`
}

// writeError is the only place an error becomes a response. Unknown errors
// become a generic 500 so Go error text never reaches the caller.
func writeError(w http.ResponseWriter, err error) {
	var ae *apperr.Error
	if errors.As(err, &ae) {
		if status, ok := statusByCode[ae.Code]; ok {
			body := errorBody{Code: string(ae.Code), Message: ae.Message}
			if n, ok := apperr.AttemptsLeftOf(ae); ok {
				body.AttemptsLeft = &n
			}
			writeJSON(w, status, body)
			return
		}
	}
	writeJSON(w, http.StatusInternalServerError, errorBody{Code: "internal", Message: "something went wrong"})
}
