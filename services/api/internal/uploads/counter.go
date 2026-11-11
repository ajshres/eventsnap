package uploads

import (
	"context"

	"eventsnap/api/internal/guests"
)

// GuestCounter adapts guests.Service to Counter, mapping a Kind to photo and video counts.
type GuestCounter struct{ Guests *guests.Service }

// IncrementCounts adds one to the guest's photo or video count.
func (c GuestCounter) IncrementCounts(ctx context.Context, eventID, deviceToken string, kind Kind) error {
	photos, videos := 0, 0
	if kind == KindVideo {
		videos = 1
	} else {
		photos = 1
	}
	return c.Guests.IncrementCounts(ctx, eventID, deviceToken, photos, videos)
}
