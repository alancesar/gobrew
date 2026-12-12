package objectstore_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"strconv"
	"testing"
	"time"

	"gobrew/internal/objectstore"
	"gobrew/pkg/usecase"
)

func TestStore(t *testing.T) {
	t.Parallel()

	s := open(t)
	ctx := t.Context()
	prefix := "test/" + strconv.FormatInt(time.Now().UnixNano(), 10) + "/"
	key := prefix + "blow-off.jpg"
	photo := []byte("\xff\xd8\xff not really a jpeg")

	if _, err := s.Stat(ctx, key); !errors.Is(err, usecase.ErrNotFound) {
		t.Fatalf("Stat(before upload) error = %v, want ErrNotFound", err)
	}

	put, err := s.PresignUpload(ctx, key, "image/jpeg")
	if err != nil {
		t.Fatalf("PresignUpload() error = %v", err)
	}

	if put.Method != http.MethodPut || put.Header.Get("Content-Type") != "image/jpeg" {
		t.Errorf("PresignUpload() = %s with %v, want PUT with Content-Type image/jpeg", put.Method, put.Header)
	}

	send(t, put, photo)

	contentType, err := s.Stat(ctx, key)
	if err != nil || contentType != "image/jpeg" {
		t.Fatalf("Stat() = %q, %v, want image/jpeg", contentType, err)
	}

	get, err := s.PresignDownload(ctx, key)
	if err != nil {
		t.Fatalf("PresignDownload() error = %v", err)
	}

	if got := send(t, get, nil); !bytes.Equal(got, photo) {
		t.Errorf("download = %q, want %q", got, photo)
	}

	other := prefix + "other.png"
	send(t, presignUpload(t, s, other, "image/png"), photo)

	if err := s.Delete(ctx, other, prefix+"missing.png"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	if _, err := s.Stat(ctx, other); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("Stat(deleted) error = %v, want ErrNotFound", err)
	}

	if err := s.DeletePrefix(ctx, prefix); err != nil {
		t.Fatalf("DeletePrefix() error = %v", err)
	}

	if _, err := s.Stat(ctx, key); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("Stat(after DeletePrefix) error = %v, want ErrNotFound", err)
	}
}

func TestStore_UploadOtherType(t *testing.T) {
	t.Parallel()

	s := open(t)
	key := "test/" + strconv.FormatInt(time.Now().UnixNano(), 10) + "/photo.jpg"
	put := presignUpload(t, s, key, "image/jpeg")
	put.Header.Set("Content-Type", "text/html")

	req, err := http.NewRequestWithContext(t.Context(), put.Method, put.URL, bytes.NewReader([]byte("<p>")))
	if err != nil {
		t.Fatalf("NewRequest() error = %v", err)
	}

	req.Header = put.Header

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("PUT error = %v", err)
	}

	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusOK {
		t.Error("PUT with another Content-Type succeeded, want the signature to fail")
	}
}

// open connects to the storage at S3_ENDPOINT, or skips the test when it is
// unset.
func open(t *testing.T) *objectstore.Store {
	t.Helper()

	endpoint := os.Getenv("S3_ENDPOINT")
	if endpoint == "" {
		t.Skip("S3_ENDPOINT not set")
	}

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	s, err := objectstore.Open(ctx, objectstore.Config{
		Endpoint:  endpoint,
		AccessKey: os.Getenv("S3_ACCESS_KEY"),
		SecretKey: os.Getenv("S3_SECRET_KEY"),
		Bucket:    os.Getenv("S3_BUCKET"),
	})
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}

	return s
}

func presignUpload(t *testing.T, s *objectstore.Store, key, contentType string) usecase.PresignedRequest {
	t.Helper()

	req, err := s.PresignUpload(t.Context(), key, contentType)
	if err != nil {
		t.Fatalf("PresignUpload(%s) error = %v", key, err)
	}

	return req
}

// send sends the presigned request with the body, as the app does, and
// returns the body of the response.
func send(t *testing.T, r usecase.PresignedRequest, body []byte) []byte {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), r.Method, r.URL, bytes.NewReader(body))
	if err != nil {
		t.Fatalf("NewRequest() error = %v", err)
	}

	req.Header = r.Header.Clone()

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s error = %v", r.Method, r.URL, err)
	}

	defer func() { _ = resp.Body.Close() }()

	got, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response error = %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("%s returned %s: %s", r.Method, resp.Status, got)
	}

	return got
}
