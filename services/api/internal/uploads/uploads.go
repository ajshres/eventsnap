// Package uploads gets a guest's file into object storage.
//
// Callers see two steps: Begin hands out a short-lived presigned POST, and Confirm checks
// that the object really arrived and is within the size limit. Everything else stays inside:
// the key layout (MT-3), the expiry and size policy (SEC-2), the server-side size check (BR-11),
// and the split between the endpoint the API uses and the endpoint the browser uses.
package uploads

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awshttp "github.com/aws/aws-sdk-go-v2/aws/transport/http"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

// ticketTTL is how long a presigned POST stays valid (SEC-2).
const ticketTTL = 15 * time.Minute

// Errors returned by Begin and Confirm. Callers match them with errors.Is.
var (
	// ErrInvalidTarget means a tenant, event or upload ID is empty or contains characters not allowed in a key.
	ErrInvalidTarget = errors.New("uploads: invalid tenant, event or upload id")
	// ErrNotUploaded means Confirm found no object: the browser never finished the POST, or it was removed.
	ErrNotUploaded = errors.New("uploads: object not uploaded")
	// ErrTooLarge means the stored object is over the limit. Confirm deletes it before returning this.
	ErrTooLarge = errors.New("uploads: object exceeds size limit")
)

// Config is what the module needs from the environment.
type Config struct {
	Bucket           string
	Region           string
	AccessKey        string
	SecretKey        string
	InternalEndpoint string // how the API reaches S3 (inside Docker: http://garage:3900)
	PublicEndpoint   string // how the browser reaches S3; presigned URLs carry this host
	MaxBytes         int64
}

// Target says which tenant and event an upload belongs to.
type Target struct {
	TenantID string
	EventID  string
}

// Ticket is everything the browser needs to POST the file straight to storage.
// Send Fields as form fields first, then the file as the last field named "file".
type Ticket struct {
	UploadID  string
	URL       string
	Fields    map[string]string
	MaxBytes  int64
	ExpiresAt time.Time
}

// Upload describes a stored object after Confirm has checked it.
type Upload struct {
	UploadID    string
	Size        int64
	ContentType string
}

// Service is safe for concurrent use.
type Service struct {
	cfg       Config
	internal  *s3.Client
	presigner *s3.PresignClient
	now       func() time.Time
	newID     func() (string, error)
}

// New builds a Service. It does not contact storage; use Ping for that.
func New(cfg Config) *Service {
	return &Service{
		cfg:       cfg,
		internal:  newS3(cfg, cfg.InternalEndpoint),
		presigner: s3.NewPresignClient(newS3(cfg, cfg.PublicEndpoint)),
		now:       time.Now,
		newID:     randomID,
	}
}

func newS3(cfg Config, endpoint string) *s3.Client {
	return s3.New(s3.Options{
		Region:       cfg.Region,
		BaseEndpoint: aws.String(endpoint),
		UsePathStyle: true,
		Credentials:  credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, ""),
		// Some S3-compatible servers reject the newer default checksum trailers, so only send them when required.
		RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired,
		ResponseChecksumValidation: aws.ResponseChecksumValidationWhenRequired,
	})
}

// Begin reserves a new upload for the target and returns a presigned POST valid for 15 minutes.
// An empty contentType is stored as application/octet-stream.
func (s *Service) Begin(ctx context.Context, t Target, contentType string) (Ticket, error) {
	if !validID(t.TenantID) || !validID(t.EventID) {
		return Ticket{}, ErrInvalidTarget
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	id, err := s.newID()
	if err != nil {
		return Ticket{}, fmt.Errorf("uploads: new id: %w", err)
	}
	issued := s.now()
	req, err := s.presigner.PresignPostObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.cfg.Bucket),
		Key:         aws.String(objectKey(t, id)),
		ContentType: aws.String(contentType),
	}, func(o *s3.PresignPostOptions) {
		o.Expires = ticketTTL
		o.Conditions = []interface{}{
			[]interface{}{"content-length-range", 1, s.cfg.MaxBytes},
		}
	})
	if err != nil {
		return Ticket{}, fmt.Errorf("uploads: presign: %w", err)
	}
	return Ticket{
		UploadID:  id,
		URL:       req.URL,
		Fields:    req.Values,
		MaxBytes:  s.cfg.MaxBytes,
		ExpiresAt: issued.Add(ticketTTL),
	}, nil
}

// Confirm checks that the upload is in storage and within the size limit.
// Some S3-compatible servers ignore content-length-range, so this is the check that counts (BR-11):
// an oversized object is deleted and ErrTooLarge is returned.
func (s *Service) Confirm(ctx context.Context, t Target, uploadID string) (Upload, error) {
	if !validID(t.TenantID) || !validID(t.EventID) || !validID(uploadID) {
		return Upload{}, ErrInvalidTarget
	}
	key := objectKey(t, uploadID)
	out, err := s.internal.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(s.cfg.Bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		if isNotFound(err) {
			return Upload{}, ErrNotUploaded
		}
		return Upload{}, fmt.Errorf("uploads: head: %w", err)
	}
	size := aws.ToInt64(out.ContentLength)
	if size > s.cfg.MaxBytes {
		if _, err := s.internal.DeleteObject(ctx, &s3.DeleteObjectInput{
			Bucket: aws.String(s.cfg.Bucket),
			Key:    aws.String(key),
		}); err != nil {
			return Upload{}, fmt.Errorf("uploads: delete oversized object: %w", err)
		}
		return Upload{}, ErrTooLarge
	}
	return Upload{UploadID: uploadID, Size: size, ContentType: aws.ToString(out.ContentType)}, nil
}

// Ping reports whether the bucket is reachable.
func (s *Service) Ping(ctx context.Context) error {
	_, err := s.internal.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: aws.String(s.cfg.Bucket)})
	return err
}

// objectKey is the one place the storage layout is defined (MT-3).
func objectKey(t Target, uploadID string) string {
	return fmt.Sprintf("tenants/%s/events/%s/%s/original", t.TenantID, t.EventID, uploadID)
}

var idPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// validID keeps IDs from escaping their place in the key (no slashes, dots or empty segments).
func validID(id string) bool { return idPattern.MatchString(id) }

func randomID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func isNotFound(err error) bool {
	var nf *types.NotFound
	if errors.As(err, &nf) {
		return true
	}
	var re *awshttp.ResponseError
	return errors.As(err, &re) && re.HTTPStatusCode() == 404
}
