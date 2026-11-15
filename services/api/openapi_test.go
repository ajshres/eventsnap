package api_test

import (
	"context"
	"os"
	"regexp"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func loadSpec(t *testing.T) *openapi3.T {
	t.Helper()
	doc, err := openapi3.NewLoader().LoadFromFile("openapi.yaml")
	if err != nil {
		t.Fatalf("load openapi.yaml: %v", err)
	}
	return doc
}

func operation(t *testing.T, doc *openapi3.T, method, path string) *openapi3.Operation {
	t.Helper()
	item := doc.Paths.Find(path)
	if item == nil {
		t.Fatalf("path %s missing", path)
	}
	op := item.GetOperation(method)
	if op == nil {
		t.Fatalf("%s %s missing", method, path)
	}
	return op
}

func TestSpecIsValidOpenAPI(t *testing.T) {
	doc := loadSpec(t)
	if err := doc.Validate(context.Background()); err != nil {
		t.Fatalf("spec invalid: %v", err)
	}
}

var operations = []struct{ id, method, path string }{
	{"getHealth", "GET", "/api/healthz"},
	{"getMe", "GET", "/api/me"},
	{"listEvents", "GET", "/api/events"},
	{"createEvent", "POST", "/api/events"},
	{"getEvent", "GET", "/api/events/{eventId}"},
	{"updateEvent", "PATCH", "/api/events/{eventId}"},
	{"deleteEvent", "DELETE", "/api/events/{eventId}"},
	{"regenerateLink", "POST", "/api/events/{eventId}/regenerate-link"},
	{"closeEvent", "POST", "/api/events/{eventId}/close"},
	{"reopenEvent", "POST", "/api/events/{eventId}/reopen"},
	{"getPublicEvent", "GET", "/api/public/events/{slug}"},
	{"startGuestSession", "POST", "/api/public/events/{slug}/session"},
	{"beginUpload", "POST", "/api/public/events/{slug}/uploads"},
	{"completeUpload", "POST", "/api/public/events/{slug}/uploads/{uploadId}/complete"},
	{"listPlans", "GET", "/api/admin/plans"},
	{"listTenants", "GET", "/api/admin/tenants"},
	{"updateTenantEntitlements", "PATCH", "/api/admin/tenants/{tenantId}/entitlements"},
}

func TestOperationIDsLiveOnTheirMethodAndPath(t *testing.T) {
	doc := loadSpec(t)
	for _, c := range operations {
		t.Run(c.id, func(t *testing.T) {
			if got := operation(t, doc, c.method, c.path).OperationID; got != c.id {
				t.Errorf("%s %s operationId = %q, want %q", c.method, c.path, got, c.id)
			}
		})
	}
}

func TestOperationsRequireTheRightSecurityScheme(t *testing.T) {
	doc := loadSpec(t)
	want := map[string]string{
		"getMe": "bearer", "listEvents": "bearer", "createEvent": "bearer",
		"getEvent": "bearer", "updateEvent": "bearer", "deleteEvent": "bearer",
		"regenerateLink": "bearer", "closeEvent": "bearer", "reopenEvent": "bearer",
		"startGuestSession": "deviceToken", "beginUpload": "deviceToken", "completeUpload": "deviceToken",
		"getHealth": "", "getPublicEvent": "",
		"listPlans": "bearer", "listTenants": "bearer", "updateTenantEntitlements": "bearer",
	}
	for _, c := range operations {
		scheme := want[c.id]
		t.Run(c.id, func(t *testing.T) {
			op := operation(t, doc, c.method, c.path)
			reqs := doc.Security
			if op.Security != nil {
				reqs = *op.Security
			}
			if scheme == "" {
				for _, r := range reqs {
					if len(r) > 0 {
						t.Fatalf("expected no security requirement, got %v", reqs)
					}
				}
				return
			}
			if len(reqs) == 0 {
				t.Fatalf("expected security %q, got none", scheme)
			}
			for _, r := range reqs {
				if _, ok := r[scheme]; !ok || len(r) != 1 {
					t.Fatalf("expected only %q, got %v", scheme, r)
				}
			}
		})
	}
}

func TestErrorCodeEnumCoversEveryApperrCode(t *testing.T) {
	src, err := os.ReadFile("internal/apperr/apperr.go")
	if err != nil {
		t.Fatal(err)
	}
	matches := regexp.MustCompile(`\bCode\s*=\s*"([a-z_]+)"`).FindAllStringSubmatch(string(src), -1)
	if len(matches) == 0 {
		t.Fatal("no codes parsed from apperr.go")
	}
	doc := loadSpec(t)
	ref := doc.Components.Schemas["Error"]
	if ref == nil || ref.Value == nil {
		t.Fatal("Error schema missing")
	}
	code := ref.Value.Properties["code"]
	if code == nil || code.Value == nil {
		t.Fatal("Error.code property missing")
	}
	enum := map[string]bool{}
	for _, v := range code.Value.Enum {
		if s, ok := v.(string); ok {
			enum[s] = true
		}
	}
	for _, m := range matches {
		if !enum[m[1]] {
			t.Errorf("Error.code enum missing %q", m[1])
		}
	}
}

func TestEventSchemasNeverExposeThePin(t *testing.T) {
	doc := loadSpec(t)
	for _, name := range []string{"Event", "PublicEvent"} {
		ref := doc.Components.Schemas[name]
		if ref == nil || ref.Value == nil {
			t.Errorf("%s schema missing", name)
			continue
		}
		for _, banned := range []string{"pin", "pinHash"} {
			if _, ok := ref.Value.Properties[banned]; ok {
				t.Errorf("%s exposes %q", name, banned)
			}
		}
	}
	if ev := doc.Components.Schemas["Event"]; ev != nil && ev.Value != nil {
		if _, ok := ev.Value.Properties["pinSet"]; !ok {
			t.Error("Event should have pinSet")
		}
	}
}

func schemaProps(t *testing.T, doc *openapi3.T, name string) *openapi3.Schema {
	t.Helper()
	ref := doc.Components.Schemas[name]
	if ref == nil || ref.Value == nil {
		t.Fatalf("%s schema missing", name)
	}
	return ref.Value
}

func enumOf(s *openapi3.Schema) map[string]bool {
	out := map[string]bool{}
	for _, v := range s.Enum {
		if str, ok := v.(string); ok {
			out[str] = true
		}
	}
	return out
}

func sameSet(got map[string]bool, want ...string) bool {
	if len(got) != len(want) {
		return false
	}
	for _, w := range want {
		if !got[w] {
			return false
		}
	}
	return true
}

func TestAdminSchemasNameTheirRequiredFields(t *testing.T) {
	doc := loadSpec(t)
	cases := []struct {
		schema   string
		required []string
	}{
		{"PlanPreset", []string{"id", "entitlements"}},
		{"AdminTenant", []string{"id", "ownerEmail", "plan", "entitlements", "eventsUsed"}},
		{"EntitlementsUpdate", []string{"plan"}},
	}
	for _, c := range cases {
		t.Run(c.schema, func(t *testing.T) {
			s := schemaProps(t, doc, c.schema)
			got := map[string]bool{}
			for _, r := range s.Required {
				got[r] = true
			}
			if !sameSet(got, c.required...) {
				t.Errorf("%s required = %v, want %v", c.schema, s.Required, c.required)
			}
			for _, r := range c.required {
				if _, ok := s.Properties[r]; !ok {
					t.Errorf("%s missing property %q", c.schema, r)
				}
			}
		})
	}
}

func TestPlanEnumsMatchTheAdr(t *testing.T) {
	doc := loadSpec(t)
	idProp := schemaProps(t, doc, "PlanPreset").Properties["id"]
	if idProp == nil || idProp.Value == nil || !sameSet(enumOf(idProp.Value), "free", "pro", "premium") {
		t.Error("PlanPreset.id enum should be free|pro|premium")
	}
	planProp := schemaProps(t, doc, "EntitlementsUpdate").Properties["plan"]
	if planProp == nil || planProp.Value == nil || !sameSet(enumOf(planProp.Value), "free", "pro", "premium", "custom") {
		t.Error("EntitlementsUpdate.plan enum should be free|pro|premium|custom")
	}
}

func TestAdminOperationsDeclareTheirErrorResponses(t *testing.T) {
	doc := loadSpec(t)
	cases := []struct {
		method, path string
		codes        []string
	}{
		{"GET", "/api/admin/plans", []string{"401", "403"}},
		{"GET", "/api/admin/tenants", []string{"401", "403"}},
		{"PATCH", "/api/admin/tenants/{tenantId}/entitlements", []string{"400", "401", "403", "404"}},
	}
	for _, c := range cases {
		t.Run(c.method+" "+c.path, func(t *testing.T) {
			op := operation(t, doc, c.method, c.path)
			for _, code := range c.codes {
				if op.Responses.Value(code) == nil {
					t.Errorf("response %s not declared", code)
				}
			}
		})
	}
}

func TestErrorCodeEnumIncludesEmailRequired(t *testing.T) {
	doc := loadSpec(t)
	code := doc.Components.Schemas["Error"].Value.Properties["code"].Value
	for _, v := range code.Enum {
		if v == "email_required" {
			return
		}
	}
	t.Fatal(`Error.code enum missing "email_required" (ADR 0019)`)
}
