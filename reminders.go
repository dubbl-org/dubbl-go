package dubbl

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// RemindersService handles communication with the reminders related endpoints.
type RemindersService struct {
	client *Client
}

// Reminder represents a reminder in the Dubbl system.

// CreateReminderParams contains parameters for creating a reminder.
type CreateReminderParams struct {
	Name       string          `json:"name"`
	Type       string          `json:"type"`
	Conditions json.RawMessage `json:"conditions"`
	IsActive   *bool           `json:"isActive,omitempty"`
}

// UpdateReminderParams contains parameters for updating a reminder.
type UpdateReminderParams struct {
	Name       *string         `json:"name,omitempty"`
	Type       *string         `json:"type,omitempty"`
	Conditions json.RawMessage `json:"conditions,omitempty"`
	IsActive   *bool           `json:"isActive,omitempty"`
}

// List returns a paginated list of reminders.
func (s *RemindersService) List(ctx context.Context, params *ListParams) (*ListResponse[Reminder], error) {
	path := "/reminders"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[Reminder]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a reminder by ID.
func (s *RemindersService) Get(ctx context.Context, id string) (*Reminder, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/reminders/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Reminder *Reminder `json:"reminder"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Reminder, nil
}

// Create creates a new reminder.
func (s *RemindersService) Create(ctx context.Context, params *CreateReminderParams) (*Reminder, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/reminders", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Reminder *Reminder `json:"reminder"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Reminder, nil
}

// Update updates an existing reminder.
func (s *RemindersService) Update(ctx context.Context, id string, params *UpdateReminderParams) (*Reminder, error) {
	req, err := s.client.newRequest(ctx, http.MethodPatch, fmt.Sprintf("/reminders/%s", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Reminder *Reminder `json:"reminder"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Reminder, nil
}

// Delete deletes a reminder by ID.
func (s *RemindersService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/reminders/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}
