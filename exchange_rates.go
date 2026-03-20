package dubbl

import (
	"context"
	"fmt"
	"net/http"
)

// ExchangeRatesService handles communication with the exchange rate related endpoints.
type ExchangeRatesService struct {
	client *Client
}

// CreateExchangeRateParams contains parameters for creating an exchange rate.
type CreateExchangeRateParams struct {
	BaseCurrency   string `json:"base_currency"`
	TargetCurrency string `json:"target_currency"`
	Rate           int64  `json:"rate"`
	EffectiveDate  string `json:"effective_date"`
}

// List returns a paginated list of exchange rates.
func (s *ExchangeRatesService) List(ctx context.Context, params *ListParams) (*ListResponse[ExchangeRate], error) {
	p := make(map[string]string)
	if params != nil {
		p = params.toMap()
	}
	path := addQueryParams("/exchange-rates", p)

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[ExchangeRate]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a single exchange rate by ID.
func (s *ExchangeRatesService) Get(ctx context.Context, id string) (*ExchangeRate, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/exchange-rates/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		ExchangeRate ExchangeRate `json:"exchange_rate"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp.ExchangeRate, nil
}

// Create creates a new exchange rate.
func (s *ExchangeRatesService) Create(ctx context.Context, params *CreateExchangeRateParams) (*ExchangeRate, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/exchange-rates", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		ExchangeRate ExchangeRate `json:"exchange_rate"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp.ExchangeRate, nil
}

// Delete deletes an exchange rate by ID.
func (s *ExchangeRatesService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/exchange-rates/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}
