package httpapi_test

import (
	"context"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers/gorillamux"
)

func startZipOperation(t *testing.T) (*openapi3.T, *openapi3.Operation) {
	t.Helper()
	doc, err := openapi3.NewLoader().LoadFromFile(filepath.Join("..", "..", "openapi.yaml"))
	if err != nil {
		t.Fatalf("load spec: %v", err)
	}
	item := doc.Paths.Find("/api/events/{eventId}/zip")
	if item == nil || item.Post == nil {
		t.Fatal("spec has no POST /api/events/{eventId}/zip")
	}
	if item.Post.OperationID != "startZip" {
		t.Fatalf("operationId = %q, want startZip", item.Post.OperationID)
	}
	return doc, item.Post
}

func TestSpecDeclaresTheStartZipSelectionBody(t *testing.T) {
	_, op := startZipOperation(t)
	if op.RequestBody == nil || op.RequestBody.Value == nil {
		t.Fatal("startZip declares no requestBody")
	}
	rb := op.RequestBody.Value
	if rb.Required {
		t.Error("requestBody must be optional (no body starts the whole event)")
	}
	mt := rb.Content.Get("application/json")
	if mt == nil || mt.Schema == nil || mt.Schema.Value == nil {
		t.Fatal("requestBody has no application/json schema")
	}
	schema := mt.Schema.Value
	for _, req := range schema.Required {
		if req == "uploadIds" {
			t.Error("uploadIds must not be required")
		}
	}
	prop := schema.Properties["uploadIds"]
	if prop == nil || prop.Value == nil {
		t.Fatal("schema has no uploadIds property")
	}
	ids := prop.Value
	if !ids.Type.Is("array") {
		t.Errorf("uploadIds type = %v, want array", ids.Type)
	}
	if ids.MinItems != 1 {
		t.Errorf("uploadIds minItems = %d, want 1", ids.MinItems)
	}
	if ids.MaxItems == nil || *ids.MaxItems != 1000 {
		t.Errorf("uploadIds maxItems = %v, want 1000", ids.MaxItems)
	}
	if ids.Items == nil || ids.Items.Value == nil || !ids.Items.Value.Type.Is("string") {
		t.Error("uploadIds items must be string")
	}
}

func TestSpecAndServiceAgreeOnTheStartZipBody(t *testing.T) {
	doc, _ := startZipOperation(t)
	router, err := gorillamux.NewRouter(doc)
	if err != nil {
		t.Fatalf("router: %v", err)
	}
	many := func(n int) string {
		ids := make([]string, n)
		for i := range ids {
			ids[i] = `"u` + strconv.Itoa(i) + `"`
		}
		return `{"uploadIds":[` + strings.Join(ids, ",") + `]}`
	}
	cases := []struct {
		name, body string
		valid      bool
	}{
		{"valid selection", `{"uploadIds":["a","b"]}`, true},
		{"1000 ids", many(1000), true},
		{"empty body", "", true},
		{"empty list", `{"uploadIds":[]}`, false},
		{"1001 ids", many(1001), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req, err := http.NewRequest("POST", "/api/events/ev1/zip", strings.NewReader(c.body))
			if err != nil {
				t.Fatal(err)
			}
			if c.body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			route, params, err := router.FindRoute(req)
			if err != nil {
				t.Fatalf("find route: %v", err)
			}
			err = openapi3filter.ValidateRequest(context.Background(), &openapi3filter.RequestValidationInput{
				Request: req, PathParams: params, Route: route,
				Options: &openapi3filter.Options{AuthenticationFunc: openapi3filter.NoopAuthenticationFunc},
			})
			if c.valid && err != nil {
				t.Fatalf("spec rejects a body the service accepts: %v", err)
			}
			if !c.valid && err == nil {
				t.Fatal("spec accepts a body the service rejects")
			}
		})
	}
}
