package uploads_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"io"
	"testing"

	"eventsnap/api/internal/apperr"
	"eventsnap/api/internal/uploads"
)

// onlyReader hides every method but Read, so the reader is not seekable and has no known size.
type onlyReader struct{ r io.Reader }

func (o onlyReader) Read(p []byte) (int, error) { return o.r.Read(p) }

func readAll(t *testing.T, s uploads.Storage, key string) []byte {
	t.Helper()
	rc, err := s.Open(context.Background(), key)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer rc.Close()
	got, err := io.ReadAll(rc)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	return got
}

func TestFakeUploadThenOpenReturnsSameBytes(t *testing.T) {
	var s uploads.Storage = uploads.NewFakeStorage()
	ctx := context.Background()
	want := []byte("zip bytes \x00\x01\x02 streamed")
	if err := s.Upload(ctx, "tenants/t1/events/e1/zips/j1.zip", onlyReader{bytes.NewReader(want)}, "application/zip"); err != nil {
		t.Fatal(err)
	}
	if got := readAll(t, s, "tenants/t1/events/e1/zips/j1.zip"); !bytes.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	obj, err := s.Head(ctx, "tenants/t1/events/e1/zips/j1.zip")
	if err != nil || obj.ContentType != "application/zip" || obj.Size != int64(len(want)) {
		t.Fatalf("Head = %+v, %v", obj, err)
	}
}

func TestFakeOpenMissingKeyIsNotUploaded(t *testing.T) {
	var s uploads.Storage = uploads.NewFakeStorage()
	if _, err := s.Open(context.Background(), "tenants/t1/events/e1/missing"); apperr.CodeOf(err) != apperr.NotUploaded {
		t.Fatalf("want NotUploaded, got %v", err)
	}
}

func TestFakeUploadOverwritesExistingKey(t *testing.T) {
	var s uploads.Storage = uploads.NewFakeStorage()
	ctx := context.Background()
	key := "tenants/t1/events/e1/zips/j1.zip"
	if err := s.Upload(ctx, key, bytes.NewReader([]byte("first, longer body")), "application/zip"); err != nil {
		t.Fatal(err)
	}
	if err := s.Upload(ctx, key, bytes.NewReader([]byte("second")), "application/zip"); err != nil {
		t.Fatal(err)
	}
	if got := readAll(t, s, key); string(got) != "second" {
		t.Fatalf("got %q, want %q", got, "second")
	}
}

func TestFakeUploadReadsUntilEOF(t *testing.T) {
	var s uploads.Storage = uploads.NewFakeStorage()
	want := bytes.Repeat([]byte("abcdefghij"), 100000) // 1 MB, many Read calls
	// iotest-style one-byte-at-a-time chunks would be slow; 7-byte chunks still force many reads.
	r := &chunkReader{data: want, n: 4093}
	if err := s.Upload(context.Background(), "k", r, "application/octet-stream"); err != nil {
		t.Fatal(err)
	}
	if !r.sawEOF {
		t.Fatal("Upload returned before its reader reached EOF")
	}
	if got := readAll(t, s, "k"); !bytes.Equal(got, want) {
		t.Fatalf("stored %d bytes, want %d", len(got), len(want))
	}
}

type chunkReader struct {
	data   []byte
	n      int
	sawEOF bool
}

func (c *chunkReader) Read(p []byte) (int, error) {
	if len(c.data) == 0 {
		c.sawEOF = true
		return 0, io.EOF
	}
	n := min(c.n, len(p), len(c.data))
	copy(p, c.data[:n])
	c.data = c.data[n:]
	return n, nil
}

func TestS3UploadStreamOfUnknownSizeThenOpen(t *testing.T) {
	s, ctx := newS3(t), context.Background()
	key := "tenants/test/events/test/s3-put-stream/archive.zip"
	t.Cleanup(func() { _ = s.Delete(ctx, key) })

	const total = 12 << 20
	pr, pw := io.Pipe()
	wantSum := sha256.New()
	go func() {
		chunk := make([]byte, 64<<10)
		for i := range chunk {
			chunk[i] = byte(i * 7)
		}
		for written := 0; written < total; written += len(chunk) {
			wantSum.Write(chunk)
			if _, err := pw.Write(chunk); err != nil {
				return
			}
		}
		pw.Close()
	}()
	if err := s.Upload(ctx, key, pr, "application/zip"); err != nil {
		t.Fatal(err)
	}

	obj, err := s.Head(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	if obj.ContentType != "application/zip" || obj.Size != total {
		t.Fatalf("Head = %+v, want application/zip and %d bytes", obj, total)
	}
	rc, err := s.Open(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	defer rc.Close()
	gotSum := sha256.New()
	if n, err := io.Copy(gotSum, rc); err != nil || n != total {
		t.Fatalf("read %d bytes, err %v", n, err)
	}
	if !bytes.Equal(gotSum.Sum(nil), wantSum.Sum(nil)) {
		t.Fatal("hash of opened object differs from the streamed bytes")
	}
}
