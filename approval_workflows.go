package dubbl

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// ApprovalWorkflowsService handles communication with the approval workflows related endpoints.
type ApprovalWorkflowsService struct {
	client *Client
}

// ApprovalWorkflow represents an approval workflow in the Dubbl system.

// CreateApprovalWorkflowParams contains parameters for creating an approval workflow.
type CreateApprovalWorkflowParams struct {
	Name       string          `json:"name"`
	EntityType string          `json:"entityType"`
	Steps      json.RawMessage `json:"steps"`
	IsActive   *bool           `json:"isActive,omitempty"`
}

// UpdateApprovalWorkflowParams contains parameters for updating an approval workflow.
type UpdateApprovalWorkflowParams struct {
	Name       *string         `json:"name,omitempty"`
	EntityType *string         `json:"entityType,omitempty"`
	Steps      json.RawMessage `json:"steps,omitempty"`
	IsActive   *bool           `json:"isActive,omitempty"`
}

// List returns a paginated list of approval workflows.
func (s *ApprovalWorkflowsService) List(ctx context.Context, params *ListParams) (*ListResponse[ApprovalWorkflow], error) {
	path := "/approval-workflows"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[ApprovalWorkflow]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves an approval workflow by ID.
func (s *ApprovalWorkflowsService) Get(ctx context.Context, id string) (*ApprovalWorkflow, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/approval-workflows/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		ApprovalWorkflow *ApprovalWorkflow `json:"approvalWorkflow"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.ApprovalWorkflow, nil
}

// Create creates a new approval workflow.
func (s *ApprovalWorkflowsService) Create(ctx context.Context, params *CreateApprovalWorkflowParams) (*ApprovalWorkflow, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/approval-workflows", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		ApprovalWorkflow *ApprovalWorkflow `json:"approvalWorkflow"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.ApprovalWorkflow, nil
}

// Update updates an existing approval workflow.
func (s *ApprovalWorkflowsService) Update(ctx context.Context, id string, params *UpdateApprovalWorkflowParams) (*ApprovalWorkflow, error) {
	req, err := s.client.newRequest(ctx, http.MethodPatch, fmt.Sprintf("/approval-workflows/%s", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		ApprovalWorkflow *ApprovalWorkflow `json:"approvalWorkflow"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.ApprovalWorkflow, nil
}

// Delete deletes an approval workflow by ID.
func (s *ApprovalWorkflowsService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/approval-workflows/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}
