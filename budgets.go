package dubbl

import (
	"context"
	"fmt"
	"net/http"
)

// BudgetsService handles communication with the budgets related endpoints.
type BudgetsService struct {
	client *Client
}

// Budget represents a budget in the Dubbl system.

// CreateBudgetParams contains parameters for creating a budget.
type CreateBudgetParams struct {
	Name         string  `json:"name"`
	Description  *string `json:"description,omitempty"`
	FiscalYearID *string `json:"fiscalYearId,omitempty"`
}

// UpdateBudgetParams contains parameters for updating a budget.
type UpdateBudgetParams struct {
	Name         *string `json:"name,omitempty"`
	Description  *string `json:"description,omitempty"`
	FiscalYearID *string `json:"fiscalYearId,omitempty"`
}

// List returns a paginated list of budgets.
func (s *BudgetsService) List(ctx context.Context, params *ListParams) (*ListResponse[Budget], error) {
	path := "/budgets"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[Budget]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a budget by ID.
func (s *BudgetsService) Get(ctx context.Context, id string) (*Budget, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/budgets/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Budget *Budget `json:"budget"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Budget, nil
}

// Create creates a new budget.
func (s *BudgetsService) Create(ctx context.Context, params *CreateBudgetParams) (*Budget, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/budgets", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Budget *Budget `json:"budget"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Budget, nil
}

// Update updates an existing budget.
func (s *BudgetsService) Update(ctx context.Context, id string, params *UpdateBudgetParams) (*Budget, error) {
	req, err := s.client.newRequest(ctx, http.MethodPatch, fmt.Sprintf("/budgets/%s", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Budget *Budget `json:"budget"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Budget, nil
}

// Delete deletes a budget by ID.
func (s *BudgetsService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/budgets/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}
