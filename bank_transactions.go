package dubbl

import (
	"context"
	"fmt"
	"net/http"
)

// BankTransactionsService handles communication with the bank transactions related endpoints.
type BankTransactionsService struct {
	client *Client
}

// BankTransactionListParams are the parameters for listing bank transactions.
type BankTransactionListParams struct {
	ListParams

	BankAccountID *string `json:"bankAccountId,omitempty"`
	Status        *string `json:"status,omitempty"`
	IsReconciled  *string `json:"isReconciled,omitempty"`
}

func (p *BankTransactionListParams) toMap() map[string]string {
	m := make(map[string]string)
	if p == nil {
		return m
	}
	for k, v := range p.ListParams.toMap() {
		m[k] = v
	}
	if p.BankAccountID != nil {
		m["bankAccountId"] = *p.BankAccountID
	}
	if p.Status != nil {
		m["status"] = *p.Status
	}
	if p.IsReconciled != nil {
		m["isReconciled"] = *p.IsReconciled
	}
	return m
}

// CreateBankTransactionParams are the parameters for creating a bank transaction.
type CreateBankTransactionParams struct {
	BankAccountID string  `json:"bankAccountId"`
	Date          string  `json:"date"`
	Description   string  `json:"description"`
	Amount        int64   `json:"amount"`
	Type          string  `json:"type"`
	Reference     *string `json:"reference,omitempty"`
}

// UpdateBankTransactionParams are the parameters for updating a bank transaction.
type UpdateBankTransactionParams struct {
	Date        *string `json:"date,omitempty"`
	Description *string `json:"description,omitempty"`
	Amount      *int64  `json:"amount,omitempty"`
	Type        *string `json:"type,omitempty"`
	Reference   *string `json:"reference,omitempty"`
}

// CategorizeBankTransactionParams are the parameters for categorizing a bank transaction.
type CategorizeBankTransactionParams struct {
	AccountID string  `json:"accountId"`
	ContactID *string `json:"contactId,omitempty"`
}

// List returns a list of bank transactions.
func (s *BankTransactionsService) List(ctx context.Context, params *BankTransactionListParams) (*ListResponse[BankTransaction], error) {
	path := "/bank-transactions"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[BankTransaction]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a bank transaction by ID.
func (s *BankTransactionsService) Get(ctx context.Context, id string) (*BankTransaction, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/bank-transactions/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		BankTransaction *BankTransaction `json:"bankTransaction"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.BankTransaction, nil
}

// Create creates a new bank transaction.
func (s *BankTransactionsService) Create(ctx context.Context, params *CreateBankTransactionParams) (*BankTransaction, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/bank-transactions", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		BankTransaction *BankTransaction `json:"bankTransaction"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.BankTransaction, nil
}

// Update updates an existing bank transaction.
func (s *BankTransactionsService) Update(ctx context.Context, id string, params *UpdateBankTransactionParams) (*BankTransaction, error) {
	req, err := s.client.newRequest(ctx, http.MethodPatch, fmt.Sprintf("/bank-transactions/%s", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		BankTransaction *BankTransaction `json:"bankTransaction"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.BankTransaction, nil
}

// Delete deletes a bank transaction by ID.
func (s *BankTransactionsService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/bank-transactions/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}

// Categorize categorizes a bank transaction.
func (s *BankTransactionsService) Categorize(ctx context.Context, id string, params *CategorizeBankTransactionParams) (*BankTransaction, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/bank-transactions/%s/categorize", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		BankTransaction *BankTransaction `json:"bankTransaction"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.BankTransaction, nil
}

// Reconcile reconciles a bank transaction.
func (s *BankTransactionsService) Reconcile(ctx context.Context, id string) (*BankTransaction, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/bank-transactions/%s/reconcile", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		BankTransaction *BankTransaction `json:"bankTransaction"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.BankTransaction, nil
}
