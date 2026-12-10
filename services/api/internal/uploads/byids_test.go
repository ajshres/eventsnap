package uploads_test

import (
	"context"
	"sort"
	"strings"
	"testing"

	"eventsnap/api/internal/uploads"
)

func (h *harness) seedIn(t *testing.T, tenantID, eventID, id string, st uploads.Status) {
	t.Helper()
	err := h.repo.Insert(context.Background(), uploads.Upload{
		ID: id, TenantID: tenantID, EventID: eventID, DeviceToken: device, Kind: uploads.KindPhoto,
		Key: "tenants/" + tenantID + "/events/" + eventID + "/" + id + "/original", ContentType: "image/jpeg",
		DeclaredBytes: 100, SizeBytes: 100, Status: st, CreatedAt: fixedNow,
	})
	if err != nil {
		t.Fatal(err)
	}
}

func (h *harness) byIDs(t *testing.T, want ...string) string {
	t.Helper()
	got, err := h.svc.ListByIDs(context.Background(), "t1", "e1", want)
	if err != nil {
		t.Fatalf("ListByIDs: %v", err)
	}
	var out []string
	for _, u := range got {
		out = append(out, u.ID)
	}
	sort.Strings(out)
	return strings.Join(out, ",")
}

func TestListByIDsReturnsUploadsOfTheEventInAnyStatus(t *testing.T) {
	h := newHarness()
	h.seedIn(t, "t1", "e1", "p", uploads.StatusPending)
	h.seedIn(t, "t1", "e1", "r", uploads.StatusReady)
	h.seedIn(t, "t1", "e1", "h", uploads.StatusHidden)
	if got := h.byIDs(t, "p", "r", "h"); got != "h,p,r" {
		t.Fatalf("got %q, want h,p,r", got)
	}
}

func TestListByIDsLeavesOutAnUnknownID(t *testing.T) {
	h := newHarness()
	h.seedIn(t, "t1", "e1", "r", uploads.StatusReady)
	if got := h.byIDs(t, "nope", "r"); got != "r" {
		t.Fatalf("got %q, want r", got)
	}
}

func TestListByIDsLeavesOutAnUploadOfAnotherEventOfTheTenant(t *testing.T) {
	h := newHarness()
	h.seedIn(t, "t1", "e1", "mine", uploads.StatusReady)
	h.seedIn(t, "t1", "e2", "elsewhere", uploads.StatusReady)
	if got := h.byIDs(t, "mine", "elsewhere"); got != "mine" {
		t.Fatalf("got %q, want mine", got)
	}
}

func TestListByIDsNeverReturnsAnUploadOfAnotherTenant(t *testing.T) {
	h := newHarness()
	h.seedIn(t, "t1", "e1", "mine", uploads.StatusReady)
	h.seedIn(t, "t2", "e1", "same-event-id", uploads.StatusReady)
	h.seedIn(t, "t2", "e9", "other-event", uploads.StatusReady)
	if got := h.byIDs(t, "mine", "same-event-id", "other-event"); got != "mine" {
		t.Fatalf("got %q, want mine", got)
	}
}
