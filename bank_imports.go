package dubbl

import (
	"context"
	"fmt"
	"net/http"
)

// BankImportsService handles communication with the bank imports related endpoints.
type BankImportsService struct {
	client *Client
}

// CreateBankImportParams are the parameters for creating a bank import.
type CreateBankImportParams struct {
	BankAccountID string `json:"bankAccountId"`
	FileName      string `json:"fileName"`
	Data          string `json:"data"`
}

// List returns a list of bank imports.
func (s *BankImportsService) List(ctx context.Context, params *ListParams) (*ListResponse[BankImport], error) {
	path := "/bank-imports"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[BankImport]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a bank import by ID.
func (s *BankImportsService) Get(ctx context.Context, id string) (*BankImport, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/bank-imports/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		BankImport *BankImport `json:"bankImport"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.BankImport, nil
}

// Create creates a new bank import.
func (s *BankImportsService) Create(ctx context.Context, params *CreateBankImportParams) (*BankImport, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/bank-imports", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		BankImport *BankImport `json:"bankImport"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.BankImport, nil
}

// Delete deletes a bank import by ID.
func (s *BankImportsService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/bank-imports/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}
