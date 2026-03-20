package dubbl

import (
	"context"
	"fmt"
	"net/http"
)

// RolesService handles communication with the roles related endpoints.
type RolesService struct {
	client *Client
}

// Role represents a role in the Dubbl system.
type Role struct {
	ID          string   `json:"id"`
	Name        string   `json:"name,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
	IsSystem    bool     `json:"isSystem,omitempty"`
	CreatedAt   string   `json:"createdAt,omitempty"`
}

// CreateRoleParams contains parameters for creating a role.
type CreateRoleParams struct {
	Name        string   `json:"name"`
	Permissions []string `json:"permissions"`
}

// UpdateRoleParams contains parameters for updating a role.
type UpdateRoleParams struct {
	Name        *string  `json:"name,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
}

// List returns a paginated list of roles.
func (s *RolesService) List(ctx context.Context, params *ListParams) (*ListResponse[Role], error) {
	path := "/roles"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[Role]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a role by ID.
func (s *RolesService) Get(ctx context.Context, id string) (*Role, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/roles/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Role *Role `json:"role"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Role, nil
}

// Create creates a new role.
func (s *RolesService) Create(ctx context.Context, params *CreateRoleParams) (*Role, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/roles", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Role *Role `json:"role"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Role, nil
}

// Update updates an existing role.
func (s *RolesService) Update(ctx context.Context, id string, params *UpdateRoleParams) (*Role, error) {
	req, err := s.client.newRequest(ctx, http.MethodPatch, fmt.Sprintf("/roles/%s", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Role *Role `json:"role"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Role, nil
}

// Delete deletes a role by ID.
func (s *RolesService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/roles/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}
