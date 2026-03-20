package dubbl

import (
	"context"
	"encoding/json"
	"net/http"
)

// BulkService handles communication with the bulk operations related endpoints.
type BulkService struct {
	client *Client
}

// BulkTagParams contains parameters for bulk tagging contacts.
type BulkTagParams struct {
	ContactIDs []string `json:"contactIds"`
	Tags       []string `json:"tags"`
}

// ImportAccounts imports multiple accounts in bulk.
func (s *BulkService) ImportAccounts(ctx context.Context, data []CreateAccountParams) (json.RawMessage, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/bulk/accounts/import", data)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// ImportContacts imports multiple contacts in bulk.
func (s *BulkService) ImportContacts(ctx context.Context, data []CreateContactParams) (json.RawMessage, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/bulk/contacts/import", data)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// ImportInvoices imports multiple invoices in bulk.
func (s *BulkService) ImportInvoices(ctx context.Context, data []CreateInvoiceParams) (json.RawMessage, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/bulk/invoices/import", data)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// ImportBills imports multiple bills in bulk.
func (s *BulkService) ImportBills(ctx context.Context, data []CreateBillParams) (json.RawMessage, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/bulk/bills/import", data)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// ImportEntries imports multiple journal entries in bulk.
func (s *BulkService) ImportEntries(ctx context.Context, data []CreateEntryParams) (json.RawMessage, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/bulk/entries/import", data)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// ImportBankTransactions imports multiple bank transactions in bulk.
func (s *BulkService) ImportBankTransactions(ctx context.Context, data []CreateBankTransactionParams) (json.RawMessage, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/bulk/bank-transactions/import", data)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// MarkInvoicesPaid marks multiple invoices as paid in bulk.
func (s *BulkService) MarkInvoicesPaid(ctx context.Context, ids []string) (json.RawMessage, error) {
	body := struct {
		IDs []string `json:"ids"`
	}{IDs: ids}

	req, err := s.client.newRequest(ctx, http.MethodPost, "/bulk/invoices/mark-paid", body)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// SendInvoices sends multiple invoices in bulk.
func (s *BulkService) SendInvoices(ctx context.Context, ids []string) (json.RawMessage, error) {
	body := struct {
		IDs []string `json:"ids"`
	}{IDs: ids}

	req, err := s.client.newRequest(ctx, http.MethodPost, "/bulk/invoices/send", body)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// TagContacts tags multiple contacts in bulk.
func (s *BulkService) TagContacts(ctx context.Context, params *BulkTagParams) (json.RawMessage, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/bulk/contacts/tag", params)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// ListImportJobs returns a list of bulk import jobs.
func (s *BulkService) ListImportJobs(ctx context.Context, params *ListParams) (json.RawMessage, error) {
	path := "/bulk/import-jobs"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}
