package dubbl

import (
	"context"
	"fmt"
	"net/http"
)

// APIKeysService handles communication with the API keys related endpoints.
type APIKeysService struct {
	client *Client
}

// APIKey represents an API key in the Dubbl system.

// APIKeyWithSecret embeds APIKey and includes the raw key, shown only at creation time.
type APIKeyWithSecret struct {
	APIKey
	Key string `json:"key"`
}

// CreateAPIKeyParams contains parameters for creating an API key.
type CreateAPIKeyParams struct {
	Name      string  `json:"name"`
	ExpiresAt *string `json:"expiresAt,omitempty"`
}

// List returns a paginated list of API keys.
func (s *APIKeysService) List(ctx context.Context, params *ListParams) (*ListResponse[APIKey], error) {
	path := "/api-keys"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[APIKey]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Create creates a new API key. The raw key is only returned in this response.
func (s *APIKeysService) Create(ctx context.Context, params *CreateAPIKeyParams) (*APIKeyWithSecret, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/api-keys", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		APIKey *APIKeyWithSecret `json:"apiKey"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.APIKey, nil
}

// Delete deletes an API key by ID.
func (s *APIKeysService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/api-keys/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}
