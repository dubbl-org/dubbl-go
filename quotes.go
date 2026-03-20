package dubbl

import (
	"context"
	"fmt"
	"net/http"
)

// QuotesService handles communication with the quote related endpoints.
type QuotesService struct {
	client *Client
}

// QuoteListParams contains parameters for listing quotes.

// CreateQuoteParams contains parameters for creating a quote.

// UpdateQuoteParams contains parameters for updating a quote.
type UpdateQuoteParams struct {
	ContactID  *string    `json:"contact_id,omitempty"`
	Currency   *string    `json:"currency,omitempty"`
	IssueDate  *string    `json:"issue_date,omitempty"`
	ExpiryDate *string    `json:"expiry_date,omitempty"`
	Reference  *string    `json:"reference,omitempty"`
	Notes      *string    `json:"notes,omitempty"`
	LineItems  []CreateInvoiceLineParams `json:"line_items,omitempty"`
}

// List returns a paginated list of quotes.
func (s *QuotesService) List(ctx context.Context, params *QuoteListParams) (*ListResponse[Quote], error) {
	p := make(map[string]string)
	if params != nil {
		p = params.ListParams.toMap()
		if params.Status != nil {
			p["status"] = *params.Status
		}
		if params.ContactID != nil {
			p["contact_id"] = *params.ContactID
		}
	}
	path := addQueryParams("/quotes", p)

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[Quote]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a single quote by ID.
func (s *QuotesService) Get(ctx context.Context, id string) (*Quote, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/quotes/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Quote Quote `json:"quote"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp.Quote, nil
}

// Create creates a new quote.
func (s *QuotesService) Create(ctx context.Context, params *CreateQuoteParams) (*Quote, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/quotes", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Quote Quote `json:"quote"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp.Quote, nil
}

// Update updates an existing quote.
func (s *QuotesService) Update(ctx context.Context, id string, params *UpdateQuoteParams) (*Quote, error) {
	req, err := s.client.newRequest(ctx, http.MethodPut, fmt.Sprintf("/quotes/%s", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Quote Quote `json:"quote"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp.Quote, nil
}

// Delete deletes a quote by ID.
func (s *QuotesService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/quotes/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}

// Send sends a quote to the contact.
func (s *QuotesService) Send(ctx context.Context, id string) (*Quote, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/quotes/%s/send", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Quote Quote `json:"quote"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp.Quote, nil
}

// Accept marks a quote as accepted.
func (s *QuotesService) Accept(ctx context.Context, id string) (*Quote, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/quotes/%s/accept", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Quote Quote `json:"quote"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp.Quote, nil
}

// Decline marks a quote as declined.
func (s *QuotesService) Decline(ctx context.Context, id string) (*Quote, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/quotes/%s/decline", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Quote Quote `json:"quote"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp.Quote, nil
}

// ConvertToInvoice converts a quote to an invoice.
func (s *QuotesService) ConvertToInvoice(ctx context.Context, id string) (*Invoice, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/quotes/%s/convert", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Invoice Invoice `json:"invoice"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp.Invoice, nil
}
