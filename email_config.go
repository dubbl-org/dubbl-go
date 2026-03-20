package dubbl

import (
	"context"
	"encoding/json"
	"net/http"
)

// EmailConfigService handles communication with the email configuration related endpoints.
type EmailConfigService struct {
	client *Client
}

// Get retrieves the email configuration.
func (s *EmailConfigService) Get(ctx context.Context) (json.RawMessage, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, "/email-config", nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// Update updates the email configuration.
func (s *EmailConfigService) Update(ctx context.Context, params json.RawMessage) (json.RawMessage, error) {
	req, err := s.client.newRequest(ctx, http.MethodPatch, "/email-config", params)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}
