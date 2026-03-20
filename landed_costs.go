package dubbl

import (
	"context"
	"fmt"
	"net/http"
)

// LandedCostsService handles communication with the landed costs related endpoints.
type LandedCostsService struct {
	client *Client
}

// LandedCost represents a landed cost in the Dubbl system.

// CreateLandedCostParams contains parameters for creating a landed cost.
type CreateLandedCostParams struct {
	BillID           string `json:"billId"`
	Description      string `json:"description"`
	Amount           int64  `json:"amount"`
	AllocationMethod string `json:"allocationMethod"`
}

// List returns a paginated list of landed costs.
func (s *LandedCostsService) List(ctx context.Context, params *ListParams) (*ListResponse[LandedCost], error) {
	path := "/landed-costs"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[LandedCost]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a landed cost by ID.
func (s *LandedCostsService) Get(ctx context.Context, id string) (*LandedCost, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/landed-costs/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		LandedCost *LandedCost `json:"landedCost"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.LandedCost, nil
}

// Create creates a new landed cost.
func (s *LandedCostsService) Create(ctx context.Context, params *CreateLandedCostParams) (*LandedCost, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/landed-costs", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		LandedCost *LandedCost `json:"landedCost"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.LandedCost, nil
}

// Delete deletes a landed cost by ID.
func (s *LandedCostsService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/landed-costs/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}
