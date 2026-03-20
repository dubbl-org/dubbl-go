package dubbl

import (
	"context"
	"net/http"
)

// ExportService handles communication with the export related endpoints.
type ExportService struct {
	client *Client
}

// ExportParams contains parameters for exporting data.
type ExportParams struct {
	Type   string  `json:"type"`
	Format string  `json:"format"`
	From   *string `json:"from,omitempty"`
	To     *string `json:"to,omitempty"`
}

func (p *ExportParams) toMap() map[string]string {
	m := make(map[string]string)
	if p == nil {
		return m
	}
	m["type"] = p.Type
	m["format"] = p.Format
	if p.From != nil {
		m["from"] = *p.From
	}
	if p.To != nil {
		m["to"] = *p.To
	}
	return m
}

// Export exports data in the specified format and returns the raw bytes.
func (s *ExportService) Export(ctx context.Context, params *ExportParams) ([]byte, error) {
	path := "/export"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	return s.client.doRaw(req)
}
