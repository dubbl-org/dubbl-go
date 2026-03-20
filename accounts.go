package dubbl

import (
	"context"
	"fmt"
	"net/http"
)

// AccountsService handles communication with the accounts related endpoints.
type AccountsService struct {
	client *Client
}

// List returns a list of accounts.
func (s *AccountsService) List(ctx context.Context, params *ListParams) (*ListResponse[Account], error) {
	path := "/accounts"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[Account]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves an account by ID.
func (s *AccountsService) Get(ctx context.Context, id string) (*Account, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/accounts/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Account *Account `json:"account"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Account, nil
}

// Create creates a new account.
func (s *AccountsService) Create(ctx context.Context, params *CreateAccountParams) (*Account, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/accounts", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Account *Account `json:"account"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Account, nil
}

// Update updates an existing account.
func (s *AccountsService) Update(ctx context.Context, id string, params *UpdateAccountParams) (*Account, error) {
	req, err := s.client.newRequest(ctx, http.MethodPatch, fmt.Sprintf("/accounts/%s", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Account *Account `json:"account"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Account, nil
}

// Delete deletes an account by ID.
func (s *AccountsService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/accounts/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}
