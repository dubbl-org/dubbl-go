package dubbl

import (
	"context"
	"fmt"
	"net/http"
)

// InvitationsService handles communication with the invitations related endpoints.
type InvitationsService struct {
	client *Client
}

// Invitation represents an invitation in the Dubbl system.

// CreateInvitationParams contains parameters for creating an invitation.
type CreateInvitationParams struct {
	Email string `json:"email"`
	Role  string `json:"role"`
}

// List returns a paginated list of invitations.
func (s *InvitationsService) List(ctx context.Context, params *ListParams) (*ListResponse[Invitation], error) {
	path := "/invitations"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[Invitation]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Create creates a new invitation.
func (s *InvitationsService) Create(ctx context.Context, params *CreateInvitationParams) (*Invitation, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/invitations", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Invitation *Invitation `json:"invitation"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Invitation, nil
}

// Delete deletes an invitation by ID.
func (s *InvitationsService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/invitations/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}

// Resend resends an invitation.
func (s *InvitationsService) Resend(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/invitations/%s/resend", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}
