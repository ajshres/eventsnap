package uploads_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/events"
	"eventsnap/api/internal/uploads"
)

// ForTenant is the tenant-scoped event lookup List needs (ADR 0013): the event, or
// NotFound when it is unknown or belongs to another tenant. Defined here as the
// fake of the new uploads.Events method.
func (f *fakeEvents) ForTenant(_ context.Context, tenantID, eventID string) (events.Event, error) {
	for _, e := range f.byslug {
		if e.ID == eventID && e.TenantID == tenantID {
			return e, nil
		}
	}
	return events.Event{}, apperr.New(apperr.NotFound, "event not found")
}

// seed inserts an upload of event e1 (tenant t1) created min minutes after fixedNow.
func (h *harness) seed(t *testing.T, id string, kind uploads.Kind, st uploads.Status, min int) {
	t.Helper()
	ct := "image/jpeg"
	if kind == uploads.KindVideo {
		ct = "video/mp4"
	}
	err := h.repo.Insert(context.Background(), uploads.Upload{
		ID: id, TenantID: "t1", EventID: "e1", DeviceToken: device, Kind: kind,
		Key: "tenants/t1/events/e1/" + id + "/original", ContentType: ct,
		DeclaredBytes: 100, SizeBytes: 100, Status: st,
		CreatedAt: fixedNow.Add(time.Duration(min) * time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}
}

func ids(items []uploads.GalleryItem) string {
	var s []string
	for _, i := range items {
		s = append(s, i.ID)
	}
	return strings.Join(s, ",")
}

func (h *harness) list(f uploads.ListFilter) (uploads.Page, error) {
	return h.svc.List(context.Background(), "t1", "e1", f)
}

func TestListReturnsOnlyReadyUploadsNewestFirst(t *testing.T) {
	h := newHarness()
	h.seed(t, "old", uploads.KindPhoto, uploads.StatusReady, 1)
	h.seed(t, "new", uploads.KindVideo, uploads.StatusReady, 3)
	h.seed(t, "mid", uploads.KindPhoto, uploads.StatusReady, 2)
	h.seed(t, "pend", uploads.KindPhoto, uploads.StatusPending, 4)
	h.seed(t, "comp", uploads.KindPhoto, uploads.StatusCompleting, 5)
	h.seed(t, "gone", uploads.KindPhoto, uploads.StatusDeleted, 6)

	p, err := h.list(uploads.ListFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(p.Items); got != "new,mid,old" {
		t.Errorf("items = %q, want new,mid,old", got)
	}
	if p.NextCursor != "" {
		t.Errorf("NextCursor = %q, want empty on the last page", p.NextCursor)
	}
	first := p.Items[0]
	if first.Kind != uploads.KindVideo || first.ContentType != "video/mp4" || first.SizeBytes != 100 ||
		!first.CreatedAt.Equal(fixedNow.Add(3*time.Minute)) || first.Hidden {
		t.Errorf("first item = %+v", first)
	}
}

func TestListPagesWithoutDuplicatesOrGapsEvenWhenCreatedAtTies(t *testing.T) {
	h := newHarness()
	// u1..u5 share one createdAt; u6 is newer. Ties break by id, descending.
	for _, id := range []string{"u1", "u2", "u3", "u4", "u5"} {
		h.seed(t, id, uploads.KindPhoto, uploads.StatusReady, 1)
	}
	h.seed(t, "u6", uploads.KindPhoto, uploads.StatusReady, 2)

	var all []string
	cursor := ""
	for page := 0; page < 10; page++ {
		p, err := h.list(uploads.ListFilter{Limit: 2, Cursor: cursor})
		if err != nil {
			t.Fatal(err)
		}
		if len(p.Items) > 2 {
			t.Fatalf("page has %d items, limit 2", len(p.Items))
		}
		all = append(all, ids(p.Items))
		cursor = p.NextCursor
		if cursor == "" {
			break
		}
	}
	if got := strings.Join(all, "|"); got != "u6,u5|u4,u3|u2,u1" {
		t.Errorf("pages = %q, want u6,u5|u4,u3|u2,u1", got)
	}
}

func TestListLimitDefaultsTo30AndClampsTo1To60(t *testing.T) {
	h := newHarness()
	for i := 0; i < 70; i++ {
		h.seed(t, fmt.Sprintf("u%02d", i), uploads.KindPhoto, uploads.StatusReady, i)
	}
	cases := []struct {
		limit, want int
		more        bool
	}{{0, 30, true}, {-5, 1, true}, {1, 1, true}, {60, 60, true}, {500, 60, true}}
	for _, c := range cases {
		p, err := h.list(uploads.ListFilter{Limit: c.limit})
		if err != nil {
			t.Fatal(err)
		}
		if len(p.Items) != c.want || (p.NextCursor != "") != c.more {
			t.Errorf("limit %d: %d items, cursor %q; want %d items, more=%v", c.limit, len(p.Items), p.NextCursor, c.want, c.more)
		}
	}
}

func TestListKindFilter(t *testing.T) {
	h := newHarness()
	h.seed(t, "p1", uploads.KindPhoto, uploads.StatusReady, 1)
	h.seed(t, "v1", uploads.KindVideo, uploads.StatusReady, 2)
	h.seed(t, "p2", uploads.KindPhoto, uploads.StatusReady, 3)
	for kind, want := range map[uploads.Kind]string{uploads.KindPhoto: "p2,p1", uploads.KindVideo: "v1", "": "p2,v1,p1"} {
		p, err := h.list(uploads.ListFilter{Kind: kind})
		if err != nil {
			t.Fatal(err)
		}
		if got := ids(p.Items); got != want {
			t.Errorf("kind %q: items = %q, want %q", kind, got, want)
		}
	}
}

func TestListLinksAreFifteenMinuteInlineSignedURLs(t *testing.T) {
	h := newHarness()
	h.seed(t, "u1", uploads.KindPhoto, uploads.StatusReady, 1)
	p, err := h.list(uploads.ListFilter{})
	if err != nil || len(p.Items) != 1 {
		t.Fatalf("List = %+v, %v", p, err)
	}
	want, _ := h.storage.PresignGet(context.Background(), "tenants/t1/events/e1/u1/original", 15*time.Minute, "")
	it := p.Items[0]
	if it.URL != want {
		t.Errorf("URL = %q, want %q", it.URL, want)
	}
	if it.ThumbURL != it.URL {
		t.Errorf("ThumbURL = %q, want the same as URL while there is no thumbnail", it.ThumbURL)
	}
	if !strings.Contains(it.URL, "expires=900") || strings.Contains(it.URL, "attachment") {
		t.Errorf("URL %q should expire in 900s and be inline", it.URL)
	}
}

func TestListOfAnotherTenantsOrUnknownEventIsNotFound(t *testing.T) {
	h := newHarness()
	h.seed(t, "u1", uploads.KindPhoto, uploads.StatusReady, 1)
	for _, c := range []struct{ tenant, event string }{{"t2", "e1"}, {"t1", "nope"}} {
		_, err := h.svc.List(context.Background(), c.tenant, c.event, uploads.ListFilter{})
		wantCode(t, err, apperr.NotFound)
	}
}

func TestListIncludesHiddenUploadsInTheSameOrderButNotPendingOrDeleted(t *testing.T) {
	h := newHarness()
	h.seed(t, "a", uploads.KindPhoto, uploads.StatusReady, 1)
	h.seed(t, "b", uploads.KindPhoto, uploads.StatusHidden, 2)
	h.seed(t, "c", uploads.KindPhoto, uploads.StatusReady, 3)
	h.seed(t, "pend", uploads.KindPhoto, uploads.StatusPending, 4)
	h.seed(t, "gone", uploads.KindPhoto, uploads.StatusDeleted, 5)

	p, err := h.list(uploads.ListFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(p.Items); got != "c,b,a" {
		t.Fatalf("items = %q, want c,b,a", got)
	}
	if p.Items[0].Hidden || !p.Items[1].Hidden || p.Items[2].Hidden {
		t.Errorf("Hidden flags = %v,%v,%v; want false,true,false", p.Items[0].Hidden, p.Items[1].Hidden, p.Items[2].Hidden)
	}
}

func TestListWithAMalformedCursorIsInvalidRequest(t *testing.T) {
	h := newHarness()
	for _, c := range []string{"!!!not-base64!!!", "bm8tc2VwYXJhdG9y", "Zm9vfGJhcg"} {
		_, err := h.list(uploads.ListFilter{Cursor: c})
		wantCode(t, err, apperr.InvalidRequest)
	}
}
