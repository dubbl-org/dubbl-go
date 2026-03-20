package dubbl

import (
	"context"
	"fmt"
	"net/http"
)

// ApprovalRequestsService handles communication with the approval requests related endpoints.
type ApprovalRequestsService struct {
	client *Client
}

// ApprovalRequest represents an approval request in the Dubbl system.

// ApprovalRequestListParams are the parameters for listing approval requests.
type ApprovalRequestListParams struct {
	ListParams

	EntityType *string `json:"entityType,omitempty"`
	Status     *string `json:"status,omitempty"`
}

func (p *ApprovalRequestListParams) toMap() map[string]string {
	m := make(map[string]string)
	if p == nil {
		return m
	}
	for k, v := range p.ListParams.toMap() {
		m[k] = v
	}
	if p.EntityType != nil {
		m["entityType"] = *p.EntityType
	}
	if p.Status != nil {
		m["status"] = *p.Status
	}
	return m
}

// CreateApprovalRequestParams contains parameters for creating an approval request.
type CreateApprovalRequestParams struct {
	WorkflowID string `json:"workflowId"`
	EntityType string `json:"entityType"`
	EntityID   string `json:"entityId"`
}

// ApprovalActionParams contains parameters for approving or rejecting a request.
type ApprovalActionParams struct {
	Action  string  `json:"action"`
	Comment *string `json:"comment,omitempty"`
}

// List returns a paginated list of approval requests.
func (s *ApprovalRequestsService) List(ctx context.Context, params *ApprovalRequestListParams) (*ListResponse[ApprovalRequest], error) {
	path := "/approval-requests"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[ApprovalRequest]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves an approval request by ID.
func (s *ApprovalRequestsService) Get(ctx context.Context, id string) (*ApprovalRequest, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/approval-requests/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		ApprovalRequest *ApprovalRequest `json:"approvalRequest"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.ApprovalRequest, nil
}

// Create creates a new approval request.
func (s *ApprovalRequestsService) Create(ctx context.Context, params *CreateApprovalRequestParams) (*ApprovalRequest, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/approval-requests", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		ApprovalRequest *ApprovalRequest `json:"approvalRequest"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.ApprovalRequest, nil
}

// Action performs an action (approve/reject) on an approval request.
func (s *ApprovalRequestsService) Action(ctx context.Context, id string, params *ApprovalActionParams) error {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/approval-requests/%s/action", id), params)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}
