package dubbl

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// CRMService handles communication with the CRM related endpoints.
type CRMService struct {
	client *Client
}

// Deal represents a deal in the Dubbl CRM.

// Pipeline represents a CRM pipeline.

// PipelineStage represents a stage within a pipeline.
type PipelineStage struct {
	ID    string `json:"id"`
	Name  string `json:"name,omitempty"`
	Order int    `json:"order,omitempty"`
}

// DealListParams are the parameters for listing deals.
type DealListParams struct {
	ListParams

	// PipelineID filters deals by pipeline.
	PipelineID *string `json:"pipeline_id,omitempty"`

	// StageID filters deals by stage.
	StageID *string `json:"stage_id,omitempty"`

	// Status filters deals by status.
	Status *string `json:"status,omitempty"`
}

func (p *DealListParams) toMap() map[string]string {
	m := make(map[string]string)
	if p == nil {
		return m
	}
	for k, v := range p.ListParams.toMap() {
		m[k] = v
	}
	if p.PipelineID != nil {
		m["pipeline_id"] = *p.PipelineID
	}
	if p.StageID != nil {
		m["stage_id"] = *p.StageID
	}
	if p.Status != nil {
		m["status"] = *p.Status
	}
	return m
}

// CreateDealParams are the parameters for creating a deal.
type CreateDealParams struct {
	Name              string  `json:"name"`
	ContactID         *string `json:"contact_id,omitempty"`
	PipelineID        *string `json:"pipeline_id,omitempty"`
	Amount            *int64  `json:"amount,omitempty"`
	Probability       *int    `json:"probability,omitempty"`
	ExpectedCloseDate *string `json:"expected_close_date,omitempty"`
}

// UpdateDealParams are the parameters for updating a deal.
type UpdateDealParams struct {
	Name              *string `json:"name,omitempty"`
	ContactID         *string `json:"contact_id,omitempty"`
	PipelineID        *string `json:"pipeline_id,omitempty"`
	StageID           *string `json:"stage_id,omitempty"`
	Amount            *int64  `json:"amount,omitempty"`
	Probability       *int    `json:"probability,omitempty"`
	Status            *string `json:"status,omitempty"`
	ExpectedCloseDate *string `json:"expected_close_date,omitempty"`
}

// CreatePipelineParams are the parameters for creating a pipeline.
type CreatePipelineParams struct {
	Name   string          `json:"name"`
	Stages []PipelineStage `json:"stages,omitempty"`
}

// ListDeals returns a list of deals.
func (s *CRMService) ListDeals(ctx context.Context, params *DealListParams) (*ListResponse[Deal], error) {
	path := "/crm/deals"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[Deal]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetDeal retrieves a deal by ID.
func (s *CRMService) GetDeal(ctx context.Context, id string) (*Deal, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/crm/deals/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Deal *Deal `json:"deal"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Deal, nil
}

// CreateDeal creates a new deal.
func (s *CRMService) CreateDeal(ctx context.Context, params *CreateDealParams) (*Deal, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/crm/deals", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Deal *Deal `json:"deal"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Deal, nil
}

// UpdateDeal updates an existing deal.
func (s *CRMService) UpdateDeal(ctx context.Context, id string, params *UpdateDealParams) (*Deal, error) {
	req, err := s.client.newRequest(ctx, http.MethodPatch, fmt.Sprintf("/crm/deals/%s", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Deal *Deal `json:"deal"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Deal, nil
}

// DeleteDeal deletes a deal by ID.
func (s *CRMService) DeleteDeal(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/crm/deals/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}

// ListPipelines returns a list of CRM pipelines.
func (s *CRMService) ListPipelines(ctx context.Context) (*ListResponse[Pipeline], error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, "/crm/pipelines", nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[Pipeline]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreatePipeline creates a new CRM pipeline.
func (s *CRMService) CreatePipeline(ctx context.Context, params *CreatePipelineParams) (*Pipeline, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/crm/pipelines", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Pipeline *Pipeline `json:"pipeline"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Pipeline, nil
}

// GetAnalytics retrieves CRM analytics data.
func (s *CRMService) GetAnalytics(ctx context.Context, params *ReportParams) (json.RawMessage, error) {
	path := "/crm/analytics"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}
