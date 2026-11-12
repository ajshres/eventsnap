package httpapi_test

import (
	"net/http"
	"net/url"
	"testing"
)

// seedReadyPhoto completes one photo upload by the device and returns its id.
func (a *api) seedReadyPhoto(slug, dev string) string {
	a.t.Helper()
	a.startSession(slug, dev)
	tk := a.beginPhoto(slug, dev)
	calls := a.store.Presigns()
	a.store.Put(calls[len(calls)-1].Key, jpegBytes(1000), "image/jpeg")
	id := tk["uploadId"].(string)
	a.mustStatus(a.guest(dev, "POST", pubPath(slug, "/uploads/"+id+"/complete"), ""), 200)
	return id
}

func uploadsPath(eventID, rest string) string { return "/api/events/" + eventID + "/uploads" + rest }

func itemIDs(t *testing.T, page map[string]any) []string {
	t.Helper()
	var out []string
	for _, it := range page["items"].([]any) {
		out = append(out, it.(map[string]any)["id"].(string))
	}
	return out
}

func TestListUploadsPagesWithCursor(t *testing.T) {
	a := newAPI(t)
	slug, id := a.newEvent("")
	one := a.seedReadyPhoto(slug, devTok(1))
	two := a.seedReadyPhoto(slug, devTok(2))

	p1 := a.mustStatus(a.do(owner, "GET", uploadsPath(id, "?kind=photo&limit=1"), ""), 200).json(t)
	ids := itemIDs(t, p1)
	cur, _ := p1["nextCursor"].(string)
	if len(ids) != 1 || cur == "" {
		t.Fatalf("page 1 = %v, want 1 item and a nextCursor", p1)
	}
	p2 := a.mustStatus(a.do(owner, "GET", uploadsPath(id, "?kind=photo&limit=1&cursor="+url.QueryEscape(cur)), ""), 200).json(t)
	ids2 := itemIDs(t, p2)
	if len(ids2) != 1 || ids2[0] == ids[0] {
		t.Fatalf("page 2 = %v, want the other upload than %v", p2, ids)
	}
	if got := map[string]bool{ids[0]: true, ids2[0]: true}; !got[one] || !got[two] {
		t.Fatalf("pages gave %v %v, want %s and %s", ids, ids2, one, two)
	}
	if next, _ := p2["nextCursor"].(string); next != "" {
		t.Fatalf("last page nextCursor = %q, want none", next)
	}
}

// The spec bounds limit to 1..60 and lists no 400 for listUploads: out-of-range limits clamp.
func TestListUploadsClampsOutOfRangeLimit(t *testing.T) {
	a := newAPI(t)
	slug, id := a.newEvent("")
	a.seedReadyPhoto(slug, devTok(1))
	a.seedReadyPhoto(slug, devTok(2))
	for _, q := range []string{"?limit=0", "?limit=61"} {
		r := a.mustStatus(a.do(owner, "GET", uploadsPath(id, q), ""), 200).json(t)
		if n := len(itemIDs(t, r)); n == 0 {
			t.Fatalf("%s returned no items", q)
		}
	}
	one := a.mustStatus(a.do(owner, "GET", uploadsPath(id, "?limit=0"), ""), 200).json(t)
	if n := len(itemIDs(t, one)); n != 1 {
		t.Fatalf("limit=0 clamps to 1, got %d items", n)
	}
}

func TestListUploadsRefusesBadCursor(t *testing.T) {
	a := newAPI(t)
	_, id := a.newEvent("")
	a.wantError(a.do(owner, "GET", uploadsPath(id, "?cursor=not-a-cursor"), ""), 400, "invalid_request")
}

func TestHostHidesAnUpload(t *testing.T) {
	a := newAPI(t)
	slug, id := a.newEvent("")
	up := a.seedReadyPhoto(slug, devTok(1))
	r := a.mustStatus(a.do(owner, "PATCH", uploadsPath(id, "/"+up), `{"hidden":true}`), 200).json(t)
	if r["id"] != up || r["hidden"] != true {
		t.Fatalf("patched upload = %v", r)
	}
	a.wantError(a.do(owner, "PATCH", uploadsPath(id, "/"+up), `{"hidden":true,"extra":1}`), 400, "invalid_request")
}

func TestHostGetsADownloadLink(t *testing.T) {
	a := newAPI(t)
	slug, id := a.newEvent("")
	up := a.seedReadyPhoto(slug, devTok(1))
	r := a.mustStatus(a.do(owner, "GET", uploadsPath(id, "/"+up+"/download"), ""), 200).json(t)
	if u, _ := r["url"].(string); u == "" {
		t.Fatalf("download = %v, want a url", r)
	}
}

func TestHostDeletesAnUpload(t *testing.T) {
	a := newAPI(t)
	slug, id := a.newEvent("")
	up := a.seedReadyPhoto(slug, devTok(1))
	a.mustStatus(a.do(owner, "DELETE", uploadsPath(id, "/"+up), ""), 204)
	list := a.mustStatus(a.do(owner, "GET", uploadsPath(id, ""), ""), 200).json(t)
	if n := len(itemIDs(t, list)); n != 0 {
		t.Fatalf("list after delete has %d items, want 0", n)
	}
}

func TestUploadRoutesNeedSignIn(t *testing.T) {
	a := newAPI(t)
	slug, id := a.newEvent("")
	up := a.seedReadyPhoto(slug, devTok(1))
	for _, r := range []struct{ method, path, body string }{
		{http.MethodGet, uploadsPath(id, ""), ""},
		{http.MethodPatch, uploadsPath(id, "/"+up), `{"hidden":true}`},
		{http.MethodDelete, uploadsPath(id, "/"+up), ""},
		{http.MethodGet, uploadsPath(id, "/"+up+"/download"), ""},
	} {
		a.wantError(a.do("", r.method, r.path, r.body), 401, "unauthenticated")
	}
}
