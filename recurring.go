package dubbl

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// RecurringService handles communication with the recurring transactions related endpoints.
type RecurringService struct {
	client *Client
}

// Recurring represents a recurring transaction in the Dubbl system.
type Recurring struct {
	ID           string          `json:"id"`
	Type         string          `json:"type,omitempty"`
	ContactID    string          `json:"contactId,omitempty"`
	Frequency    string          `json:"frequency,omitempty"`
	NextDate     string          `json:"nextDate,omitempty"`
	Amount       int64           `json:"amount,omitempty"`
	Description  string          `json:"description,omitempty"`
	CurrencyCode string          `json:"currencyCode,omitempty"`
	EndDate      string          `json:"endDate,omitempty"`
	Status       string          `json:"status,omitempty"`
	TemplateData json.RawMessage `json:"templateData,omitempty"`
	CreatedAt    string          `json:"createdAt,omitempty"`
	UpdatedAt    string          `json:"updatedAt,omitempty"`
}

// CreateRecurringParams contains parameters for creating a recurring transaction.
type CreateRecurringParams struct {
	Type         string          `json:"type"`
	ContactID    string          `json:"contactId"`
	Frequency    string          `json:"frequency"`
	NextDate     string          `json:"nextDate"`
	Amount       int64           `json:"amount"`
	Description  *string         `json:"description,omitempty"`
	CurrencyCode *string         `json:"currencyCode,omitempty"`
	EndDate      *string         `json:"endDate,omitempty"`
	TemplateData json.RawMessage `json:"templateData,omitempty"`
}

// UpdateRecurringParams contains parameters for updating a recurring transaction.
type UpdateRecurringParams struct {
	Type         *string         `json:"type,omitempty"`
	ContactID    *string         `json:"contactId,omitempty"`
	Frequency    *string         `json:"frequency,omitempty"`
	NextDate     *string         `json:"nextDate,omitempty"`
	Amount       *int64          `json:"amount,omitempty"`
	Description  *string         `json:"description,omitempty"`
	CurrencyCode *string         `json:"currencyCode,omitempty"`
	EndDate      *string         `json:"endDate,omitempty"`
	TemplateData json.RawMessage `json:"templateData,omitempty"`
}

// List returns a paginated list of recurring transactions.
func (s *RecurringService) List(ctx context.Context, params *ListParams) (*ListResponse[Recurring], error) {
	path := "/recurring"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[Recurring]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a recurring transaction by ID.
func (s *RecurringService) Get(ctx context.Context, id string) (*Recurring, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/recurring/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Recurring *Recurring `json:"recurring"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Recurring, nil
}

// Create creates a new recurring transaction.
func (s *RecurringService) Create(ctx context.Context, params *CreateRecurringParams) (*Recurring, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/recurring", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Recurring *Recurring `json:"recurring"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Recurring, nil
}

// Update updates an existing recurring transaction.
func (s *RecurringService) Update(ctx context.Context, id string, params *UpdateRecurringParams) (*Recurring, error) {
	req, err := s.client.newRequest(ctx, http.MethodPatch, fmt.Sprintf("/recurring/%s", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Recurring *Recurring `json:"recurring"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Recurring, nil
}

// Delete deletes a recurring transaction by ID.
func (s *RecurringService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/recurring/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}

// Pause pauses a recurring transaction.
func (s *RecurringService) Pause(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/recurring/%s/pause", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}

// Resume resumes a paused recurring transaction.
func (s *RecurringService) Resume(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/recurring/%s/resume", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}

// Preview returns a preview of the next occurrence of a recurring transaction.
func (s *RecurringService) Preview(ctx context.Context, id string) (json.RawMessage, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/recurring/%s/preview", id), nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}
