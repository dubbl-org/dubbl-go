package dubbl

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// WorkflowsService handles communication with the automation workflows related endpoints.
type WorkflowsService struct {
	client *Client
}

// Workflow represents an automation workflow in the Dubbl system.
type Workflow struct {
	ID        string          `json:"id"`
	Name      string          `json:"name,omitempty"`
	Trigger   string          `json:"trigger,omitempty"`
	Actions   json.RawMessage `json:"actions,omitempty"`
	IsActive  bool            `json:"isActive,omitempty"`
	CreatedAt string          `json:"createdAt,omitempty"`
}

// CreateWorkflowParams contains parameters for creating a workflow.
type CreateWorkflowParams struct {
	Name     string          `json:"name"`
	Trigger  string          `json:"trigger"`
	Actions  json.RawMessage `json:"actions"`
	IsActive *bool           `json:"isActive,omitempty"`
}

// UpdateWorkflowParams contains parameters for updating a workflow.
type UpdateWorkflowParams struct {
	Name     *string         `json:"name,omitempty"`
	Trigger  *string         `json:"trigger,omitempty"`
	Actions  json.RawMessage `json:"actions,omitempty"`
	IsActive *bool           `json:"isActive,omitempty"`
}

// List returns a paginated list of workflows.
func (s *WorkflowsService) List(ctx context.Context, params *ListParams) (*ListResponse[Workflow], error) {
	path := "/workflows"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[Workflow]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a workflow by ID.
func (s *WorkflowsService) Get(ctx context.Context, id string) (*Workflow, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/workflows/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Workflow *Workflow `json:"workflow"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Workflow, nil
}

// Create creates a new workflow.
func (s *WorkflowsService) Create(ctx context.Context, params *CreateWorkflowParams) (*Workflow, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/workflows", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Workflow *Workflow `json:"workflow"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Workflow, nil
}

// Update updates an existing workflow.
func (s *WorkflowsService) Update(ctx context.Context, id string, params *UpdateWorkflowParams) (*Workflow, error) {
	req, err := s.client.newRequest(ctx, http.MethodPatch, fmt.Sprintf("/workflows/%s", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Workflow *Workflow `json:"workflow"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Workflow, nil
}

// Delete deletes a workflow by ID.
func (s *WorkflowsService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/workflows/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}

// ListLogs returns logs for a specific workflow.
func (s *WorkflowsService) ListLogs(ctx context.Context, workflowID string, params *ListParams) (json.RawMessage, error) {
	path := fmt.Sprintf("/workflows/%s/logs", workflowID)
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
