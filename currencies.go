package dubbl

import (
	"context"
	"net/http"
)

// CurrenciesService handles communication with the currency related endpoints.
type CurrenciesService struct {
	client *Client
}

// List returns all available currencies.
func (s *CurrenciesService) List(ctx context.Context) ([]Currency, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, "/currencies", nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Data []Currency `json:"data"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}
