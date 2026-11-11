package events

import (
	"regexp"
	"unicode/utf8"

	"eventsnap/api/internal/accounts"
	"eventsnap/api/internal/apperr"
)

var (
	accentRe = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)
	pinRe    = regexp.MustCompile(`^[0-9]{4,6}$`)
)

func invalid(msg string) error { return apperr.New(apperr.InvalidRequest, msg) }

func validate(in Input, ents accounts.Entitlements) error {
	if in.Name == "" {
		return invalid("name: required")
	}
	if utf8.RuneCountInString(in.Name) > 80 {
		return invalid("name: at most 80 characters")
	}
	if !validTypes[in.Type] {
		return invalid("type: unknown event type")
	}
	if utf8.RuneCountInString(in.WelcomeMessage) > 280 {
		return invalid("welcomeMessage: at most 280 characters")
	}
	if !accentRe.MatchString(in.AccentColor) {
		return invalid("accentColor: must be #RRGGBB")
	}
	if in.Pin != nil && !pinRe.MatchString(*in.Pin) {
		return invalid("pin: must be 4 to 6 digits")
	}
	if !in.WindowStart.Before(in.WindowEnd) {
		return invalid("windowEnd: must be after windowStart")
	}
	if in.WindowStart.Before(in.EventDate.AddDate(0, 0, -7)) {
		return invalid("windowStart: at most 7 days before the event date")
	}
	if ents.WindowDays > 0 && in.WindowEnd.After(in.EventDate.AddDate(0, 0, ents.WindowDays)) {
		return invalid("windowEnd: beyond the plan's upload window")
	}
	return nil
}
