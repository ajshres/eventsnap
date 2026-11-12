package api_test

import (
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

// FR-C7, SEC-1, MT-9: the host gallery contract.
const (
	galleryList     = "/api/events/{eventId}/uploads"
	galleryUpload   = "/api/events/{eventId}/uploads/{uploadId}"
	galleryDownload = "/api/events/{eventId}/uploads/{uploadId}/download"
)

func requireBearer(t *testing.T, doc *openapi3.T, op *openapi3.Operation) {
	t.Helper()
	reqs := doc.Security
	if op.Security != nil {
		reqs = *op.Security
	}
	if len(reqs) == 0 {
		t.Fatal("expected bearer security, got none")
	}
	for _, r := range reqs {
		if _, ok := r["bearer"]; !ok || len(r) != 1 {
			t.Fatalf("expected only bearer, got %v", r)
		}
	}
}

func requireResponse(t *testing.T, op *openapi3.Operation, status int) *openapi3.Response {
	t.Helper()
	r := op.Responses.Status(status)
	if r == nil || r.Value == nil {
		t.Fatalf("response %d missing", status)
	}
	return r.Value
}

func jsonSchema(t *testing.T, r *openapi3.Response) *openapi3.Schema {
	t.Helper()
	mt := r.Content.Get("application/json")
	if mt == nil || mt.Schema == nil || mt.Schema.Value == nil {
		t.Fatal("no application/json schema")
	}
	return mt.Schema.Value
}

func requireProp(t *testing.T, s *openapi3.Schema, name, typ string) *openapi3.Schema {
	t.Helper()
	p := s.Properties[name]
	if p == nil || p.Value == nil {
		t.Fatalf("property %q missing", name)
	}
	if !p.Value.Type.Is(typ) {
		t.Fatalf("property %q type = %v, want %s", name, p.Value.Type, typ)
	}
	return p.Value
}

func requireRequired(t *testing.T, s *openapi3.Schema, names ...string) {
	t.Helper()
	have := map[string]bool{}
	for _, n := range s.Required {
		have[n] = true
	}
	for _, n := range names {
		if !have[n] {
			t.Errorf("%q should be required", n)
		}
	}
}

func queryParam(op *openapi3.Operation, name string) *openapi3.Parameter {
	for _, p := range op.Parameters {
		if p.Value != nil && p.Value.In == "query" && p.Value.Name == name {
			return p.Value
		}
	}
	return nil
}

func TestGalleryListDeclaresFiltersAndPagedResponse(t *testing.T) {
	doc := loadSpec(t)
	op := operation(t, doc, "GET", galleryList)
	requireBearer(t, doc, op)

	kind := queryParam(op, "kind")
	if kind == nil || kind.Schema == nil || kind.Schema.Value == nil {
		t.Fatal("query parameter kind missing")
	}
	var got []string
	for _, v := range kind.Schema.Value.Enum {
		got = append(got, v.(string))
	}
	if strings.Join(got, ",") != "photo,video" {
		t.Errorf("kind enum = %v, want [photo video]", got)
	}

	cursor := queryParam(op, "cursor")
	if cursor == nil || !cursor.Schema.Value.Type.Is("string") {
		t.Error("query parameter cursor (string) missing")
	}

	limit := queryParam(op, "limit")
	if limit == nil || !limit.Schema.Value.Type.Is("integer") {
		t.Fatal("query parameter limit (integer) missing")
	}
	if m := limit.Schema.Value.Max; m == nil || *m != 60 {
		t.Errorf("limit max = %v, want 60", m)
	}

	body := jsonSchema(t, requireResponse(t, op, 200))
	requireRequired(t, body, "items")
	items := requireProp(t, body, "items", "array")
	if items.Items == nil || items.Items.Ref != "#/components/schemas/GalleryUpload" {
		t.Errorf("items element ref = %v, want GalleryUpload", items.Items)
	}
	requireProp(t, body, "nextCursor", "string")
	for _, n := range body.Required {
		if n == "nextCursor" {
			t.Error("nextCursor must be optional")
		}
	}
	requireResponse(t, op, 404)
}

func TestGalleryUploadSchemaDeclaresItsFields(t *testing.T) {
	doc := loadSpec(t)
	ref := doc.Components.Schemas["GalleryUpload"]
	if ref == nil || ref.Value == nil {
		t.Fatal("GalleryUpload schema missing")
	}
	s := ref.Value
	requireRequired(t, s, "id", "kind", "contentType", "sizeBytes", "createdAt", "hidden", "thumbUrl", "url")
	for _, n := range []string{"id", "kind", "contentType", "thumbUrl", "url"} {
		requireProp(t, s, n, "string")
	}
	requireProp(t, s, "sizeBytes", "integer")
	requireProp(t, s, "hidden", "boolean")
	if c := requireProp(t, s, "createdAt", "string"); c.Format != "date-time" {
		t.Errorf("createdAt format = %q, want date-time", c.Format)
	}
}

func TestGalleryPatchSetsHiddenAndReturnsTheUpload(t *testing.T) {
	doc := loadSpec(t)
	op := operation(t, doc, "PATCH", galleryUpload)
	requireBearer(t, doc, op)
	if op.RequestBody == nil || op.RequestBody.Value == nil {
		t.Fatal("request body missing")
	}
	mt := op.RequestBody.Value.Content.Get("application/json")
	if mt == nil || mt.Schema == nil || mt.Schema.Value == nil {
		t.Fatal("request body has no application/json schema")
	}
	requireRequired(t, mt.Schema.Value, "hidden")
	requireProp(t, mt.Schema.Value, "hidden", "boolean")

	ok := requireResponse(t, op, 200).Content.Get("application/json")
	if ok == nil || ok.Schema == nil || ok.Schema.Ref != "#/components/schemas/GalleryUpload" {
		t.Error("200 should return GalleryUpload")
	}
	requireResponse(t, op, 404)
}

func TestGalleryDeleteReturnsNoContent(t *testing.T) {
	doc := loadSpec(t)
	op := operation(t, doc, "DELETE", galleryUpload)
	requireBearer(t, doc, op)
	requireResponse(t, op, 204)
	requireResponse(t, op, 404)
}

func TestGalleryDownloadReturnsASignedUrl(t *testing.T) {
	doc := loadSpec(t)
	op := operation(t, doc, "GET", galleryDownload)
	requireBearer(t, doc, op)
	body := jsonSchema(t, requireResponse(t, op, 200))
	requireRequired(t, body, "url")
	requireProp(t, body, "url", "string")
	requireResponse(t, op, 404)
}
