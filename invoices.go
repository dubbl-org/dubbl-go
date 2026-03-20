package dubbl

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// InvoicesService handles communication with the invoices related endpoints.
type InvoicesService struct {
	client *Client
}

// InvoiceResponse represents the API response for a single invoice.
type InvoiceResponse struct {
	Invoice  *Invoice  `json:"invoice"`
	Payments []Payment `json:"payments"`
}

// CalculateInterestParams are the parameters for calculating interest on an invoice.
type CalculateInterestParams struct {
	InvoiceID string  `json:"invoiceId"`
	Rate      float64 `json:"rate"`
	Method    string  `json:"method"`
}

// CalculateInterestResponse represents the response from calculating interest.
type CalculateInterestResponse struct {
	Interest float64 `json:"interest"`
}

// List returns a list of invoices.
func (s *InvoicesService) List(ctx context.Context, params *InvoiceListParams) (*ListResponse[Invoice], error) {
	p := make(map[string]string)
	if params != nil {
		p = params.ListParams.toMap()
		if params.Status != nil {
			p["status"] = *params.Status
		}
		if params.ContactID != nil {
			p["contactId"] = *params.ContactID
		}
	}
	path := addQueryParams("/invoices", p)

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[Invoice]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves an invoice by ID, including associated payments.
func (s *InvoicesService) Get(ctx context.Context, id string) (*InvoiceResponse, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/invoices/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp InvoiceResponse
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Create creates a new invoice.
func (s *InvoicesService) Create(ctx context.Context, params *CreateInvoiceParams) (*Invoice, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/invoices", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Invoice *Invoice `json:"invoice"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Invoice, nil
}

// Update updates an existing invoice.
func (s *InvoicesService) Update(ctx context.Context, id string, params *UpdateInvoiceParams) (*Invoice, error) {
	req, err := s.client.newRequest(ctx, http.MethodPatch, fmt.Sprintf("/invoices/%s", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Invoice *Invoice `json:"invoice"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Invoice, nil
}

// Delete deletes an invoice by ID.
func (s *InvoicesService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/invoices/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}

// Send sends an invoice via email.
func (s *InvoicesService) Send(ctx context.Context, id string, params *SendInvoiceParams) (*Invoice, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/invoices/%s/send", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Invoice *Invoice `json:"invoice"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Invoice, nil
}

// MarkPaid marks an invoice as paid.
func (s *InvoicesService) MarkPaid(ctx context.Context, id string) (*Invoice, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/invoices/%s/pay", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Invoice *Invoice `json:"invoice"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Invoice, nil
}

// Void voids an invoice.
func (s *InvoicesService) Void(ctx context.Context, id string) (*Invoice, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/invoices/%s/void", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Invoice *Invoice `json:"invoice"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Invoice, nil
}

// GetPDF retrieves the PDF representation of an invoice.
func (s *InvoicesService) GetPDF(ctx context.Context, id string) ([]byte, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/invoices/%s/pdf", id), nil)
	if err != nil {
		return nil, err
	}
	return s.client.doRaw(req)
}

// GetPaymentLink generates a payment link for an invoice.
func (s *InvoicesService) GetPaymentLink(ctx context.Context, id string) (string, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/invoices/%s/payment-link", id), nil)
	if err != nil {
		return "", err
	}

	var resp struct {
		URL string `json:"url"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return "", err
	}
	return resp.URL, nil
}

// CalculateInterest calculates interest on an invoice.
func (s *InvoicesService) CalculateInterest(ctx context.Context, params *CalculateInterestParams) (*CalculateInterestResponse, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/invoices/calculate-interest", params)
	if err != nil {
		return nil, err
	}

	var resp CalculateInterestResponse
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetCompliance retrieves compliance information for an invoice.
func (s *InvoicesService) GetCompliance(ctx context.Context, id string) (json.RawMessage, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/invoices/%s/compliance", id), nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetUBL retrieves the UBL (Universal Business Language) representation of an invoice.
func (s *InvoicesService) GetUBL(ctx context.Context, id string) ([]byte, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/invoices/%s/ubl", id), nil)
	if err != nil {
		return nil, err
	}
	return s.client.doRaw(req)
}
