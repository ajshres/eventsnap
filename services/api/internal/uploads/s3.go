package uploads

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awshttp "github.com/aws/aws-sdk-go-v2/aws/transport/http"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"

	"eventsnap/api/internal/apperr"
)

// Config is what the S3 adapter needs from the environment.
type Config struct {
	Bucket           string
	Region           string
	AccessKey        string
	SecretKey        string
	InternalEndpoint string // how the API reaches S3 (inside Docker: http://garage:3900)
	PublicEndpoint   string // how the browser reaches S3; presigned URLs carry this host
}

type s3Storage struct {
	cfg       Config
	internal  *s3.Client
	presigner *s3.PresignClient
	now       func() time.Time
}

// NewS3Storage builds the S3 adapter. It does not contact storage; use Ping for that.
func NewS3Storage(cfg Config) Storage {
	return &s3Storage{
		cfg:       cfg,
		internal:  newS3Client(cfg, cfg.InternalEndpoint),
		presigner: s3.NewPresignClient(newS3Client(cfg, cfg.PublicEndpoint)),
		now:       time.Now,
	}
}

func newS3Client(cfg Config, endpoint string) *s3.Client {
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

func (s *s3Storage) PresignPost(ctx context.Context, key, contentType string, maxBytes int64, ttl time.Duration) (Presigned, error) {
	issued := s.now()
	req, err := s.presigner.PresignPostObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.cfg.Bucket),
		Key:         aws.String(key),
		ContentType: aws.String(contentType),
	}, func(o *s3.PresignPostOptions) {
		o.Expires = ttl
		o.Conditions = []interface{}{
			[]interface{}{"content-length-range", 1, maxBytes},
			map[string]string{"Content-Type": contentType},
		}
	})
	if err != nil {
		return Presigned{}, fmt.Errorf("uploads: presign: %w", err)
	}
	// The SDK adds the Content-Type condition to the policy but not the field itself. S3 (AWS and Garage) refuses a
	// POST that lacks a field named in the policy, so the client must send it.
	fields := make(map[string]string, len(req.Values)+1)
	for k, v := range req.Values {
		fields[k] = v
	}
	fields["Content-Type"] = contentType
	return Presigned{URL: req.URL, Fields: fields, ExpiresAt: issued.Add(ttl)}, nil
}

// PresignGet presigns a GetObject against the public endpoint, the same host PresignPost uses.
func (s *s3Storage) PresignGet(ctx context.Context, key string, ttl time.Duration, downloadName string) (string, error) {
	in := &s3.GetObjectInput{Bucket: aws.String(s.cfg.Bucket), Key: aws.String(key)}
	if downloadName != "" {
		in.ResponseContentDisposition = aws.String(attachmentDisposition(downloadName))
	}
	req, err := s.presigner.PresignGetObject(ctx, in, func(o *s3.PresignOptions) { o.Expires = ttl })
	if err != nil {
		return "", fmt.Errorf("uploads: presign get: %w", err)
	}
	return req.URL, nil
}

func (s *s3Storage) Head(ctx context.Context, key string) (Object, error) {
	out, err := s.internal.HeadObject(ctx, &s3.HeadObjectInput{Bucket: aws.String(s.cfg.Bucket), Key: aws.String(key)})
	if err != nil {
		if isNotFound(err) {
			return Object{}, apperr.New(apperr.NotUploaded, "file not uploaded")
		}
		return Object{}, fmt.Errorf("uploads: head: %w", err)
	}
	return Object{Size: aws.ToInt64(out.ContentLength), ContentType: aws.ToString(out.ContentType)}, nil
}

func (s *s3Storage) ReadHead(ctx context.Context, key string, n int) ([]byte, error) {
	if n <= 0 {
		return nil, nil
	}
	out, err := s.internal.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.cfg.Bucket),
		Key:    aws.String(key),
		Range:  aws.String(fmt.Sprintf("bytes=0-%d", n-1)),
	})
	if err != nil {
		if isNotFound(err) {
			return nil, apperr.New(apperr.NotUploaded, "file not uploaded")
		}
		return nil, fmt.Errorf("uploads: read head: %w", err)
	}
	defer out.Body.Close()
	return io.ReadAll(io.LimitReader(out.Body, int64(n)))
}

// Open streams the object body. The caller must Close it.
func (s *s3Storage) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	out, err := s.internal.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(s.cfg.Bucket), Key: aws.String(key)})
	if err != nil {
		if isNotFound(err) {
			return nil, apperr.New(apperr.NotUploaded, "file not uploaded")
		}
		return nil, fmt.Errorf("uploads: open: %w", err)
	}
	return out.Body, nil
}

// Upload streams r to the object through the multipart upload manager, so large objects never sit in memory.
func (s *s3Storage) Upload(ctx context.Context, key string, r io.Reader, contentType string) error {
	uploader := manager.NewUploader(s.internal)
	if _, err := uploader.Upload(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.cfg.Bucket),
		Key:         aws.String(key),
		Body:        r,
		ContentType: aws.String(contentType),
	}); err != nil {
		return fmt.Errorf("uploads: upload: %w", err)
	}
	return nil
}

func (s *s3Storage) Delete(ctx context.Context, key string) error {
	if _, err := s.internal.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String(s.cfg.Bucket), Key: aws.String(key)}); err != nil {
		return fmt.Errorf("uploads: delete: %w", err)
	}
	return nil
}

func (s *s3Storage) Ping(ctx context.Context) error {
	_, err := s.internal.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: aws.String(s.cfg.Bucket)})
	return err
}

func isNotFound(err error) bool {
	var nf *types.NotFound
	if errors.As(err, &nf) {
		return true
	}
	var nk *types.NoSuchKey
	if errors.As(err, &nk) {
		return true
	}
	var re *awshttp.ResponseError
	return errors.As(err, &re) && re.HTTPStatusCode() == 404
}
