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

	u, err = s.PresignGet(ctx, key, time.Minute, "नमस्ते-u1.jpg")
	if err != nil {
		t.Fatal(err)
	}
	resp, err = http.Get(u)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if cd := resp.Header.Get("Content-Disposition"); !strings.HasSuffix(cd, "; filename*=UTF-8''%E0%A4%A8%E0%A4%AE%E0%A4%B8%E0%A5%8D%E0%A4%A4%E0%A5%87-u1.jpg") {
		t.Errorf("Content-Disposition = %q, want a filename*=UTF-8'' form", cd)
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

// disposition returns the Content-Disposition value the fake puts in its presigned URL.
func disposition(t *testing.T, name string) string {
	t.Helper()
	var s uploads.Storage = uploads.NewFakeStorage()
	u, err := s.PresignGet(context.Background(), "tenants/t1/events/e1/u1/original", time.Minute, name)
	if err != nil {
		t.Fatal(err)
	}
	pu, err := url.Parse(u)
	if err != nil {
		t.Fatal(err)
	}
	return pu.Query().Get("response-content-disposition")
}

func TestFakePresignGetAsciiNameHasNoExtendedForm(t *testing.T) {
	if got, want := disposition(t, "party.jpg"), `attachment; filename="party.jpg"`; got != want {
		t.Errorf("Content-Disposition = %q, want %q", got, want)
	}
}

func TestFakePresignGetNonAsciiNameAddsRFC5987Form(t *testing.T) {
	cases := []struct{ name, fallbackSuffix, encoded string }{
		{"नमस्ते-u1.jpg", "-u1.jpg", "%E0%A4%A8%E0%A4%AE%E0%A4%B8%E0%A5%8D%E0%A4%A4%E0%A5%87-u1.jpg"},
		{"é a'(b)*%.jpg", "a'(b)*%.jpg", "%C3%A9%20a%27%28b%29%2A%25.jpg"},
	}
	for _, c := range cases {
		got := disposition(t, c.name)
		const pre = `attachment; filename="`
		if !strings.HasPrefix(got, pre) {
			t.Fatalf("%q: Content-Disposition = %q", c.name, got)
		}
		rest := strings.TrimPrefix(got, pre)
		i := strings.Index(rest, `"; filename*=UTF-8''`)
		if i < 0 {
			t.Fatalf("%q: want filename*=UTF-8'' form after the fallback, got %q", c.name, got)
		}
		fallback, ext := rest[:i], strings.TrimPrefix(rest[i:], `"; filename*=UTF-8''`)
		if fallback == "" || !strings.HasSuffix(fallback, c.fallbackSuffix) {
			t.Errorf("%q: fallback %q should be non-empty and end with %q", c.name, fallback, c.fallbackSuffix)
		}
		for _, r := range fallback {
			if r > 127 {
				t.Errorf("%q: fallback %q must be ASCII", c.name, fallback)
				break
			}
		}
		if ext != c.encoded {
			t.Errorf("%q: filename* = %q, want %q", c.name, ext, c.encoded)
		}
	}
}

func TestFakePresignGetSanitisesBothForms(t *testing.T) {
	got := disposition(t, "é\"a\r\nb/c.jpg")
	if strings.ContainsAny(got, "\r\n/") {
		t.Errorf("Content-Disposition %q must not contain CR, LF or slash", got)
	}
	if strings.Count(got, `"`) != 2 {
		t.Errorf("Content-Disposition %q: only the two quotes around the fallback are allowed", got)
	}
	if !strings.Contains(got, "filename*=UTF-8''%C3%A9ab") {
		t.Errorf("Content-Disposition %q: filename* should be the cleaned name, encoded", got)
	}
}
