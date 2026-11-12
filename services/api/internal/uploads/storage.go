package uploads

import (
	"context"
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
func attachmentDisposition(name string) string {
	return `attachment; filename="` + cleanDownloadName(name) + `"`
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
