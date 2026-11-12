package uploads

import (
	"context"
	"net/url"
	"strconv"
	"sync"
	"time"

	"eventsnap/api/internal/apperr"
)

// PresignCall records one PresignPost request made to FakeStorage.
type PresignCall struct {
	Key         string
	ContentType string
	MaxBytes    int64
}

type fakeObject struct {
	data        []byte
	contentType string
}

// FakeStorage is an in-memory Storage for module and HTTP tests.
type FakeStorage struct {
	mu      sync.Mutex
	presign []PresignCall
	objects map[string]fakeObject
}

// NewFakeStorage returns an empty FakeStorage.
func NewFakeStorage() *FakeStorage { return &FakeStorage{objects: map[string]fakeObject{}} }

// Presigns returns the presign requests made so far, oldest first.
func (f *FakeStorage) Presigns() []PresignCall {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]PresignCall(nil), f.presign...)
}

// Put stores an object, simulating the browser's upload.
func (f *FakeStorage) Put(key string, data []byte, contentType string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.objects[key] = fakeObject{data: append([]byte(nil), data...), contentType: contentType}
}

func (f *FakeStorage) PresignPost(_ context.Context, key, contentType string, maxBytes int64, ttl time.Duration) (Presigned, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.presign = append(f.presign, PresignCall{Key: key, ContentType: contentType, MaxBytes: maxBytes})
	return Presigned{
		URL:       "http://fake-storage.test/upload",
		Fields:    map[string]string{"key": key, "Content-Type": contentType},
		ExpiresAt: time.Now().Add(ttl),
	}, nil
}

// PresignGet returns a deterministic URL for key. It does not check that the object exists.
func (f *FakeStorage) PresignGet(_ context.Context, key string, ttl time.Duration, downloadName string) (string, error) {
	q := url.Values{}
	q.Set("expires", strconv.FormatInt(int64(ttl/time.Second), 10))
	if downloadName != "" {
		q.Set("response-content-disposition", attachmentDisposition(downloadName))
	}
	u := url.URL{Scheme: "http", Host: "fake-storage.test", Path: "/" + key, RawQuery: q.Encode()}
	return u.String(), nil
}

func (f *FakeStorage) Head(_ context.Context, key string) (Object, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	o, ok := f.objects[key]
	if !ok {
		return Object{}, apperr.New(apperr.NotUploaded, "file not uploaded")
	}
	return Object{Size: int64(len(o.data)), ContentType: o.contentType}, nil
}

func (f *FakeStorage) ReadHead(_ context.Context, key string, n int) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	o, ok := f.objects[key]
	if !ok {
		return nil, apperr.New(apperr.NotUploaded, "file not uploaded")
	}
	if n > len(o.data) {
		n = len(o.data)
	}
	if n < 0 {
		n = 0
	}
	return append([]byte(nil), o.data[:n]...), nil
}

func (f *FakeStorage) Delete(_ context.Context, key string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.objects, key)
	return nil
}

func (f *FakeStorage) Ping(context.Context) error { return nil }
