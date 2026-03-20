package dubbl

import (
	"context"
	"fmt"
	"net/http"
)

// WebhooksService handles communication with the webhooks related endpoints.
type WebhooksService struct {
	client *Client
}

// CreateWebhookParams contains parameters for creating a webhook.
type CreateWebhookParams struct {
	URL    string   `json:"url"`
	Events []string `json:"events"`
	Secret *string  `json:"secret,omitempty"`
}

// UpdateWebhookParams contains parameters for updating a webhook.
type UpdateWebhookParams struct {
	URL      *string  `json:"url,omitempty"`
	Events   []string `json:"events,omitempty"`
	Secret   *string  `json:"secret,omitempty"`
	IsActive *bool    `json:"isActive,omitempty"`
}

// List returns a paginated list of webhooks.
func (s *WebhooksService) List(ctx context.Context, params *ListParams) (*ListResponse[Webhook], error) {
	path := "/webhooks"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[Webhook]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a webhook by ID.
func (s *WebhooksService) Get(ctx context.Context, id string) (*Webhook, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/webhooks/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Webhook *Webhook `json:"webhook"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Webhook, nil
}

// Create creates a new webhook.
func (s *WebhooksService) Create(ctx context.Context, params *CreateWebhookParams) (*Webhook, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/webhooks", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Webhook *Webhook `json:"webhook"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Webhook, nil
}

// Update updates an existing webhook.
func (s *WebhooksService) Update(ctx context.Context, id string, params *UpdateWebhookParams) (*Webhook, error) {
	req, err := s.client.newRequest(ctx, http.MethodPatch, fmt.Sprintf("/webhooks/%s", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Webhook *Webhook `json:"webhook"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Webhook, nil
}

// Delete deletes a webhook by ID.
func (s *WebhooksService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/webhooks/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}

// ListDeliveries returns a paginated list of delivery attempts for a webhook.
func (s *WebhooksService) ListDeliveries(ctx context.Context, webhookID string, params *ListParams) (*ListResponse[WebhookDelivery], error) {
	path := fmt.Sprintf("/webhooks/%s/deliveries", webhookID)
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[WebhookDelivery]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
