package dubbl

import (
	"context"
	"fmt"
	"net/http"
)

// CostCentersService handles communication with the cost center related endpoints.
type CostCentersService struct {
	client *Client
}

// CreateCostCenterParams contains parameters for creating a cost center.
type CreateCostCenterParams struct {
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
}

// UpdateCostCenterParams contains parameters for updating a cost center.
type UpdateCostCenterParams struct {
	Code        *string `json:"code,omitempty"`
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
}

// List returns a paginated list of cost centers.
func (s *CostCentersService) List(ctx context.Context, params *ListParams) (*ListResponse[CostCenter], error) {
	p := make(map[string]string)
	if params != nil {
		p = params.toMap()
	}
	path := addQueryParams("/cost-centers", p)

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[CostCenter]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a single cost center by ID.
func (s *CostCentersService) Get(ctx context.Context, id string) (*CostCenter, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/cost-centers/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		CostCenter CostCenter `json:"cost_center"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp.CostCenter, nil
}

// Create creates a new cost center.
func (s *CostCentersService) Create(ctx context.Context, params *CreateCostCenterParams) (*CostCenter, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/cost-centers", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		CostCenter CostCenter `json:"cost_center"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp.CostCenter, nil
}

// Update updates an existing cost center.
func (s *CostCentersService) Update(ctx context.Context, id string, params *UpdateCostCenterParams) (*CostCenter, error) {
	req, err := s.client.newRequest(ctx, http.MethodPut, fmt.Sprintf("/cost-centers/%s", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		CostCenter CostCenter `json:"cost_center"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp.CostCenter, nil
}

// Delete deletes a cost center by ID.
func (s *CostCentersService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/cost-centers/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}
