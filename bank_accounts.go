package dubbl

import (
	"context"
	"fmt"
	"net/http"
)

// BankAccountsService handles communication with the bank accounts related endpoints.
type BankAccountsService struct {
	client *Client
}

// CreateBankAccountParams are the parameters for creating a bank account.
type CreateBankAccountParams struct {
	Name          string  `json:"name"`
	AccountID     string  `json:"accountId"`
	BankName      *string `json:"bankName,omitempty"`
	AccountNumber *string `json:"accountNumber,omitempty"`
	RoutingNumber *string `json:"routingNumber,omitempty"`
	CurrencyCode  *string `json:"currencyCode,omitempty"`
}

// UpdateBankAccountParams are the parameters for updating a bank account.
type UpdateBankAccountParams struct {
	Name          *string `json:"name,omitempty"`
	BankName      *string `json:"bankName,omitempty"`
	AccountNumber *string `json:"accountNumber,omitempty"`
	RoutingNumber *string `json:"routingNumber,omitempty"`
	IsActive      *bool   `json:"isActive,omitempty"`
}

// List returns a list of bank accounts.
func (s *BankAccountsService) List(ctx context.Context, params *ListParams) (*ListResponse[BankAccount], error) {
	path := "/bank-accounts"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[BankAccount]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a bank account by ID.
func (s *BankAccountsService) Get(ctx context.Context, id string) (*BankAccount, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/bank-accounts/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		BankAccount *BankAccount `json:"bankAccount"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.BankAccount, nil
}

// Create creates a new bank account.
func (s *BankAccountsService) Create(ctx context.Context, params *CreateBankAccountParams) (*BankAccount, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/bank-accounts", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		BankAccount *BankAccount `json:"bankAccount"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.BankAccount, nil
}

// Update updates an existing bank account.
func (s *BankAccountsService) Update(ctx context.Context, id string, params *UpdateBankAccountParams) (*BankAccount, error) {
	req, err := s.client.newRequest(ctx, http.MethodPatch, fmt.Sprintf("/bank-accounts/%s", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		BankAccount *BankAccount `json:"bankAccount"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.BankAccount, nil
}

// Delete deletes a bank account by ID.
func (s *BankAccountsService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/bank-accounts/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}
