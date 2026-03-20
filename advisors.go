package dubbl

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// AdvisorsService handles communication with the advisors related endpoints.
type AdvisorsService struct {
	client *Client
}

// InviteAdvisorParams contains parameters for inviting an advisor.
type InviteAdvisorParams struct {
	Email string `json:"email"`
	Role  string `json:"role"`
}

// List returns a paginated list of advisors.
func (s *AdvisorsService) List(ctx context.Context, params *ListParams) (json.RawMessage, error) {
	path := "/advisors"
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

// Invite invites an advisor.
func (s *AdvisorsService) Invite(ctx context.Context, params *InviteAdvisorParams) (json.RawMessage, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/advisors", params)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// Remove removes an advisor by ID.
func (s *AdvisorsService) Remove(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/advisors/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}
