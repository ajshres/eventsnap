package uploads_test

// These tests go through the Service interface against a real S3-compatible server (Garage from docker-compose).
// They are skipped unless UPLOADS_TEST_S3_ENDPOINT is set, for example:
//
//	UPLOADS_TEST_S3_ENDPOINT=http://localhost:3900 S3_ACCESS_KEY=... S3_SECRET_KEY=... \
//	S3_BUCKET=eventsnap-media S3_REGION=garage go test ./internal/uploads/

import (
	"bytes"
	"context"
	"errors"
	"mime/multipart"
	"net/http"
	"os"
	"testing"

	"eventsnap/api/internal/uploads"
)

const maxBytes = 4096

func newService(t *testing.T) *uploads.Service {
	t.Helper()
	endpoint := os.Getenv("UPLOADS_TEST_S3_ENDPOINT")
	if endpoint == "" {
		t.Skip("UPLOADS_TEST_S3_ENDPOINT not set; start the local stack to run storage tests")
	}
	return uploads.New(uploads.Config{
		Bucket:           envOr("S3_BUCKET", "eventsnap-media"),
		Region:           envOr("S3_REGION", "garage"),
		AccessKey:        os.Getenv("S3_ACCESS_KEY"),
		SecretKey:        os.Getenv("S3_SECRET_KEY"),
		InternalEndpoint: endpoint,
		PublicEndpoint:   endpoint,
		MaxBytes:         maxBytes,
	})
}

func envOr(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}

var target = uploads.Target{TenantID: "test", EventID: "test"}

// post sends the file the way a browser would. It returns the HTTP status.
func post(t *testing.T, tk uploads.Ticket, body []byte) int {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for k, v := range tk.Fields {
		_ = w.WriteField(k, v)
	}
	fw, _ := w.CreateFormFile("file", "test.bin")
	_, _ = fw.Write(body)
	_ = w.Close()
	resp, err := http.Post(tk.URL, w.FormDataContentType(), &buf)
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	resp.Body.Close()
	return resp.StatusCode
}

func TestUploadThenConfirm(t *testing.T) {
	s, ctx := newService(t), context.Background()
	tk, err := s.Begin(ctx, target, "image/jpeg")
	if err != nil {
		t.Fatal(err)
	}
	if code := post(t, tk, make([]byte, 1024)); code >= 300 {
		t.Fatalf("upload refused: HTTP %d", code)
	}
	up, err := s.Confirm(ctx, target, tk.UploadID)
	if err != nil {
		t.Fatal(err)
	}
	if up.Size != 1024 || up.ContentType != "image/jpeg" {
		t.Fatalf("got %+v", up)
	}
}

func TestConfirmBeforeUpload(t *testing.T) {
	s, ctx := newService(t), context.Background()
	tk, err := s.Begin(ctx, target, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Confirm(ctx, target, tk.UploadID); !errors.Is(err, uploads.ErrNotUploaded) {
		t.Fatalf("want ErrNotUploaded, got %v", err)
	}
}

func TestOversizedUploadIsRejectedAndRemoved(t *testing.T) {
	s, ctx := newService(t), context.Background()
	tk, err := s.Begin(ctx, target, "")
	if err != nil {
		t.Fatal(err)
	}
	if code := post(t, tk, make([]byte, maxBytes+1)); code >= 300 {
		t.Skipf("storage refused the oversized POST itself (HTTP %d); nothing left for Confirm to check", code)
	}
	if _, err := s.Confirm(ctx, target, tk.UploadID); !errors.Is(err, uploads.ErrTooLarge) {
		t.Fatalf("want ErrTooLarge, got %v", err)
	}
	if _, err := s.Confirm(ctx, target, tk.UploadID); !errors.Is(err, uploads.ErrNotUploaded) {
		t.Fatalf("oversized object should be deleted; got %v", err)
	}
}

func TestInvalidIDsAreRefused(t *testing.T) {
	s, ctx := newService(t), context.Background()
	bad := []uploads.Target{{TenantID: "", EventID: "e"}, {TenantID: "../x", EventID: "e"}, {TenantID: "t", EventID: "a/b"}}
	for _, tg := range bad {
		if _, err := s.Begin(ctx, tg, ""); !errors.Is(err, uploads.ErrInvalidTarget) {
			t.Errorf("Begin(%+v): want ErrInvalidTarget, got %v", tg, err)
		}
	}
	if _, err := s.Confirm(ctx, target, "../../other"); !errors.Is(err, uploads.ErrInvalidTarget) {
		t.Errorf("Confirm with traversal id: want ErrInvalidTarget, got %v", err)
	}
}
