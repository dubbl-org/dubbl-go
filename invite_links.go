package dubbl

import (
	"context"
	"fmt"
	"net/http"
)

// InviteLinksService handles communication with the invite links related endpoints.
type InviteLinksService struct {
	client *Client
}

// InviteLink represents an invite link in the Dubbl system.

// CreateInviteLinkParams contains parameters for creating an invite link.
type CreateInviteLinkParams struct {
	Role      string  `json:"role"`
	MaxUses   *int    `json:"maxUses,omitempty"`
	ExpiresAt *string `json:"expiresAt,omitempty"`
}

// List returns a list of invite links.
func (s *InviteLinksService) List(ctx context.Context) (*ListResponse[InviteLink], error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, "/invite-links", nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[InviteLink]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Create creates a new invite link.
func (s *InviteLinksService) Create(ctx context.Context, params *CreateInviteLinkParams) (*InviteLink, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/invite-links", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		InviteLink *InviteLink `json:"inviteLink"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.InviteLink, nil
}

// Delete deletes an invite link by ID.
func (s *InviteLinksService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/invite-links/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}
