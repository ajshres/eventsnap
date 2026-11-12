package uploads

import (
	"context"
	"io"
	"strings"
	"time"
	"unicode"
)

// Storage is the object-storage port. Adapters: S3 (Garage locally, S3 in AWS) and FakeStorage for tests.
type Storage interface {
	// PresignPost returns a presigned POST for key, limited to [1, maxBytes] bytes and the exact contentType.
	PresignPost(ctx context.Context, key, contentType string, maxBytes int64, ttl time.Duration) (Presigned, error)
	// Head returns the stored object's size and type, or an apperr.NotUploaded error when it is missing.
	Head(ctx context.Context, key string) (Object, error)
	// ReadHead returns up to the first n bytes of the object.
	ReadHead(ctx context.Context, key string, n int) ([]byte, error)
	// Open streams the object's bytes. The caller must Close the reader. A missing key returns an apperr.NotUploaded error.
	Open(ctx context.Context, key string) (io.ReadCloser, error)
	// Upload stores everything r yields under key with contentType, overwriting any object there. It reads r until EOF
	// and does not need its size up front.
	Upload(ctx context.Context, key string, r io.Reader, contentType string) error
	// PresignGet returns a presigned GET URL for key, valid for ttl. An empty downloadName serves the object inline;
	// otherwise the browser is told to save it as downloadName (cleaned by cleanDownloadName). Never log the URL (SEC-5).
	PresignGet(ctx context.Context, key string, ttl time.Duration, downloadName string) (string, error)
	Delete(ctx context.Context, key string) error
	// Ping reports whether storage is reachable.
	Ping(ctx context.Context) error
}

// cleanDownloadName makes a user-supplied file name safe for a Content-Disposition header: it drops quotes,
// backslashes, slashes and control characters (CR and LF included), and falls back to "download" when nothing is left.
func cleanDownloadName(name string) string {
	clean := strings.Map(func(r rune) rune {
		if r == '"' || r == '\\' || r == '/' || unicode.IsControl(r) {
			return -1
		}
		return r
	}, name)
	if clean == "" {
		return "download"
	}
	return clean
}

// attachmentDisposition returns the Content-Disposition value that makes a browser save the file as name.
// ASCII names get a plain filename. Other names also get an RFC 5987 filename* (UTF-8, percent-encoded), with
// an ASCII fallback in filename for older clients, so the browser saves the real name.
func attachmentDisposition(name string) string {
	clean := cleanDownloadName(name)
	if isASCII(clean) {
		return `attachment; filename="` + clean + `"`
	}
	return `attachment; filename="` + asciiFallback(clean) + `"; filename*=UTF-8''` + rfc5987Encode(clean)
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] > 127 {
			return false
		}
	}
	return true
}

// asciiFallback replaces each non-ASCII rune with '_'. The input is already cleaned, so it is never empty.
func asciiFallback(s string) string {
	return strings.Map(func(r rune) rune {
		if r > 127 {
			return '_'
		}
		return r
	}, s)
}

// rfc5987Encode percent-encodes every byte of s except the RFC 5987 attr-char set.
func rfc5987Encode(s string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || strings.IndexByte("!#$&+-.^_`|~", c) >= 0 {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hex[c>>4])
		b.WriteByte(hex[c&0x0F])
	}
	return b.String()
}

// Presigned is everything a browser needs to POST a file straight to storage.
// Never log it: the URL and fields carry credentials (SEC-5).
type Presigned struct {
	URL       string
	Fields    map[string]string
	ExpiresAt time.Time
}

// Object describes a stored object.
type Object struct {
	Size        int64
	ContentType string
}
