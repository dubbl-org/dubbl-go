package dubbl

import (
	"context"
	"fmt"
	"net/http"
)

// TaxPeriodsService handles communication with the tax periods related endpoints.
type TaxPeriodsService struct {
	client *Client
}

// TaxPeriod represents a tax period in the Dubbl system.

// CreateTaxPeriodParams contains parameters for creating a tax period.
type CreateTaxPeriodParams struct {
	Name      string `json:"name"`
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
}

// UpdateTaxPeriodParams contains parameters for updating a tax period.
type UpdateTaxPeriodParams struct {
	Name      *string `json:"name,omitempty"`
	StartDate *string `json:"startDate,omitempty"`
	EndDate   *string `json:"endDate,omitempty"`
}

// List returns a paginated list of tax periods.
func (s *TaxPeriodsService) List(ctx context.Context, params *ListParams) (*ListResponse[TaxPeriod], error) {
	path := "/tax-periods"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[TaxPeriod]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a tax period by ID.
func (s *TaxPeriodsService) Get(ctx context.Context, id string) (*TaxPeriod, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/tax-periods/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		TaxPeriod *TaxPeriod `json:"taxPeriod"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.TaxPeriod, nil
}

// Create creates a new tax period.
func (s *TaxPeriodsService) Create(ctx context.Context, params *CreateTaxPeriodParams) (*TaxPeriod, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/tax-periods", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		TaxPeriod *TaxPeriod `json:"taxPeriod"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.TaxPeriod, nil
}

// Update updates an existing tax period.
func (s *TaxPeriodsService) Update(ctx context.Context, id string, params *UpdateTaxPeriodParams) (*TaxPeriod, error) {
	req, err := s.client.newRequest(ctx, http.MethodPatch, fmt.Sprintf("/tax-periods/%s", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		TaxPeriod *TaxPeriod `json:"taxPeriod"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.TaxPeriod, nil
}

// Delete deletes a tax period by ID.
func (s *TaxPeriodsService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/tax-periods/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}
