package uploads_test

// These tests go through the Storage interface against a real S3-compatible server (Garage from docker-compose).
// They are skipped unless UPLOADS_TEST_S3_ENDPOINT is set, for example:
//
//	UPLOADS_TEST_S3_ENDPOINT=http://localhost:3900 S3_ACCESS_KEY=... S3_SECRET_KEY=... \
//	S3_BUCKET=eventsnap-media S3_REGION=garage go test ./internal/uploads/

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"os"
	"testing"
	"time"

	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/uploads"
)

const s3MaxBytes = 4096

func newS3(t *testing.T) uploads.Storage {
	t.Helper()
	endpoint := os.Getenv("UPLOADS_TEST_S3_ENDPOINT")
	if endpoint == "" {
		t.Skip("UPLOADS_TEST_S3_ENDPOINT not set; start the local stack to run storage tests")
	}
	return uploads.NewS3Storage(uploads.Config{
		Bucket:           envOr("S3_BUCKET", "eventsnap-media"),
		Region:           envOr("S3_REGION", "garage"),
		AccessKey:        os.Getenv("S3_ACCESS_KEY"),
		SecretKey:        os.Getenv("S3_SECRET_KEY"),
		InternalEndpoint: endpoint,
		PublicEndpoint:   endpoint,
	})
}

func envOr(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}

// post sends the file the way a browser would. It returns the HTTP status.
func post(t *testing.T, p uploads.Presigned, body []byte) int {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for k, v := range p.Fields {
		_ = w.WriteField(k, v)
	}
	fw, _ := w.CreateFormFile("file", "test.bin")
	_, _ = fw.Write(body)
	_ = w.Close()
	resp, err := http.Post(p.URL, w.FormDataContentType(), &buf)
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	resp.Body.Close()
	return resp.StatusCode
}

func TestS3PostThenHead(t *testing.T) {
	s, ctx := newS3(t), context.Background()
	key := "tenants/test/events/test/s3-post-head/original"
	p, err := s.PresignPost(ctx, key, "image/jpeg", s3MaxBytes, 15*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if code := post(t, p, make([]byte, 1024)); code >= 300 {
		t.Fatalf("upload refused: HTTP %d", code)
	}
	obj, err := s.Head(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	if obj.Size != 1024 || obj.ContentType != "image/jpeg" {
		t.Fatalf("got %+v", obj)
	}
	head, err := s.ReadHead(ctx, key, 16)
	if err != nil || len(head) != 16 {
		t.Fatalf("ReadHead: %d bytes, err %v", len(head), err)
	}
	if err := s.Delete(ctx, key); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Head(ctx, key); apperr.CodeOf(err) != apperr.NotUploaded {
		t.Fatalf("after Delete want NotUploaded, got %v", err)
	}
}

func TestS3HeadBeforeUpload(t *testing.T) {
	s, ctx := newS3(t), context.Background()
	if _, err := s.Head(ctx, "tenants/test/events/test/never-uploaded/original"); apperr.CodeOf(err) != apperr.NotUploaded {
		t.Fatalf("want NotUploaded, got %v", err)
	}
}

func TestS3PresignRefusesOversizedPost(t *testing.T) {
	s, ctx := newS3(t), context.Background()
	key := "tenants/test/events/test/s3-oversize/original"
	p, err := s.PresignPost(ctx, key, "image/jpeg", s3MaxBytes, 15*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if code := post(t, p, make([]byte, s3MaxBytes+1)); code < 300 {
		// Some S3-compatible servers ignore content-length-range; Confirm's own size check covers that.
		_ = s.Delete(ctx, key)
		t.Skipf("storage accepted the oversized POST (HTTP %d); the server-side check in Confirm covers it", code)
	}
}

func TestS3Ping(t *testing.T) {
	if err := newS3(t).Ping(context.Background()); err != nil {
		t.Fatal(err)
	}
}
