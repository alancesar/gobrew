package usecase_test

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"gobrew/pkg/usecase"
)

type (
	// photos is an in-memory photo storage: the content type of each
	// object, by key.
	photos struct {
		objects map[string]string
	}
)

func newPhotos() *photos {
	return &photos{objects: map[string]string{}}
}

func (p *photos) PresignUpload(_ context.Context, key, contentType string) (usecase.PresignedRequest, error) {
	return usecase.PresignedRequest{
		Method: http.MethodPut,
		URL:    "memory://" + key,
		Header: http.Header{"Content-Type": {contentType}},
	}, nil
}

func (p *photos) PresignDownload(_ context.Context, key string) (usecase.PresignedRequest, error) {
	return usecase.PresignedRequest{Method: http.MethodGet, URL: "memory://" + key}, nil
}

func (p *photos) Stat(_ context.Context, key string) (string, error) {
	contentType, ok := p.objects[key]
	if !ok {
		return "", fmt.Errorf("object %s: %w", key, usecase.ErrNotFound)
	}

	return contentType, nil
}

func (p *photos) Delete(_ context.Context, keys ...string) error {
	for _, k := range keys {
		delete(p.objects, k)
	}

	return nil
}

func (p *photos) DeletePrefix(_ context.Context, prefix string) error {
	for k := range p.objects {
		if strings.HasPrefix(k, prefix) {
			delete(p.objects, k)
		}
	}

	return nil
}

// upload sends the file of the presigned upload, as the app does.
func (p *photos) upload(u usecase.PhotoUpload) {
	p.objects[strings.TrimPrefix(u.URL, "memory://")] = u.Header.Get("Content-Type")
}
