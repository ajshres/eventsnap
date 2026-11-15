package apperr_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"eventsnap/api/internal/apperr"
)

func TestNewMessageAppearsInError(t *testing.T) {
	err := apperr.New(apperr.NotFound, "event not found")
	if !strings.Contains(err.Error(), "event not found") {
		t.Fatalf("Error() = %q, want it to contain the message", err.Error())
	}
}

func TestCodeOfUnwrapsWrappedError(t *testing.T) {
	err := fmt.Errorf("wrap: %w", apperr.New(apperr.Forbidden, "no"))
	if got := apperr.CodeOf(err); got != apperr.Forbidden {
		t.Fatalf("CodeOf = %q, want %q", got, apperr.Forbidden)
	}
}

func TestCodeOfPlainErrorIsEmpty(t *testing.T) {
	if got := apperr.CodeOf(errors.New("plain")); got != "" {
		t.Fatalf("CodeOf = %q, want empty", got)
	}
}

func TestCodeStringValues(t *testing.T) {
	cases := []struct {
		code apperr.Code
		want string
	}{
		{apperr.EventLimitReached, "event_limit_reached"},
		{apperr.GuestPhotoLimit, "guest_photo_limit"},
		{apperr.GuestVideoLimit, "guest_video_limit"},
		{apperr.FileTooLarge, "file_too_large"},
		{apperr.EventFull, "event_full"},
		{apperr.WindowNotOpen, "window_not_open"},
		{apperr.WindowClosed, "window_closed"},
		{apperr.EventExpired, "event_expired"},
		{apperr.PinRequired, "pin_required"},
		{apperr.PinLocked, "pin_locked"},
		{apperr.LiveDisabled, "live_disabled"},
		{apperr.LiveTokenInvalid, "live_token_invalid"},
		{apperr.LiveWallFull, "live_wall_full"},
		{apperr.Unauthenticated, "unauthenticated"},
		{apperr.Forbidden, "forbidden"},
		{apperr.NotFound, "not_found"},
		{apperr.InvalidRequest, "invalid_request"},
		{apperr.PinInvalid, "pin_invalid"},
		{apperr.EventReplaced, "event_replaced"},
		{apperr.EventDisabled, "event_disabled"},
		{apperr.FileTypeNotAllowed, "file_type_not_allowed"},
		{apperr.NotUploaded, "not_uploaded"},
		{apperr.EmailRequired, "email_required"},
	}
	for _, c := range cases {
		if string(c.code) != c.want {
			t.Errorf("code = %q, want %q", c.code, c.want)
		}
	}
}
