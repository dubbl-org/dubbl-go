package dubbl

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// BankRulesService handles communication with the bank rules related endpoints.
type BankRulesService struct {
	client *Client
}

// CreateBankRuleParams are the parameters for creating a bank rule.
type CreateBankRuleParams struct {
	Name       string          `json:"name"`
	Conditions json.RawMessage `json:"conditions"`
	Actions    json.RawMessage `json:"actions"`
	Priority   *int            `json:"priority,omitempty"`
}

// UpdateBankRuleParams are the parameters for updating a bank rule.
type UpdateBankRuleParams struct {
	Name       *string          `json:"name,omitempty"`
	Conditions *json.RawMessage `json:"conditions,omitempty"`
	Actions    *json.RawMessage `json:"actions,omitempty"`
	Priority   *int             `json:"priority,omitempty"`
}

// List returns a list of bank rules.
func (s *BankRulesService) List(ctx context.Context, params *ListParams) (*ListResponse[BankRule], error) {
	path := "/bank-rules"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[BankRule]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a bank rule by ID.
func (s *BankRulesService) Get(ctx context.Context, id string) (*BankRule, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/bank-rules/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		BankRule *BankRule `json:"bankRule"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.BankRule, nil
}

// Create creates a new bank rule.
func (s *BankRulesService) Create(ctx context.Context, params *CreateBankRuleParams) (*BankRule, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/bank-rules", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		BankRule *BankRule `json:"bankRule"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.BankRule, nil
}

// Update updates an existing bank rule.
func (s *BankRulesService) Update(ctx context.Context, id string, params *UpdateBankRuleParams) (*BankRule, error) {
	req, err := s.client.newRequest(ctx, http.MethodPatch, fmt.Sprintf("/bank-rules/%s", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		BankRule *BankRule `json:"bankRule"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.BankRule, nil
}

// Delete deletes a bank rule by ID.
func (s *BankRulesService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/bank-rules/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}

// GetSuggestions returns bank rule suggestions for a given transaction.
func (s *BankRulesService) GetSuggestions(ctx context.Context, transactionID string) ([]BankRule, error) {
	path := addQueryParams("/bank-rules/suggestions", map[string]string{
		"transactionId": transactionID,
	})

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		BankRules []BankRule `json:"bankRules"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.BankRules, nil
}
