package uploads_test

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"eventsnap/api/internal/uploads"
)

func TestFakePresignGetInlineAndAttachment(t *testing.T) {
	var s uploads.Storage = uploads.NewFakeStorage()
	ctx := context.Background()
	key := "tenants/t1/events/e1/u1/original"

	inline, err := s.PresignGet(ctx, key, 10*time.Minute, "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(inline, key) || !strings.Contains(inline, "expires") {
		t.Errorf("URL should carry key and expiry, got %q", inline)
	}
	if strings.Contains(inline, "attachment") {
		t.Errorf("empty downloadName means inline, got %q", inline)
	}

	dl, err := s.PresignGet(ctx, key, 10*time.Minute, "party.jpg")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(dl, "attachment") || !strings.Contains(dl, "party.jpg") {
		t.Errorf("want attachment marker with file name, got %q", dl)
	}
}

func TestS3PresignGetServesObject(t *testing.T) {
	s, ctx := newS3(t), context.Background()
	key := "tenants/test/events/test/s3-presign-get/original"
	p, err := s.PresignPost(ctx, key, "image/jpeg", s3MaxBytes, 15*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	body := []byte("hello-bytes-1234")
	if code := post(t, p, body); code >= 300 {
		t.Fatalf("upload refused: HTTP %d", code)
	}
	defer s.Delete(ctx, key)

	endpoint, _ := url.Parse(os.Getenv("UPLOADS_TEST_S3_ENDPOINT"))

	u, err := s.PresignGet(ctx, key, time.Minute, "")
	if err != nil {
		t.Fatal(err)
	}
	if pu, _ := url.Parse(u); pu == nil || pu.Host != endpoint.Host {
		t.Errorf("URL host should be the public endpoint %q, got %q", endpoint.Host, u)
	}
	resp, err := http.Get(u)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || string(got) != string(body) {
		t.Fatalf("HTTP %d, body %q", resp.StatusCode, got)
	}

	u, err = s.PresignGet(ctx, key, time.Minute, "party.jpg")
	if err != nil {
		t.Fatal(err)
	}
	resp, err = http.Get(u)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if cd := resp.Header.Get("Content-Disposition"); cd != `attachment; filename="party.jpg"` {
		t.Errorf("Content-Disposition = %q", cd)
	}
}

func TestS3PresignGetExpires(t *testing.T) {
	if testing.Short() {
		t.Skip("waits for expiry")
	}
	s, ctx := newS3(t), context.Background()
	key := "tenants/test/events/test/s3-presign-get-expiry/original"
	p, err := s.PresignPost(ctx, key, "image/jpeg", s3MaxBytes, 15*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if code := post(t, p, []byte("x")); code >= 300 {
		t.Fatalf("upload refused: HTTP %d", code)
	}
	defer s.Delete(ctx, key)
	u, err := s.PresignGet(ctx, key, time.Second, "")
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(2500 * time.Millisecond)
	resp, err := http.Get(u)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode < 400 {
		t.Errorf("expired URL should be refused, got HTTP %d", resp.StatusCode)
	}
}

func TestFakePresignGetSanitisesDownloadName(t *testing.T) {
	var s uploads.Storage = uploads.NewFakeStorage()
	u, err := s.PresignGet(context.Background(), "tenants/t1/events/e1/u1/original", time.Minute, "a\"b\r\nc/d.jpg")
	if err != nil {
		t.Fatal(err)
	}
	dec, err := url.QueryUnescape(u)
	if err != nil {
		t.Fatalf("URL not decodable: %v", err)
	}
	if !strings.Contains(dec, "attachment") {
		t.Fatalf("want attachment marker, got %q", u)
	}
	i := strings.Index(dec, "filename")
	if i < 0 {
		t.Fatalf("want a filename in %q", u)
	}
	// Whatever follows "filename" may be wrapped in one pair of quotes, but the name itself must be clean.
	name := strings.TrimPrefix(dec[i+len("filename"):], "=")
	name = strings.Trim(strings.TrimPrefix(name, "*"), `"`)
	if strings.ContainsAny(name, "\"\r\n/") {
		t.Errorf("file name %q must not contain quote, CR, LF or slash", name)
	}
}
