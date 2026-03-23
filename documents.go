package dubbl

import (
	"context"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"path/filepath"
)

// DocumentsService handles communication with the documents related endpoints.
type DocumentsService struct {
	client *Client
}

// Document represents a document in the Dubbl system.

// UploadDocumentParams are the parameters for uploading a document.
type UploadDocumentParams struct {
	File          io.Reader
	FileName      string
	Name          *string
	ContentType   *string
	EntityType    *string
	EntityID      *string
	FileFieldName *string
}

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

// Upload uploads a document using multipart/form-data.
func (s *DocumentsService) Upload(ctx context.Context, params *UploadDocumentParams) (*Document, error) {
	if params == nil {
		return nil, fmt.Errorf("upload params are required")
	}
	if params.File == nil {
		return nil, fmt.Errorf("upload file is required")
	}
	if params.FileName == "" {
		return nil, fmt.Errorf("upload file name is required")
	}

	pr, pw := io.Pipe()
	writer := multipart.NewWriter(pw)

	req, err := s.client.newRequestWithBody(ctx, http.MethodPost, "/documents", pr, writer.FormDataContentType())
	if err != nil {
		_ = pr.Close()
		_ = pw.Close()
		return nil, err
	}

	go func() {
		if err := writeUploadDocumentPayload(writer, params); err != nil {
			_ = pw.CloseWithError(err)
			return
		}
		_ = pw.Close()
	}()

	var resp struct {
		Document *Document `json:"document"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Document, nil
}

func writeUploadDocumentPayload(writer *multipart.Writer, params *UploadDocumentParams) error {
	if params.Name != nil {
		if err := writer.WriteField("name", *params.Name); err != nil {
			return fmt.Errorf("writing document name: %w", err)
		}
	}
	if params.EntityType != nil {
		if err := writer.WriteField("entityType", *params.EntityType); err != nil {
			return fmt.Errorf("writing document entity type: %w", err)
		}
	}
	if params.EntityID != nil {
		if err := writer.WriteField("entityId", *params.EntityID); err != nil {
			return fmt.Errorf("writing document entity ID: %w", err)
		}
	}

	fieldName := "file"
	if params.FileFieldName != nil && *params.FileFieldName != "" {
		fieldName = *params.FileFieldName
	}

	fileHeader := textproto.MIMEHeader{}
	fileHeader.Set("Content-Disposition", mime.FormatMediaType("form-data", map[string]string{
		"name":     fieldName,
		"filename": params.FileName,
	}))
	fileHeader.Set("Content-Type", uploadDocumentContentType(params))

	part, err := writer.CreatePart(fileHeader)
	if err != nil {
		return fmt.Errorf("creating document file part: %w", err)
	}
	if _, err := io.Copy(part, params.File); err != nil {
		return fmt.Errorf("copying document file: %w", err)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("closing multipart writer: %w", err)
	}
	return nil
}

func uploadDocumentContentType(params *UploadDocumentParams) string {
	if params.ContentType != nil && *params.ContentType != "" {
		return *params.ContentType
	}
	if contentType := mime.TypeByExtension(filepath.Ext(params.FileName)); contentType != "" {
		return contentType
	}
	return "application/octet-stream"
}
