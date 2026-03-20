package dubbl

import (
	"context"
	"fmt"
	"net/http"
)

// DocumentsService handles communication with the documents related endpoints.
// NOTE: File upload (multipart form data) is not implemented here and would
// require a separate upload method using multipart/form-data encoding.
type DocumentsService struct {
	client *Client
}

// Document represents a document in the Dubbl system.

// DocumentListParams are the parameters for listing documents.
type DocumentListParams struct {
	ListParams

	EntityType *string `json:"entityType,omitempty"`
	EntityID   *string `json:"entityId,omitempty"`
}

func (p *DocumentListParams) toMap() map[string]string {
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
	if p.EntityID != nil {
		m["entityId"] = *p.EntityID
	}
	return m
}

// List returns a paginated list of documents.
func (s *DocumentsService) List(ctx context.Context, params *DocumentListParams) (*ListResponse[Document], error) {
	path := "/documents"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[Document]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a document by ID.
func (s *DocumentsService) Get(ctx context.Context, id string) (*Document, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/documents/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Document *Document `json:"document"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Document, nil
}

// Delete deletes a document by ID.
func (s *DocumentsService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/documents/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}
