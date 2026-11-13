package httpapi_test

import (
	"context"
	"testing"

	"eventsnap/api/internal/events"
)

// alwaysConflict makes every Update report a stale read, even after the Service's retry.
type alwaysConflict struct{ events.Repo }

func (alwaysConflict) Update(context.Context, events.Event) error { return events.ErrConflict }

func TestEditingAnEventThatKeepsChangingIs409EditConflict(t *testing.T) {
	a := newAPIRepo(t, false, nil, func(r events.Repo) events.Repo { return alwaysConflict{r} })
	ev := a.createEvent(client, validEvent)
	path := "/api/events/" + ev["id"].(string)

	a.wantError(a.do(client, "PATCH", path, `{"name":"Renamed"}`), 409, "edit_conflict")
}
