package dubbl

import (
	"context"
	"fmt"
	"net/http"
)

// DebitNotesService handles communication with the debit note related endpoints.
type DebitNotesService struct {
	client *Client
}

// DebitNoteListParams contains parameters for listing debit notes.
type DebitNoteListParams struct {
	ListParams
	Status    *string `json:"status,omitempty"`
	ContactID *string `json:"contact_id,omitempty"`
}

// CreateDebitNoteParams contains parameters for creating a debit note.

// UpdateDebitNoteParams contains parameters for updating a debit note.
type UpdateDebitNoteParams struct {
	ContactID *string    `json:"contact_id,omitempty"`
	Currency  *string    `json:"currency,omitempty"`
	IssueDate *string    `json:"issue_date,omitempty"`
	Reference *string    `json:"reference,omitempty"`
	Notes     *string    `json:"notes,omitempty"`
	LineItems []CreateInvoiceLineParams `json:"line_items,omitempty"`
}

// ApplyDebitNoteParams contains parameters for applying a debit note to a bill.
type ApplyDebitNoteParams struct {
	BillID string `json:"bill_id"`
	Amount int64  `json:"amount"`
}

// List returns a paginated list of debit notes.
func (s *DebitNotesService) List(ctx context.Context, params *DebitNoteListParams) (*ListResponse[DebitNote], error) {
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
	path := addQueryParams("/debit-notes", p)

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[DebitNote]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a single debit note by ID.
func (s *DebitNotesService) Get(ctx context.Context, id string) (*DebitNote, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/debit-notes/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		DebitNote DebitNote `json:"debit_note"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp.DebitNote, nil
}

// Create creates a new debit note.
func (s *DebitNotesService) Create(ctx context.Context, params *CreateDebitNoteParams) (*DebitNote, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/debit-notes", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		DebitNote DebitNote `json:"debit_note"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp.DebitNote, nil
}

// Update updates an existing debit note.
func (s *DebitNotesService) Update(ctx context.Context, id string, params *UpdateDebitNoteParams) (*DebitNote, error) {
	req, err := s.client.newRequest(ctx, http.MethodPut, fmt.Sprintf("/debit-notes/%s", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		DebitNote DebitNote `json:"debit_note"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp.DebitNote, nil
}

// Delete deletes a debit note by ID.
func (s *DebitNotesService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/debit-notes/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}

// Send sends a debit note to the contact.
func (s *DebitNotesService) Send(ctx context.Context, id string) (*DebitNote, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/debit-notes/%s/send", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		DebitNote DebitNote `json:"debit_note"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp.DebitNote, nil
}

// Apply applies a debit note to a bill.
func (s *DebitNotesService) Apply(ctx context.Context, id string, params *ApplyDebitNoteParams) (*DebitNote, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/debit-notes/%s/apply", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		DebitNote DebitNote `json:"debit_note"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp.DebitNote, nil
}

// Void voids a debit note.
func (s *DebitNotesService) Void(ctx context.Context, id string) (*DebitNote, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/debit-notes/%s/void", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		DebitNote DebitNote `json:"debit_note"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp.DebitNote, nil
}
