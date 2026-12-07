// Package objectstore keeps the photos of the incidents in an S3-compatible
// object storage (RustFS in docker-compose.yml) and signs the requests the
// app sends to it.
package objectstore

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"

	"gobrew/pkg/usecase"
)

const (
	// DefaultExpiry is how long a presigned request lasts when
	// [Config.Expiry] is zero.
	DefaultExpiry = 15 * time.Minute
	// DefaultRegion is the region signed when [Config.Region] is empty.
	DefaultRegion = "us-east-1"

	// maxDeleteKeys is the most keys one DeleteObjects request takes.
	maxDeleteKeys = 1000
)

var (
	// notFoundCodes are the error codes of a missing object or bucket.
	notFoundCodes = map[string]bool{"NotFound": true, "NoSuchKey": true, "NoSuchBucket": true}
)

type (
	// Config locates the storage and the bucket.
	Config struct {
		// Endpoint is the URL of the S3 API ("http://localhost:9000"). The
		// presigned requests point to it, so the app must reach it.
		Endpoint  string
		Region    string
		AccessKey string
		SecretKey string
		Bucket    string
		// Expiry is how long a presigned request lasts.
		Expiry time.Duration
	}

	// Store is a bucket of the storage. It implements
	// [usecase.PhotoStorage].
	Store struct {
		client  *s3.Client
		presign *s3.PresignClient
		bucket  string
		expiry  time.Duration
	}
)

// PresignUpload returns a PUT request that stores an object of the content
// type at the key; the app must send its Content-Type header.
func (s *Store) PresignUpload(ctx context.Context, key, contentType string) (usecase.PresignedRequest, error) {
	req, err := s.presign.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(key),
		ContentType: aws.String(contentType),
	}, s3.WithPresignExpires(s.expiry))
	if err != nil {
		return usecase.PresignedRequest{}, fmt.Errorf("presign put %s: %w", key, err)
	}

	return s.request(req.Method, req.URL, req.SignedHeader), nil
}

// PresignDownload returns a GET request that reads the object at the key.
func (s *Store) PresignDownload(ctx context.Context, key string) (usecase.PresignedRequest, error) {
	req, err := s.presign.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	}, s3.WithPresignExpires(s.expiry))
	if err != nil {
		return usecase.PresignedRequest{}, fmt.Errorf("presign get %s: %w", key, err)
	}

	return s.request(req.Method, req.URL, req.SignedHeader), nil
}

// Stat returns the content type of the object at the key, or an error
// wrapping [usecase.ErrNotFound] when there is none.
func (s *Store) Stat(ctx context.Context, key string) (string, error) {
	out, err := s.client.HeadObject(ctx, &s3.HeadObjectInput{Bucket: aws.String(s.bucket), Key: aws.String(key)})
	if err != nil {
		return "", fmt.Errorf("head %s: %w", key, notFound(err))
	}

	return aws.ToString(out.ContentType), nil
}

// Delete removes the objects at the keys; a missing one is not an error.
func (s *Store) Delete(ctx context.Context, keys ...string) error {
	for chunk := range slices.Chunk(keys, maxDeleteKeys) {
		ids := make([]types.ObjectIdentifier, len(chunk))
		for i, k := range chunk {
			ids[i] = types.ObjectIdentifier{Key: aws.String(k)}
		}

		out, err := s.client.DeleteObjects(ctx, &s3.DeleteObjectsInput{
			Bucket: aws.String(s.bucket),
			Delete: &types.Delete{Objects: ids, Quiet: aws.Bool(true)},
		})
		if err != nil {
			return fmt.Errorf("delete objects: %w", err)
		}

		if len(out.Errors) > 0 {
			e := out.Errors[0]

			return fmt.Errorf("delete %s: %s: %s", aws.ToString(e.Key), aws.ToString(e.Code), aws.ToString(e.Message))
		}
	}

	return nil
}

// DeletePrefix removes every object whose key starts with the prefix.
func (s *Store) DeletePrefix(ctx context.Context, prefix string) error {
	pages := s3.NewListObjectsV2Paginator(s.client, &s3.ListObjectsV2Input{
		Bucket: aws.String(s.bucket),
		Prefix: aws.String(prefix),
	})

	var keys []string

	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return fmt.Errorf("list %s: %w", prefix, err)
		}

		for _, obj := range page.Contents {
			keys = append(keys, aws.ToString(obj.Key))
		}
	}

	return s.Delete(ctx, keys...)
}

// ensureBucket creates the bucket when it is missing.
func (s *Store) ensureBucket(ctx context.Context) error {
	_, err := s.client.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: aws.String(s.bucket)})
	if err == nil {
		return nil
	}

	if !errors.Is(notFound(err), usecase.ErrNotFound) {
		return fmt.Errorf("head bucket %s: %w", s.bucket, err)
	}

	if _, err := s.client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String(s.bucket)}); err != nil {
		return fmt.Errorf("create bucket %s: %w", s.bucket, err)
	}

	return nil
}

// request returns the presigned request, expiring from now.
func (s *Store) request(method, url string, header map[string][]string) usecase.PresignedRequest {
	return usecase.PresignedRequest{
		Method:    method,
		URL:       url,
		Header:    header,
		ExpiresAt: time.Now().Add(s.expiry),
	}
}

// Open connects to the storage and creates the bucket when it is missing.
func Open(ctx context.Context, cfg Config) (*Store, error) {
	region := cfg.Region
	if region == "" {
		region = DefaultRegion
	}

	expiry := cfg.Expiry
	if expiry == 0 {
		expiry = DefaultExpiry
	}

	client := s3.New(s3.Options{
		Region:                     region,
		Credentials:                credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, ""),
		BaseEndpoint:               aws.String(cfg.Endpoint),
		UsePathStyle:               true,
		RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired,
		ResponseChecksumValidation: aws.ResponseChecksumValidationWhenRequired,
	})

	s := &Store{client: client, presign: s3.NewPresignClient(client), bucket: cfg.Bucket, expiry: expiry}

	if err := s.ensureBucket(ctx); err != nil {
		return nil, err
	}

	return s, nil
}

// notFound wraps [usecase.ErrNotFound] around the error of a missing object
// or bucket.
func notFound(err error) error {
	var apiErr smithy.APIError
	if errors.As(err, &apiErr) && notFoundCodes[apiErr.ErrorCode()] {
		return fmt.Errorf("%w: %w", usecase.ErrNotFound, err)
	}

	return err
}
