package dubbl

import (
	"context"
	"fmt"
	"net/http"
)

// FiscalYearsService handles communication with the fiscal years related endpoints.
type FiscalYearsService struct {
	client *Client
}

// FiscalYear represents a fiscal year in the Dubbl system.

// CreateFiscalYearParams contains parameters for creating a fiscal year.
type CreateFiscalYearParams struct {
	Name      string `json:"name"`
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
}

// UpdateFiscalYearParams contains parameters for updating a fiscal year.
type UpdateFiscalYearParams struct {
	Name      *string `json:"name,omitempty"`
	StartDate *string `json:"startDate,omitempty"`
	EndDate   *string `json:"endDate,omitempty"`
}

// List returns a paginated list of fiscal years.
func (s *FiscalYearsService) List(ctx context.Context, params *ListParams) (*ListResponse[FiscalYear], error) {
	path := "/fiscal-years"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[FiscalYear]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a fiscal year by ID.
func (s *FiscalYearsService) Get(ctx context.Context, id string) (*FiscalYear, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/fiscal-years/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		FiscalYear *FiscalYear `json:"fiscalYear"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.FiscalYear, nil
}

// Create creates a new fiscal year.
func (s *FiscalYearsService) Create(ctx context.Context, params *CreateFiscalYearParams) (*FiscalYear, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/fiscal-years", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		FiscalYear *FiscalYear `json:"fiscalYear"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.FiscalYear, nil
}

// Update updates an existing fiscal year.
func (s *FiscalYearsService) Update(ctx context.Context, id string, params *UpdateFiscalYearParams) (*FiscalYear, error) {
	req, err := s.client.newRequest(ctx, http.MethodPatch, fmt.Sprintf("/fiscal-years/%s", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		FiscalYear *FiscalYear `json:"fiscalYear"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.FiscalYear, nil
}

// Delete deletes a fiscal year by ID.
func (s *FiscalYearsService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/fiscal-years/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}

// Close closes a fiscal year.
func (s *FiscalYearsService) Close(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/fiscal-years/%s/close", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}
