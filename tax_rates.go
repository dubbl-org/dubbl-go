package dubbl

import (
	"context"
	"fmt"
	"net/http"
)

// TaxRatesService handles communication with the tax rate related endpoints.
type TaxRatesService struct {
	client *Client
}

// CreateTaxRateParams contains parameters for creating a tax rate.

// UpdateTaxRateParams contains parameters for updating a tax rate.

// List returns a paginated list of tax rates.
func (s *TaxRatesService) List(ctx context.Context, params *ListParams) (*ListResponse[TaxRate], error) {
	p := make(map[string]string)
	if params != nil {
		p = params.toMap()
	}
	path := addQueryParams("/tax-rates", p)

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[TaxRate]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a single tax rate by ID.
func (s *TaxRatesService) Get(ctx context.Context, id string) (*TaxRate, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/tax-rates/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		TaxRate TaxRate `json:"tax_rate"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp.TaxRate, nil
}

// Create creates a new tax rate.
func (s *TaxRatesService) Create(ctx context.Context, params *CreateTaxRateParams) (*TaxRate, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/tax-rates", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		TaxRate TaxRate `json:"tax_rate"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp.TaxRate, nil
}

// Update updates an existing tax rate.
func (s *TaxRatesService) Update(ctx context.Context, id string, params *UpdateTaxRateParams) (*TaxRate, error) {
	req, err := s.client.newRequest(ctx, http.MethodPut, fmt.Sprintf("/tax-rates/%s", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		TaxRate TaxRate `json:"tax_rate"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp.TaxRate, nil
}

// Delete deletes a tax rate by ID.
func (s *TaxRatesService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/tax-rates/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}
