package dubbl

import (
	"context"
	"fmt"
	"net/http"
)

// ContactsService handles communication with the contacts related endpoints.
type ContactsService struct {
	client *Client
}

// ContactPerson represents a person associated with a contact.
type ContactPerson struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Email     *string `json:"email"`
	Phone     *string `json:"phone"`
	Role      *string `json:"role"`
	CreatedAt string  `json:"createdAt"`
}

// ContactListParams are the parameters for listing contacts.
type ContactListParams struct {
	ListParams

	// Type filters contacts by type: "customer", "supplier", or "both".
	Type *string `json:"type,omitempty"`
}

// List returns a list of contacts.
func (s *ContactsService) List(ctx context.Context, params *ContactListParams) (*ListResponse[Contact], error) {
	p := make(map[string]string)
	if params != nil {
		p = params.ListParams.toMap()
		if params.Type != nil {
			p["type"] = *params.Type
		}
	}
	path := addQueryParams("/contacts", p)

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[Contact]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a contact by ID.
func (s *ContactsService) Get(ctx context.Context, id string) (*Contact, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/contacts/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Contact *Contact `json:"contact"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Contact, nil
}

// Create creates a new contact.
func (s *ContactsService) Create(ctx context.Context, params *CreateContactParams) (*Contact, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/contacts", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Contact *Contact `json:"contact"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Contact, nil
}

// Update updates an existing contact.
func (s *ContactsService) Update(ctx context.Context, id string, params *UpdateContactParams) (*Contact, error) {
	req, err := s.client.newRequest(ctx, http.MethodPatch, fmt.Sprintf("/contacts/%s", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Contact *Contact `json:"contact"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Contact, nil
}

// Delete deletes a contact by ID.
func (s *ContactsService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/contacts/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}

// ListPeople returns a list of people associated with a contact.
func (s *ContactsService) ListPeople(ctx context.Context, contactID string, params *ListParams) (*ListResponse[ContactPerson], error) {
	path := fmt.Sprintf("/contacts/%s/people", contactID)
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[ContactPerson]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
