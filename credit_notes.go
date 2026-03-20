package dubbl

import (
	"context"
	"fmt"
	"net/http"
)

// CreditNotesService handles communication with the credit note related endpoints.
type CreditNotesService struct {
	client *Client
}

// CreditNoteListParams contains parameters for listing credit notes.
type CreditNoteListParams struct {
	ListParams
	Status    *string `json:"status,omitempty"`
	ContactID *string `json:"contact_id,omitempty"`
}

// CreateCreditNoteParams contains parameters for creating a credit note.

// UpdateCreditNoteParams contains parameters for updating a credit note.
type UpdateCreditNoteParams struct {
	ContactID *string    `json:"contact_id,omitempty"`
	Currency  *string    `json:"currency,omitempty"`
	IssueDate *string    `json:"issue_date,omitempty"`
	Reference *string    `json:"reference,omitempty"`
	Notes     *string    `json:"notes,omitempty"`
	LineItems []CreateInvoiceLineParams `json:"line_items,omitempty"`
}

// ApplyCreditNoteParams contains parameters for applying a credit note to an invoice.
type ApplyCreditNoteParams struct {
	InvoiceID string `json:"invoice_id"`
	Amount    int64  `json:"amount"`
}

// List returns a paginated list of credit notes.
func (s *CreditNotesService) List(ctx context.Context, params *CreditNoteListParams) (*ListResponse[CreditNote], error) {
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
	path := addQueryParams("/credit-notes", p)

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[CreditNote]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a single credit note by ID.
func (s *CreditNotesService) Get(ctx context.Context, id string) (*CreditNote, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/credit-notes/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		CreditNote CreditNote `json:"credit_note"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp.CreditNote, nil
}

// Create creates a new credit note.
func (s *CreditNotesService) Create(ctx context.Context, params *CreateCreditNoteParams) (*CreditNote, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/credit-notes", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		CreditNote CreditNote `json:"credit_note"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp.CreditNote, nil
}

// Update updates an existing credit note.
func (s *CreditNotesService) Update(ctx context.Context, id string, params *UpdateCreditNoteParams) (*CreditNote, error) {
	req, err := s.client.newRequest(ctx, http.MethodPut, fmt.Sprintf("/credit-notes/%s", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		CreditNote CreditNote `json:"credit_note"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp.CreditNote, nil
}

// Delete deletes a credit note by ID.
func (s *CreditNotesService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/credit-notes/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}

// Send sends a credit note to the contact.
func (s *CreditNotesService) Send(ctx context.Context, id string) (*CreditNote, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/credit-notes/%s/send", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		CreditNote CreditNote `json:"credit_note"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp.CreditNote, nil
}

// Apply applies a credit note to an invoice.
func (s *CreditNotesService) Apply(ctx context.Context, id string, params *ApplyCreditNoteParams) (*CreditNote, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/credit-notes/%s/apply", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		CreditNote CreditNote `json:"credit_note"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp.CreditNote, nil
}

// Void voids a credit note.
func (s *CreditNotesService) Void(ctx context.Context, id string) (*CreditNote, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/credit-notes/%s/void", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		CreditNote CreditNote `json:"credit_note"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp.CreditNote, nil
}
