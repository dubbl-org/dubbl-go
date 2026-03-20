package dubbl

import (
	"context"
	"fmt"
	"net/http"
)

// EntriesService handles communication with the journal entries related endpoints.
type EntriesService struct {
	client *Client
}

// UpdateEntryParams are the parameters for updating a journal entry.
type UpdateEntryParams struct {
	Date         *string                 `json:"date,omitempty"`
	Description  *string                 `json:"description,omitempty"`
	Reference    *string                 `json:"reference,omitempty"`
	FiscalYearID *string                 `json:"fiscalYearId,omitempty"`
	Lines        []CreateEntryLineParams `json:"lines,omitempty"`
}

// EntryResponse represents the API response for a single journal entry.
type EntryResponse struct {
	Entry JournalEntry  `json:"entry"`
	Lines []JournalLine `json:"lines"`
}

// List returns a list of journal entries.
func (s *EntriesService) List(ctx context.Context, params *EntryListParams) (*ListResponse[JournalEntry], error) {
	p := make(map[string]string)
	if params != nil {
		p = params.ListParams.toMap()
		if params.Status != nil {
			p["status"] = *params.Status
		}
	}
	path := addQueryParams("/entries", p)

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[JournalEntry]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a journal entry by ID, including its lines.
func (s *EntriesService) Get(ctx context.Context, id string) (*EntryResponse, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/entries/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp EntryResponse
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Create creates a new journal entry.
func (s *EntriesService) Create(ctx context.Context, params *CreateEntryParams) (*JournalEntry, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/entries", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Entry *JournalEntry `json:"entry"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Entry, nil
}

// Update updates an existing journal entry.
func (s *EntriesService) Update(ctx context.Context, id string, params *UpdateEntryParams) (*JournalEntry, error) {
	req, err := s.client.newRequest(ctx, http.MethodPatch, fmt.Sprintf("/entries/%s", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Entry *JournalEntry `json:"entry"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Entry, nil
}

// Delete deletes a journal entry by ID.
func (s *EntriesService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/entries/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}

// Post posts a journal entry, making it final.
func (s *EntriesService) Post(ctx context.Context, id string) (*JournalEntry, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/entries/%s/post", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Entry *JournalEntry `json:"entry"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Entry, nil
}

// Void voids a journal entry.
func (s *EntriesService) Void(ctx context.Context, id string) (*JournalEntry, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/entries/%s/void", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Entry *JournalEntry `json:"entry"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Entry, nil
}
