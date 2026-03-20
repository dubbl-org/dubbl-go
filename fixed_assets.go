package dubbl

import (
	"context"
	"fmt"
	"net/http"
)

// FixedAssetsService handles communication with the fixed assets related endpoints.
type FixedAssetsService struct {
	client *Client
}

// FixedAsset represents a fixed asset in the Dubbl system.

// CreateFixedAssetParams contains parameters for creating a fixed asset.

// UpdateFixedAssetParams contains parameters for updating a fixed asset.

// DisposeAssetParams contains parameters for disposing of a fixed asset.
type DisposeAssetParams struct {
	DisposalDate   string `json:"disposalDate"`
	DisposalAmount int64  `json:"disposalAmount"`
	Method         string `json:"method"`
}

// List returns a paginated list of fixed assets.
func (s *FixedAssetsService) List(ctx context.Context, params *ListParams) (*ListResponse[FixedAsset], error) {
	path := "/fixed-assets"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[FixedAsset]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a fixed asset by ID.
func (s *FixedAssetsService) Get(ctx context.Context, id string) (*FixedAsset, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/fixed-assets/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		FixedAsset *FixedAsset `json:"fixedAsset"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.FixedAsset, nil
}

// Create creates a new fixed asset.
func (s *FixedAssetsService) Create(ctx context.Context, params *CreateFixedAssetParams) (*FixedAsset, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/fixed-assets", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		FixedAsset *FixedAsset `json:"fixedAsset"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.FixedAsset, nil
}

// Update updates an existing fixed asset.
func (s *FixedAssetsService) Update(ctx context.Context, id string, params *UpdateFixedAssetParams) (*FixedAsset, error) {
	req, err := s.client.newRequest(ctx, http.MethodPatch, fmt.Sprintf("/fixed-assets/%s", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		FixedAsset *FixedAsset `json:"fixedAsset"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.FixedAsset, nil
}

// Delete deletes a fixed asset by ID.
func (s *FixedAssetsService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/fixed-assets/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}

// Depreciate triggers depreciation for a fixed asset.
func (s *FixedAssetsService) Depreciate(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/fixed-assets/%s/depreciate", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}

// Dispose disposes of a fixed asset.
func (s *FixedAssetsService) Dispose(ctx context.Context, id string, params *DisposeAssetParams) error {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/fixed-assets/%s/dispose", id), params)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}

// RunDepreciation runs depreciation for all eligible fixed assets.
func (s *FixedAssetsService) RunDepreciation(ctx context.Context) error {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/fixed-assets/run-depreciation", nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}
