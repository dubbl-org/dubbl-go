package dubbl

import (
	"context"
	"fmt"
	"net/http"
)

// InventoryService handles communication with the inventory related endpoints.
type InventoryService struct {
	client *Client
}

// InventoryItem represents an inventory item in the Dubbl system.
type InventoryItem struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	SKU             string `json:"sku"`
	Description     string `json:"description,omitempty"`
	CategoryID      string `json:"categoryId,omitempty"`
	Type            string `json:"type,omitempty"`
	CostPrice       int64  `json:"costPrice"`
	SalePrice       int64  `json:"salePrice"`
	TrackInventory  bool   `json:"trackInventory"`
	ReorderPoint    int    `json:"reorderPoint"`
	ReorderQuantity int    `json:"reorderQuantity"`
	IsActive        bool   `json:"isActive"`
	CreatedAt       string `json:"createdAt"`
	UpdatedAt       string `json:"updatedAt"`
}

// InventoryCategory represents an inventory category.
type InventoryCategory struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	ParentID    *string `json:"parentId"`
	CreatedAt   string  `json:"createdAt"`
}

// AssemblyOrder represents an assembly order.
type AssemblyOrder struct {
	ID        string `json:"id"`
	ItemID    string `json:"itemId"`
	Quantity  int    `json:"quantity"`
	Status    string `json:"status"`
	Date      string `json:"date"`
	CreatedAt string `json:"createdAt"`
}

// BOMComponent represents a bill of materials component.
type BOMComponent struct {
	ID              string `json:"id"`
	ParentItemID    string `json:"parentItemId"`
	ComponentItemID string `json:"componentItemId"`
	Quantity        int    `json:"quantity"`
}

// InventoryTransfer represents an inventory transfer between warehouses.
type InventoryTransfer struct {
	ID              string  `json:"id"`
	FromWarehouseID string  `json:"fromWarehouseId"`
	ToWarehouseID   string  `json:"toWarehouseId"`
	ItemID          string  `json:"itemId"`
	Quantity        int     `json:"quantity"`
	Status          string  `json:"status"`
	Date            string  `json:"date"`
	Notes           *string `json:"notes"`
	CreatedAt       string  `json:"createdAt"`
}

// StockTake represents a stock take.
type StockTake struct {
	ID          string `json:"id"`
	WarehouseID string `json:"warehouseId"`
	Status      string `json:"status"`
	Date        string `json:"date"`
	CreatedAt   string `json:"createdAt"`
}

// InventoryListParams are the parameters for listing inventory items.
type InventoryListParams struct {
	ListParams

	// CategoryID filters items by category.
	CategoryID *string `json:"categoryId,omitempty"`
}

func (p *InventoryListParams) toMap() map[string]string {
	m := map[string]string{}
	if p == nil {
		return m
	}
	m = p.ListParams.toMap()
	if p.CategoryID != nil {
		m["categoryId"] = *p.CategoryID
	}
	return m
}

// CreateInventoryItemParams are the parameters for creating an inventory item.
type CreateInventoryItemParams struct {
	Name           string  `json:"name"`
	SKU            string  `json:"sku"`
	Description    *string `json:"description,omitempty"`
	CategoryID     *string `json:"categoryId,omitempty"`
	Type           *string `json:"type,omitempty"`
	CostPrice      *int64  `json:"costPrice,omitempty"`
	SalePrice      *int64  `json:"salePrice,omitempty"`
	TrackInventory *bool   `json:"trackInventory,omitempty"`
}

// UpdateInventoryItemParams are the parameters for updating an inventory item.
type UpdateInventoryItemParams struct {
	Name           *string `json:"name,omitempty"`
	SKU            *string `json:"sku,omitempty"`
	Description    *string `json:"description,omitempty"`
	CategoryID     *string `json:"categoryId,omitempty"`
	Type           *string `json:"type,omitempty"`
	CostPrice      *int64  `json:"costPrice,omitempty"`
	SalePrice      *int64  `json:"salePrice,omitempty"`
	TrackInventory *bool   `json:"trackInventory,omitempty"`
}

// CreateInventoryCategoryParams are the parameters for creating an inventory category.
type CreateInventoryCategoryParams struct {
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	ParentID    *string `json:"parentId,omitempty"`
}

// CreateAssemblyOrderParams are the parameters for creating an assembly order.
type CreateAssemblyOrderParams struct {
	ItemID   string `json:"itemId"`
	Quantity int    `json:"quantity"`
	Date     string `json:"date"`
}

// CreateBOMComponentParams are the parameters for creating a BOM component.
type CreateBOMComponentParams struct {
	ParentItemID    string `json:"parentItemId"`
	ComponentItemID string `json:"componentItemId"`
	Quantity        int    `json:"quantity"`
}

// CreateInventoryTransferParams are the parameters for creating an inventory transfer.
type CreateInventoryTransferParams struct {
	FromWarehouseID string  `json:"fromWarehouseId"`
	ToWarehouseID   string  `json:"toWarehouseId"`
	ItemID          string  `json:"itemId"`
	Quantity        int     `json:"quantity"`
	Date            string  `json:"date"`
	Notes           *string `json:"notes,omitempty"`
}

// CreateStockTakeParams are the parameters for creating a stock take.
type CreateStockTakeParams struct {
	WarehouseID string `json:"warehouseId"`
	Date        string `json:"date"`
}

// List returns a list of inventory items.
func (s *InventoryService) List(ctx context.Context, params *InventoryListParams) (*ListResponse[InventoryItem], error) {
	path := "/inventory"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[InventoryItem]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves an inventory item by ID.
func (s *InventoryService) Get(ctx context.Context, id string) (*InventoryItem, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/inventory/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Item *InventoryItem `json:"item"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Item, nil
}

// Create creates a new inventory item.
func (s *InventoryService) Create(ctx context.Context, params *CreateInventoryItemParams) (*InventoryItem, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/inventory", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Item *InventoryItem `json:"item"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Item, nil
}

// Update updates an existing inventory item.
func (s *InventoryService) Update(ctx context.Context, id string, params *UpdateInventoryItemParams) (*InventoryItem, error) {
	req, err := s.client.newRequest(ctx, http.MethodPatch, fmt.Sprintf("/inventory/%s", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Item *InventoryItem `json:"item"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Item, nil
}

// Delete deletes an inventory item by ID.
func (s *InventoryService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/inventory/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}

// ListCategories returns a list of inventory categories.
func (s *InventoryService) ListCategories(ctx context.Context, params *ListParams) (*ListResponse[InventoryCategory], error) {
	path := "/inventory/categories"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[InventoryCategory]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateCategory creates a new inventory category.
func (s *InventoryService) CreateCategory(ctx context.Context, params *CreateInventoryCategoryParams) (*InventoryCategory, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/inventory/categories", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Category *InventoryCategory `json:"category"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Category, nil
}

// ListAssemblyOrders returns a list of assembly orders.
func (s *InventoryService) ListAssemblyOrders(ctx context.Context, params *ListParams) (*ListResponse[AssemblyOrder], error) {
	path := "/inventory/assembly-orders"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[AssemblyOrder]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateAssemblyOrder creates a new assembly order.
func (s *InventoryService) CreateAssemblyOrder(ctx context.Context, params *CreateAssemblyOrderParams) (*AssemblyOrder, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/inventory/assembly-orders", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		AssemblyOrder *AssemblyOrder `json:"assemblyOrder"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.AssemblyOrder, nil
}

// ListBOM returns a list of BOM components for an item.
func (s *InventoryService) ListBOM(ctx context.Context, itemID string) (*ListResponse[BOMComponent], error) {
	path := addQueryParams("/inventory/bom", map[string]string{"itemId": itemID})

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[BOMComponent]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateBOM creates a new BOM component.
func (s *InventoryService) CreateBOM(ctx context.Context, params *CreateBOMComponentParams) (*BOMComponent, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/inventory/bom", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		BOMComponent *BOMComponent `json:"bomComponent"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.BOMComponent, nil
}

// ListTransfers returns a list of inventory transfers.
func (s *InventoryService) ListTransfers(ctx context.Context, params *ListParams) (*ListResponse[InventoryTransfer], error) {
	path := "/inventory/transfers"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[InventoryTransfer]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateTransfer creates a new inventory transfer.
func (s *InventoryService) CreateTransfer(ctx context.Context, params *CreateInventoryTransferParams) (*InventoryTransfer, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/inventory/transfers", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Transfer *InventoryTransfer `json:"transfer"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Transfer, nil
}

// ListStockTakes returns a list of stock takes.
func (s *InventoryService) ListStockTakes(ctx context.Context, params *ListParams) (*ListResponse[StockTake], error) {
	path := "/inventory/stock-takes"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[StockTake]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateStockTake creates a new stock take.
func (s *InventoryService) CreateStockTake(ctx context.Context, params *CreateStockTakeParams) (*StockTake, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/inventory/stock-takes", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		StockTake *StockTake `json:"stockTake"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.StockTake, nil
}
