package zips_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/events"
	"eventsnap/api/internal/uploads"
	"eventsnap/api/internal/zips"
)

// Requirements: FR-C7, SEC-1, ADR 0020.
//
// Port change these tests define (package zips), next to ListFinished:
//
//	Uploads.ListByIDs(ctx, tenantID, eventID string, ids []string) ([]uploads.Upload, error)
//
// It returns the uploads of that tenant's event among ids, in any status. An id that is
// unknown, or belongs to another event or tenant, is simply absent from the result.

// catalog holds uploads of several events and tenants, like the real store.
type catalog struct{ all []uploads.Upload }

func (c catalog) ListFinished(_ context.Context, tenantID, eventID string) ([]uploads.Upload, error) {
	var out []uploads.Upload
	for _, u := range c.all {
		if u.TenantID == tenantID && u.EventID == eventID && (u.Status == uploads.StatusReady || u.Status == uploads.StatusHidden) {
			out = append(out, u)
		}
	}
	return out, nil
}

func (c catalog) ListByIDs(_ context.Context, tenantID, eventID string, ids []string) ([]uploads.Upload, error) {
	return byIDs(c.all, tenantID, eventID, ids), nil
}

func upload(id, tenant, event string, status uploads.Status, size int64) uploads.Upload {
	return uploads.Upload{ID: id, TenantID: tenant, EventID: event, Kind: uploads.KindPhoto, ContentType: "image/jpeg",
		Key: "tenants/" + tenant + "/events/" + event + "/uploads/" + id, SizeBytes: size, Status: status,
		CreatedAt: time.Date(2026, 12, 9, 18, 5, 7, 0, time.UTC)}
}

func selectionRig(all []uploads.Upload) (*zips.Service, *recordRunner) {
	runner := &recordRunner{}
	ev := fakeEvents{byID: map[string]events.Event{"e1": {ID: "e1", TenantID: "t1", Slug: "s"}}}
	n := 0
	svc := zips.New(uploads.NewFakeStorage(), zips.NewMemoryRepo(), ev, catalog{all}, runner,
		func() time.Time { return time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC) },
		func() string { n++; return fmt.Sprintf("job%d", n) })
	return svc, runner
}

func selectionFixture() []uploads.Upload {
	return []uploads.Upload{
		upload("ready1", "t1", "e1", uploads.StatusReady, 10),
		upload("ready2", "t1", "e1", uploads.StatusReady, 20),
		upload("hidden1", "t1", "e1", uploads.StatusHidden, 40),
		upload("pending1", "t1", "e1", uploads.StatusPending, 80),
		upload("deleted1", "t1", "e1", uploads.StatusDeleted, 160),
		upload("other-event", "t1", "e2", uploads.StatusReady, 5),
		upload("other-tenant", "t2", "e1", uploads.StatusReady, 5),
	}
}

func TestStartSelectedValidatesTheIDList(t *testing.T) {
	const refusedMsg = "upload not found in this event"
	cases := []struct {
		name      string
		ids       []string
		wantCount int
		wantBytes int64
		wantErr   string // "" means success
	}{
		{"duplicate ids count once", []string{"ready1", "ready1", "ready2"}, 2, 30, ""},
		{"a hidden upload is included", []string{"ready1", "hidden1"}, 2, 50, ""},
		{"pending and deleted uploads are skipped when another is ready", []string{"ready1", "pending1", "deleted1"}, 1, 10, ""},
		{"all chosen not ready is nothing to download", []string{"pending1", "deleted1"}, 0, 0, "nothing to download"},
		{"empty list is invalid", []string{}, 0, 0, "*"},
		{"unknown id is refused", []string{"ready1", "nope"}, 0, 0, refusedMsg},
		{"upload of another event is refused", []string{"ready1", "other-event"}, 0, 0, refusedMsg},
		{"upload of another tenant is refused", []string{"ready1", "other-tenant"}, 0, 0, refusedMsg},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			svc, runner := selectionRig(selectionFixture())
			job, err := svc.StartSelected(context.Background(), "t1", "e1", c.ids)
			if c.wantErr == "" {
				if err != nil {
					t.Fatalf("StartSelected: %v", err)
				}
				if job.FileCount != c.wantCount || job.TotalBytes != c.wantBytes {
					t.Fatalf("FileCount, TotalBytes = %d, %d; want %d, %d", job.FileCount, job.TotalBytes, c.wantCount, c.wantBytes)
				}
				return
			}
			ae, ok := err.(*apperr.Error)
			if !ok || ae.Code != apperr.InvalidRequest {
				t.Fatalf("err = %v, want apperr.InvalidRequest", err)
			}
			if c.wantErr != "*" && ae.Message != c.wantErr {
				t.Fatalf("message = %q, want %q", ae.Message, c.wantErr)
			}
			if len(runner.runs()) != 0 {
				t.Fatalf("a refused selection started a job")
			}
		})
	}
}

func TestStartSelectedRefusesMoreThanAThousandIDs(t *testing.T) {
	svc, _ := selectionRig(selectionFixture())
	ids := make([]string, 1001)
	for i := range ids {
		ids[i] = fmt.Sprintf("id%d", i)
	}
	ids[0] = "ready1"
	_, err := svc.StartSelected(context.Background(), "t1", "e1", ids)
	if ae, ok := err.(*apperr.Error); !ok || ae.Code != apperr.InvalidRequest {
		t.Fatalf("err = %v, want apperr.InvalidRequest", err)
	}
}
