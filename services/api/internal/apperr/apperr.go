// Package apperr defines the application error type shared by all modules.
// Each error carries a stable Code the HTTP adapter maps to a status.
package apperr

import "errors"

// Code is a stable, machine-readable error identifier.
type Code string

// PRD error codes.
const (
	EventLimitReached Code = "event_limit_reached"
	GuestPhotoLimit   Code = "guest_photo_limit"
	GuestVideoLimit   Code = "guest_video_limit"
	FileTooLarge      Code = "file_too_large"
	EventFull         Code = "event_full"
	WindowNotOpen     Code = "window_not_open"
	WindowClosed      Code = "window_closed"
	EventExpired      Code = "event_expired"
	PinRequired       Code = "pin_required"
	PinLocked         Code = "pin_locked"
	LiveDisabled      Code = "live_disabled"
	LiveTokenInvalid  Code = "live_token_invalid"
	LiveWallFull      Code = "live_wall_full"
)

// Generic codes.
const (
	Unauthenticated    Code = "unauthenticated"
	Forbidden          Code = "forbidden"
	NotFound           Code = "not_found"
	InvalidRequest     Code = "invalid_request"
	PinInvalid         Code = "pin_invalid"
	EventReplaced      Code = "event_replaced"
	EventDisabled      Code = "event_disabled"
	FileTypeNotAllowed Code = "file_type_not_allowed"
	NotUploaded        Code = "not_uploaded"
	UploadInProgress   Code = "upload_in_progress"
	EditConflict       Code = "edit_conflict"
	EmailRequired      Code = "email_required"
)

// Error is an application error. Message is safe to show to users.
type Error struct {
	Code    Code
	Message string

	attemptsLeft *int
}

// WithAttemptsLeft returns a copy of e that carries the PIN attempts left.
func (e *Error) WithAttemptsLeft(n int) *Error {
	c := *e
	c.attemptsLeft = &n
	return &c
}

// AttemptsLeftOf returns the attempts left carried by the first *Error in
// err's chain, if any.
func AttemptsLeftOf(err error) (int, bool) {
	var e *Error
	if errors.As(err, &e) && e.attemptsLeft != nil {
		return *e.attemptsLeft, true
	}
	return 0, false
}

func (e *Error) Error() string { return string(e.Code) + ": " + e.Message }

// New returns an *Error with the given code and user-safe message.
func New(code Code, message string) *Error {
	return &Error{Code: code, Message: message}
}

// CodeOf returns the Code of the first *Error in err's chain, or "".
func CodeOf(err error) Code {
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return ""
}
