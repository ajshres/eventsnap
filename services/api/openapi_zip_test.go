package api_test

import (
	"strings"
	"testing"
)

// FR-C7, SEC-1, ADR 0015: the host ZIP background-job contract.
const (
	zipStart = "/api/events/{eventId}/zip"
	zipPoll  = "/api/events/{eventId}/zip/{jobId}"
)

func TestZipStartReturnsAcceptedZipJob(t *testing.T) {
	doc := loadSpec(t)
	op := operation(t, doc, "POST", zipStart)
	if op.OperationID != "startZip" {
		t.Errorf("operationId = %q, want startZip", op.OperationID)
	}
	requireBearer(t, doc, op)
	acc := requireResponse(t, op, 202).Content.Get("application/json")
	if acc == nil || acc.Schema == nil || acc.Schema.Ref != "#/components/schemas/ZipJob" {
		t.Error("202 should return ZipJob")
	}
	requireResponse(t, op, 401)
	requireResponse(t, op, 404)
}

func TestZipStartDeclaresBadRequestForAnEventWithNothingToDownload(t *testing.T) {
	doc := loadSpec(t)
	op := operation(t, doc, "POST", zipStart)
	bad := requireResponse(t, op, 400).Content.Get("application/json")
	if bad == nil || bad.Schema == nil || bad.Schema.Ref != "#/components/schemas/Error" {
		t.Error("400 should return the shared Error schema")
	}
}

func TestZipPollReturnsZipJobForAJobId(t *testing.T) {
	doc := loadSpec(t)
	op := operation(t, doc, "GET", zipPoll)
	if op.OperationID != "getZip" {
		t.Errorf("operationId = %q, want getZip", op.OperationID)
	}
	requireBearer(t, doc, op)
	found := false
	for _, p := range doc.Paths.Find(zipPoll).Parameters {
		if p.Value != nil && p.Value.In == "path" && p.Value.Name == "jobId" {
			found = true
		}
	}
	for _, p := range op.Parameters {
		if p.Value != nil && p.Value.In == "path" && p.Value.Name == "jobId" {
			found = true
		}
	}
	if !found {
		t.Error("path parameter jobId missing")
	}
	ok := requireResponse(t, op, 200).Content.Get("application/json")
	if ok == nil || ok.Schema == nil || ok.Schema.Ref != "#/components/schemas/ZipJob" {
		t.Error("200 should return ZipJob")
	}
	requireResponse(t, op, 401)
	requireResponse(t, op, 404)
}

func TestZipJobSchemaDeclaresItsFields(t *testing.T) {
	doc := loadSpec(t)
	ref := doc.Components.Schemas["ZipJob"]
	if ref == nil || ref.Value == nil {
		t.Fatal("ZipJob schema missing")
	}
	s := ref.Value
	requireRequired(t, s, "id", "status", "fileCount", "totalBytes", "pollAfterMs")
	for _, n := range s.Required {
		if n == "url" || n == "expiresAt" {
			t.Errorf("%q must be optional", n)
		}
	}
	requireProp(t, s, "id", "string")
	status := requireProp(t, s, "status", "string")
	var got []string
	for _, v := range status.Enum {
		got = append(got, v.(string))
	}
	if strings.Join(got, ",") != "pending,running,ready,failed" {
		t.Errorf("status enum = %v, want [pending running ready failed]", got)
	}
	requireProp(t, s, "fileCount", "integer")
	if b := requireProp(t, s, "totalBytes", "integer"); b.Format != "int64" {
		t.Errorf("totalBytes format = %q, want int64", b.Format)
	}
	requireProp(t, s, "pollAfterMs", "integer")
	requireProp(t, s, "url", "string")
	if e := requireProp(t, s, "expiresAt", "string"); e.Format != "date-time" {
		t.Errorf("expiresAt format = %q, want date-time", e.Format)
	}
}
