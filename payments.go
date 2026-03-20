package dubbl

import (
	"context"
	"fmt"
	"net/http"
)

// PaymentsService handles communication with the payments related endpoints.
type PaymentsService struct {
	client *Client
}

// PaymentListParams are the parameters for listing payments.

// List returns a list of payments.
func (s *PaymentsService) List(ctx context.Context, params *PaymentListParams) (*ListResponse[Payment], error) {
	p := make(map[string]string)
	if params != nil {
		p = params.ListParams.toMap()
		if params.ContactID != nil {
			p["contactId"] = *params.ContactID
		}
		if params.InvoiceID != nil {
			p["invoiceId"] = *params.InvoiceID
		}
		if params.BillID != nil {
			p["billId"] = *params.BillID
		}
	}
	path := addQueryParams("/payments", p)

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[Payment]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a payment by ID.
func (s *PaymentsService) Get(ctx context.Context, id string) (*Payment, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/payments/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Payment *Payment `json:"payment"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Payment, nil
}

// Create creates a new payment.
func (s *PaymentsService) Create(ctx context.Context, params *CreatePaymentParams) (*Payment, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/payments", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Payment *Payment `json:"payment"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Payment, nil
}

// Delete deletes a payment by ID.
func (s *PaymentsService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/payments/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}
