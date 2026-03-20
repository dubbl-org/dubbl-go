package dubbl

import (
	"context"
	"fmt"
	"net/http"
)

// BillsService handles communication with the bills related endpoints.
type BillsService struct {
	client *Client
}

// BillResponse represents the API response for a single bill.
type BillResponse struct {
	Bill     *Bill     `json:"bill"`
	Payments []Payment `json:"payments"`
}

// List returns a list of bills.
func (s *BillsService) List(ctx context.Context, params *BillListParams) (*ListResponse[Bill], error) {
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
	path := addQueryParams("/bills", p)

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[Bill]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a bill by ID, including associated payments.
func (s *BillsService) Get(ctx context.Context, id string) (*BillResponse, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/bills/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp BillResponse
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Create creates a new bill.
func (s *BillsService) Create(ctx context.Context, params *CreateBillParams) (*Bill, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/bills", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Bill *Bill `json:"bill"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Bill, nil
}

// Update updates an existing bill.
func (s *BillsService) Update(ctx context.Context, id string, params *UpdateBillParams) (*Bill, error) {
	req, err := s.client.newRequest(ctx, http.MethodPatch, fmt.Sprintf("/bills/%s", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Bill *Bill `json:"bill"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Bill, nil
}

// Delete deletes a bill by ID.
func (s *BillsService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/bills/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}

// Approve approves a bill.
func (s *BillsService) Approve(ctx context.Context, id string) (*Bill, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/bills/%s/approve", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Bill *Bill `json:"bill"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Bill, nil
}

// Receive marks a bill as received.
func (s *BillsService) Receive(ctx context.Context, id string) (*Bill, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/bills/%s/receive", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Bill *Bill `json:"bill"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Bill, nil
}

// Reject rejects a bill.
func (s *BillsService) Reject(ctx context.Context, id string) (*Bill, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/bills/%s/reject", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Bill *Bill `json:"bill"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Bill, nil
}

// MarkPaid marks a bill as paid.
func (s *BillsService) MarkPaid(ctx context.Context, id string) (*Bill, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/bills/%s/pay", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Bill *Bill `json:"bill"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Bill, nil
}

// Void voids a bill.
func (s *BillsService) Void(ctx context.Context, id string) (*Bill, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/bills/%s/void", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Bill *Bill `json:"bill"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Bill, nil
}
