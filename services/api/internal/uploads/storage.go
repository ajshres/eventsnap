package uploads

import (
	"context"
	"time"
)

// Storage is the object-storage port. Adapters: S3 (Garage locally, S3 in AWS) and FakeStorage for tests.
type Storage interface {
	// PresignPost returns a presigned POST for key, limited to [1, maxBytes] bytes and the exact contentType.
	PresignPost(ctx context.Context, key, contentType string, maxBytes int64, ttl time.Duration) (Presigned, error)
	// Head returns the stored object's size and type, or an apperr.NotUploaded error when it is missing.
	Head(ctx context.Context, key string) (Object, error)
	// ReadHead returns up to the first n bytes of the object.
	ReadHead(ctx context.Context, key string, n int) ([]byte, error)
	Delete(ctx context.Context, key string) error
	// Ping reports whether storage is reachable.
	Ping(ctx context.Context) error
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
