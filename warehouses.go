package dubbl

import (
	"context"
	"fmt"
	"net/http"
)

// WarehousesService handles communication with the warehouses related endpoints.
type WarehousesService struct {
	client *Client
}

// Warehouse represents a warehouse in the Dubbl system.
type Warehouse struct {
	ID        string   `json:"id"`
	Name      string   `json:"name,omitempty"`
	Code      string   `json:"code,omitempty"`
	Address   *Address `json:"address,omitempty"`
	IsActive  bool     `json:"is_active,omitempty"`
	CreatedAt string   `json:"created_at,omitempty"`
}

// StockLevel represents the stock level for an item in a warehouse.
type StockLevel struct {
	ItemID       string `json:"item_id,omitempty"`
	ItemName     string `json:"item_name,omitempty"`
	SKU          string `json:"sku,omitempty"`
	Quantity     int    `json:"quantity,omitempty"`
	ReorderPoint int    `json:"reorder_point,omitempty"`
}

// CreateWarehouseParams are the parameters for creating a warehouse.
type CreateWarehouseParams struct {
	Name    string   `json:"name"`
	Code    string   `json:"code"`
	Address *Address `json:"address,omitempty"`
}

// UpdateWarehouseParams are the parameters for updating a warehouse.
type UpdateWarehouseParams struct {
	Name    *string  `json:"name,omitempty"`
	Code    *string  `json:"code,omitempty"`
	Address *Address `json:"address,omitempty"`
}

// List returns a list of warehouses.
func (s *WarehousesService) List(ctx context.Context, params *ListParams) (*ListResponse[Warehouse], error) {
	path := "/warehouses"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[Warehouse]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a warehouse by ID.
func (s *WarehousesService) Get(ctx context.Context, id string) (*Warehouse, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/warehouses/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Warehouse *Warehouse `json:"warehouse"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Warehouse, nil
}

// Create creates a new warehouse.
func (s *WarehousesService) Create(ctx context.Context, params *CreateWarehouseParams) (*Warehouse, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/warehouses", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Warehouse *Warehouse `json:"warehouse"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Warehouse, nil
}

// Update updates an existing warehouse.
func (s *WarehousesService) Update(ctx context.Context, id string, params *UpdateWarehouseParams) (*Warehouse, error) {
	req, err := s.client.newRequest(ctx, http.MethodPatch, fmt.Sprintf("/warehouses/%s", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Warehouse *Warehouse `json:"warehouse"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Warehouse, nil
}

// Delete deletes a warehouse by ID.
func (s *WarehousesService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/warehouses/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}

// GetStockLevels returns the stock levels for a warehouse.
func (s *WarehousesService) GetStockLevels(ctx context.Context, warehouseID string, params *ListParams) (*ListResponse[StockLevel], error) {
	path := fmt.Sprintf("/warehouses/%s/stock", warehouseID)
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[StockLevel]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
