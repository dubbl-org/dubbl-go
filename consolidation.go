package dubbl

import (
	"context"
	"encoding/json"
	"net/http"
)

// ConsolidationService handles communication with the consolidation related endpoints.
type ConsolidationService struct {
	client *Client
}

// Get retrieves the consolidation report.
func (s *ConsolidationService) Get(ctx context.Context, params *ReportParams) (json.RawMessage, error) {
	path := "/consolidation"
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
