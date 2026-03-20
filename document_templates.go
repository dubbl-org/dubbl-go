package dubbl

import (
	"context"
	"fmt"
	"net/http"
)

// DocumentTemplatesService handles communication with the document templates related endpoints.
type DocumentTemplatesService struct {
	client *Client
}

// DocumentTemplate represents a document template in the Dubbl system.
type DocumentTemplate struct {
	ID        string `json:"id"`
	Name      string `json:"name,omitempty"`
	Type      string `json:"type,omitempty"`
	Content   string `json:"content,omitempty"`
	IsDefault bool   `json:"isDefault,omitempty"`
	CreatedAt string `json:"createdAt,omitempty"`
}

// CreateDocumentTemplateParams contains parameters for creating a document template.
type CreateDocumentTemplateParams struct {
	Name      string `json:"name"`
	Type      string `json:"type"`
	Content   string `json:"content"`
	IsDefault *bool  `json:"isDefault,omitempty"`
}

// UpdateDocumentTemplateParams contains parameters for updating a document template.
type UpdateDocumentTemplateParams struct {
	Name      *string `json:"name,omitempty"`
	Type      *string `json:"type,omitempty"`
	Content   *string `json:"content,omitempty"`
	IsDefault *bool   `json:"isDefault,omitempty"`
}

// List returns a paginated list of document templates.
func (s *DocumentTemplatesService) List(ctx context.Context, params *ListParams) (*ListResponse[DocumentTemplate], error) {
	path := "/document-templates"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[DocumentTemplate]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a document template by ID.
func (s *DocumentTemplatesService) Get(ctx context.Context, id string) (*DocumentTemplate, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/document-templates/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		DocumentTemplate *DocumentTemplate `json:"documentTemplate"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.DocumentTemplate, nil
}

// Create creates a new document template.
func (s *DocumentTemplatesService) Create(ctx context.Context, params *CreateDocumentTemplateParams) (*DocumentTemplate, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/document-templates", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		DocumentTemplate *DocumentTemplate `json:"documentTemplate"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.DocumentTemplate, nil
}

// Update updates an existing document template.
func (s *DocumentTemplatesService) Update(ctx context.Context, id string, params *UpdateDocumentTemplateParams) (*DocumentTemplate, error) {
	req, err := s.client.newRequest(ctx, http.MethodPatch, fmt.Sprintf("/document-templates/%s", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		DocumentTemplate *DocumentTemplate `json:"documentTemplate"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.DocumentTemplate, nil
}

// Delete deletes a document template by ID.
func (s *DocumentTemplatesService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/document-templates/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}
