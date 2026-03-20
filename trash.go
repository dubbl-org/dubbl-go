package dubbl

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// TrashService handles communication with the trash related endpoints.
type TrashService struct {
	client *Client
}

// TrashListParams are the parameters for listing trashed items.
type TrashListParams struct {
	ListParams

	EntityType *string `json:"entityType,omitempty"`
}

func (p *TrashListParams) toMap() map[string]string {
	m := make(map[string]string)
	if p == nil {
		return m
	}
	for k, v := range p.ListParams.toMap() {
		m[k] = v
	}
	if p.EntityType != nil {
		m["entityType"] = *p.EntityType
	}
	return m
}

// List returns a list of trashed items.
func (s *TrashService) List(ctx context.Context, params *TrashListParams) (json.RawMessage, error) {
	path := "/trash"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// Restore restores a trashed item.
func (s *TrashService) Restore(ctx context.Context, entityType, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/trash/%s/%s/restore", entityType, id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}

// PermanentDelete permanently deletes a trashed item.
func (s *TrashService) PermanentDelete(ctx context.Context, entityType, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/trash/%s/%s", entityType, id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}
