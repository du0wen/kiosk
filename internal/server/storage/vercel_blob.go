package storage

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type VercelBlobStore struct {
	token    string
	endpoint string
	client   *http.Client
}

func NewVercelBlobStore(token, endpoint string) (*VercelBlobStore, error) {
	if strings.TrimSpace(token) == "" {
		return nil, errors.New("vercel_blob token is required")
	}
	if strings.TrimSpace(endpoint) == "" {
		endpoint = "https://blob.vercel-storage.com"
	}
	return &VercelBlobStore{
		token:    strings.TrimSpace(token),
		endpoint: strings.TrimRight(endpoint, "/"),
		client:   &http.Client{Timeout: 20 * time.Second},
	}, nil
}

func (s *VercelBlobStore) Put(ctx context.Context, key string, data []byte) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, s.endpoint+"/"+strings.TrimLeft(key, "/"), bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+s.token)
	req.Header.Set("Content-Type", "text/html; charset=utf-8")
	req.Header.Set("x-add-random-suffix", "0")
	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	return fmt.Errorf("%w: vercel blob put status %d", ErrUnavailable, resp.StatusCode)
}

func (s *VercelBlobStore) Get(ctx context.Context, key string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.endpoint+"/"+strings.TrimLeft(key, "/"), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+s.token)
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrObjectNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("%w: vercel blob get status %d", ErrUnavailable, resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

func (s *VercelBlobStore) Exists(ctx context.Context, key string) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, s.endpoint+"/"+strings.TrimLeft(key, "/"), nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("Authorization", "Bearer "+s.token)
	resp, err := s.client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return false, nil
	}
	return resp.StatusCode >= 200 && resp.StatusCode < 300, nil
}

func (s *VercelBlobStore) Delete(ctx context.Context, key string) error {
	payload, _ := json.Marshal(map[string]any{"urls": []string{s.endpoint + "/" + strings.TrimLeft(key, "/")}})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.endpoint+"/delete", bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+s.token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	return fmt.Errorf("vercel blob delete status %d", resp.StatusCode)
}

func (s *VercelBlobStore) Ping(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.endpoint+"?limit=1", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+s.token)
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	return fmt.Errorf("vercel blob probe status %d", resp.StatusCode)
}
