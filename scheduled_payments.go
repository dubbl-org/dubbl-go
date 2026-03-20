package dubbl

import (
	"context"
	"fmt"
	"net/http"
)

// ScheduledPaymentsService handles communication with the scheduled payments related endpoints.
type ScheduledPaymentsService struct {
	client *Client
}

// CreateScheduledPaymentParams are the parameters for creating a scheduled payment.
type CreateScheduledPaymentParams struct {
	BankAccountID string  `json:"bankAccountId"`
	ContactID     *string `json:"contactId,omitempty"`
	Amount        int64   `json:"amount"`
	Frequency     string  `json:"frequency"`
	NextDate      string  `json:"nextDate"`
	EndDate       *string `json:"endDate,omitempty"`
	Description   *string `json:"description,omitempty"`
}

// UpdateScheduledPaymentParams are the parameters for updating a scheduled payment.
type UpdateScheduledPaymentParams struct {
	BankAccountID *string `json:"bankAccountId,omitempty"`
	ContactID     *string `json:"contactId,omitempty"`
	Amount        *int64  `json:"amount,omitempty"`
	Frequency     *string `json:"frequency,omitempty"`
	NextDate      *string `json:"nextDate,omitempty"`
	EndDate       *string `json:"endDate,omitempty"`
	Description   *string `json:"description,omitempty"`
}

// List returns a list of scheduled payments.
func (s *ScheduledPaymentsService) List(ctx context.Context, params *ListParams) (*ListResponse[ScheduledPayment], error) {
	path := "/scheduled-payments"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[ScheduledPayment]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a scheduled payment by ID.
func (s *ScheduledPaymentsService) Get(ctx context.Context, id string) (*ScheduledPayment, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/scheduled-payments/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		ScheduledPayment *ScheduledPayment `json:"scheduledPayment"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.ScheduledPayment, nil
}

// Create creates a new scheduled payment.
func (s *ScheduledPaymentsService) Create(ctx context.Context, params *CreateScheduledPaymentParams) (*ScheduledPayment, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/scheduled-payments", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		ScheduledPayment *ScheduledPayment `json:"scheduledPayment"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.ScheduledPayment, nil
}

// Update updates an existing scheduled payment.
func (s *ScheduledPaymentsService) Update(ctx context.Context, id string, params *UpdateScheduledPaymentParams) (*ScheduledPayment, error) {
	req, err := s.client.newRequest(ctx, http.MethodPatch, fmt.Sprintf("/scheduled-payments/%s", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		ScheduledPayment *ScheduledPayment `json:"scheduledPayment"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.ScheduledPayment, nil
}

// Delete deletes a scheduled payment by ID.
func (s *ScheduledPaymentsService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/scheduled-payments/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}

// Process processes a scheduled payment immediately.
func (s *ScheduledPaymentsService) Process(ctx context.Context, id string) (*ScheduledPayment, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/scheduled-payments/%s/process", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		ScheduledPayment *ScheduledPayment `json:"scheduledPayment"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.ScheduledPayment, nil
}
