package uploads

import (
	"context"

	"eventsnap/api/internal/guests"
)

// GuestCounter adapts guests.Service to Counter, mapping a Kind to the photo or video count.
type GuestCounter struct{ Guests *guests.Service }

// Reserve takes one photo or video slot from the guest, refusing at limit.
func (c GuestCounter) Reserve(ctx context.Context, eventID, deviceToken string, kind Kind, limit int) error {
	return c.Guests.Reserve(ctx, eventID, deviceToken, kind == KindVideo, limit)
}

// Release gives back a slot taken by Reserve.
func (c GuestCounter) Release(ctx context.Context, eventID, deviceToken string, kind Kind) error {
	return c.Guests.Release(ctx, eventID, deviceToken, kind == KindVideo)
}
