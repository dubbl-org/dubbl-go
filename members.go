package dubbl

import (
	"context"
	"fmt"
	"net/http"
)

// MembersService handles communication with the members related endpoints.
type MembersService struct {
	client *Client
}

// Member represents a member in the Dubbl system.

// UpdateMemberParams contains parameters for updating a member.
type UpdateMemberParams struct {
	Role *string `json:"role,omitempty"`
}

// List returns a paginated list of members.
func (s *MembersService) List(ctx context.Context, params *ListParams) (*ListResponse[Member], error) {
	path := "/members"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[Member]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a member by ID.
func (s *MembersService) Get(ctx context.Context, id string) (*Member, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/members/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Member *Member `json:"member"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Member, nil
}

// Update updates an existing member.
func (s *MembersService) Update(ctx context.Context, id string, params *UpdateMemberParams) (*Member, error) {
	req, err := s.client.newRequest(ctx, http.MethodPatch, fmt.Sprintf("/members/%s", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Member *Member `json:"member"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Member, nil
}

// Remove removes a member by ID.
func (s *MembersService) Remove(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/members/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}
