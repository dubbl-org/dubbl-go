package dubbl

import (
	"context"
	"net/http"
)

// OrganizationService handles communication with the organization related endpoints.
type OrganizationService struct {
	client *Client
}

// Organization represents an organization in the Dubbl system.

// UpdateOrganizationParams contains parameters for updating an organization.
type UpdateOrganizationParams struct {
	Name         *string  `json:"name,omitempty"`
	Email        *string  `json:"email,omitempty"`
	Phone        *string  `json:"phone,omitempty"`
	TaxNumber    *string  `json:"taxNumber,omitempty"`
	BaseCurrency *string  `json:"baseCurrency,omitempty"`
	Address      *Address `json:"address,omitempty"`
	Logo         *string  `json:"logo,omitempty"`
}

// Get retrieves the current organization.
func (s *OrganizationService) Get(ctx context.Context) (*Organization, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, "/organization", nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Organization *Organization `json:"organization"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Organization, nil
}

// Update updates the current organization.
func (s *OrganizationService) Update(ctx context.Context, params *UpdateOrganizationParams) (*Organization, error) {
	req, err := s.client.newRequest(ctx, http.MethodPatch, "/organization", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Organization *Organization `json:"organization"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Organization, nil
}
