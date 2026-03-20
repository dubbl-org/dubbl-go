package dubbl

import (
	"context"
	"encoding/json"
	"net/http"
)

// IntegrationsService handles communication with the integrations related endpoints.
type IntegrationsService struct {
	client *Client
}

// StripeConnect initiates the Stripe connection flow.
func (s *IntegrationsService) StripeConnect(ctx context.Context) (json.RawMessage, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/integrations/stripe/connect", nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// StripeDisconnect disconnects the Stripe integration.
func (s *IntegrationsService) StripeDisconnect(ctx context.Context) error {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/integrations/stripe/disconnect", nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}

// StripeImport imports data from Stripe.
func (s *IntegrationsService) StripeImport(ctx context.Context) (json.RawMessage, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/integrations/stripe/import", nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// StripeSync syncs data with Stripe.
func (s *IntegrationsService) StripeSync(ctx context.Context) (json.RawMessage, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/integrations/stripe/sync", nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// StripeReconcile reconciles Stripe transactions.
func (s *IntegrationsService) StripeReconcile(ctx context.Context) (json.RawMessage, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/integrations/stripe/reconcile", nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// StripeSettings retrieves the Stripe integration settings.
func (s *IntegrationsService) StripeSettings(ctx context.Context) (json.RawMessage, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, "/integrations/stripe/settings", nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// UpdateStripeSettings updates the Stripe integration settings.
func (s *IntegrationsService) UpdateStripeSettings(ctx context.Context, params json.RawMessage) (json.RawMessage, error) {
	req, err := s.client.newRequest(ctx, http.MethodPatch, "/integrations/stripe/settings", params)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// StripeStatus retrieves the Stripe integration status.
func (s *IntegrationsService) StripeStatus(ctx context.Context) (json.RawMessage, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, "/integrations/stripe/status", nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}
