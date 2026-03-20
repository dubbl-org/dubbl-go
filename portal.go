package dubbl

import (
	"context"
	"encoding/json"
	"net/http"
)

// PortalService handles communication with the portal related endpoints.
type PortalService struct {
	client *Client
}

// Get retrieves the portal configuration.
func (s *PortalService) Get(ctx context.Context) (json.RawMessage, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, "/portal", nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// Update updates the portal configuration.
func (s *PortalService) Update(ctx context.Context, params json.RawMessage) (json.RawMessage, error) {
	req, err := s.client.newRequest(ctx, http.MethodPatch, "/portal", params)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}
