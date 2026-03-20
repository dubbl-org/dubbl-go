package dubbl

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// BackupsService handles communication with the backups related endpoints.
type BackupsService struct {
	client *Client
}

// List returns a list of backups.
func (s *BackupsService) List(ctx context.Context) (json.RawMessage, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, "/backups", nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// Create creates a new backup.
func (s *BackupsService) Create(ctx context.Context) (json.RawMessage, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/backups", nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// Restore restores a backup by ID.
func (s *BackupsService) Restore(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/backups/%s/restore", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}

// Download downloads a backup by ID and returns the raw bytes.
func (s *BackupsService) Download(ctx context.Context, id string) ([]byte, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/backups/%s/download", id), nil)
	if err != nil {
		return nil, err
	}
	return s.client.doRaw(req)
}
