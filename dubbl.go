// Package dubbl provides a Go client for the Dubbl API.
//
// Usage:
//
//	client := dubbl.NewClient("dk_your_api_key",
//		dubbl.WithOrganizationID("org-uuid"),
//	)
//
//	invoices, err := client.Invoices.List(ctx, &dubbl.InvoiceListParams{
//		Status: dubbl.String("draft"),
//	})
package dubbl

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	defaultBaseURL = "https://dubbl.dev/api/v1"
	userAgent      = "dubbl-go/0.1.0"
)

// Client manages communication with the Dubbl API.
type Client struct {
	httpClient     *http.Client
	baseURL        string
	apiKey         string
	organizationID string
	userAgent      string

	// Services
	Accounts          *AccountsService
	Contacts          *ContactsService
	Invoices          *InvoicesService
	Bills             *BillsService
	Entries           *EntriesService
	Payments          *PaymentsService
	Quotes            *QuotesService
	CreditNotes       *CreditNotesService
	DebitNotes        *DebitNotesService
	TaxRates          *TaxRatesService
	Currencies        *CurrenciesService
	ExchangeRates     *ExchangeRatesService
	CostCenters       *CostCentersService
	BankAccounts      *BankAccountsService
	BankTransactions  *BankTransactionsService
	BankRules         *BankRulesService
	BankImports       *BankImportsService
	ScheduledPayments *ScheduledPaymentsService
	Inventory         *InventoryService
	Warehouses        *WarehousesService
	LandedCosts       *LandedCostsService
	Projects          *ProjectsService
	Payroll           *PayrollService
	CRM               *CRMService
	Reports           *ReportsService
	FixedAssets       *FixedAssetsService
	Budgets           *BudgetsService
	Recurring         *RecurringService
	AccrualSchedules  *AccrualSchedulesService
	Documents         *DocumentsService
	DocumentTemplates *DocumentTemplatesService
	Webhooks          *WebhooksService
	Organization      *OrganizationService
	Members           *MembersService
	Roles             *RolesService
	APIKeys           *APIKeysService
	AuditLog          *AuditLogService
	Bulk              *BulkService
	Export            *ExportService
	Trash             *TrashService
	Backups           *BackupsService
	Notifications     *NotificationsService
	Reminders         *RemindersService
	ApprovalWorkflows *ApprovalWorkflowsService
	ApprovalRequests  *ApprovalRequestsService
	Workflows         *WorkflowsService
	Integrations      *IntegrationsService
	FiscalYears       *FiscalYearsService
	PeriodLock        *PeriodLockService
	TaxPeriods        *TaxPeriodsService
	Portal            *PortalService
	Advisors          *AdvisorsService
	Consolidation     *ConsolidationService
	EmailConfig       *EmailConfigService
	Invitations       *InvitationsService
	InviteLinks       *InviteLinksService
	ReportSchedules   *ReportSchedulesService
}

// Option configures a Client.
type Option func(*Client)

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) {
		c.httpClient = httpClient
	}
}

// WithBaseURL sets a custom base URL (useful for self-hosted instances).
func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		c.baseURL = strings.TrimRight(baseURL, "/")
	}
}

// WithOrganizationID sets the organization ID for all requests.
func WithOrganizationID(orgID string) Option {
	return func(c *Client) {
		c.organizationID = orgID
	}
}

// WithUserAgent sets a custom user agent string.
func WithUserAgent(ua string) Option {
	return func(c *Client) {
		c.userAgent = ua
	}
}

// NewClient creates a new Dubbl API client.
func NewClient(apiKey string, opts ...Option) *Client {
	c := &Client{
		httpClient: &http.Client{Timeout: 30 * time.Second},
		baseURL:    defaultBaseURL,
		apiKey:     apiKey,
		userAgent:  userAgent,
	}

	for _, opt := range opts {
		opt(c)
	}

	c.Accounts = &AccountsService{client: c}
	c.Contacts = &ContactsService{client: c}
	c.Invoices = &InvoicesService{client: c}
	c.Bills = &BillsService{client: c}
	c.Entries = &EntriesService{client: c}
	c.Payments = &PaymentsService{client: c}
	c.Quotes = &QuotesService{client: c}
	c.CreditNotes = &CreditNotesService{client: c}
	c.DebitNotes = &DebitNotesService{client: c}
	c.TaxRates = &TaxRatesService{client: c}
	c.Currencies = &CurrenciesService{client: c}
	c.ExchangeRates = &ExchangeRatesService{client: c}
	c.CostCenters = &CostCentersService{client: c}
	c.BankAccounts = &BankAccountsService{client: c}
	c.BankTransactions = &BankTransactionsService{client: c}
	c.BankRules = &BankRulesService{client: c}
	c.BankImports = &BankImportsService{client: c}
	c.ScheduledPayments = &ScheduledPaymentsService{client: c}
	c.Inventory = &InventoryService{client: c}
	c.Warehouses = &WarehousesService{client: c}
	c.LandedCosts = &LandedCostsService{client: c}
	c.Projects = &ProjectsService{client: c}
	c.Payroll = &PayrollService{client: c}
	c.CRM = &CRMService{client: c}
	c.Reports = &ReportsService{client: c}
	c.FixedAssets = &FixedAssetsService{client: c}
	c.Budgets = &BudgetsService{client: c}
	c.Recurring = &RecurringService{client: c}
	c.AccrualSchedules = &AccrualSchedulesService{client: c}
	c.Documents = &DocumentsService{client: c}
	c.DocumentTemplates = &DocumentTemplatesService{client: c}
	c.Webhooks = &WebhooksService{client: c}
	c.Organization = &OrganizationService{client: c}
	c.Members = &MembersService{client: c}
	c.Roles = &RolesService{client: c}
	c.APIKeys = &APIKeysService{client: c}
	c.AuditLog = &AuditLogService{client: c}
	c.Bulk = &BulkService{client: c}
	c.Export = &ExportService{client: c}
	c.Trash = &TrashService{client: c}
	c.Backups = &BackupsService{client: c}
	c.Notifications = &NotificationsService{client: c}
	c.Reminders = &RemindersService{client: c}
	c.ApprovalWorkflows = &ApprovalWorkflowsService{client: c}
	c.ApprovalRequests = &ApprovalRequestsService{client: c}
	c.Workflows = &WorkflowsService{client: c}
	c.Integrations = &IntegrationsService{client: c}
	c.FiscalYears = &FiscalYearsService{client: c}
	c.PeriodLock = &PeriodLockService{client: c}
	c.TaxPeriods = &TaxPeriodsService{client: c}
	c.Portal = &PortalService{client: c}
	c.Advisors = &AdvisorsService{client: c}
	c.Consolidation = &ConsolidationService{client: c}
	c.EmailConfig = &EmailConfigService{client: c}
	c.Invitations = &InvitationsService{client: c}
	c.InviteLinks = &InviteLinksService{client: c}
	c.ReportSchedules = &ReportSchedulesService{client: c}

	return c
}

// SetOrganizationID updates the organization ID for subsequent requests.
func (c *Client) SetOrganizationID(orgID string) {
	c.organizationID = orgID
}

// newRequest creates an HTTP request with proper headers.
func (c *Client) newRequest(ctx context.Context, method, path string, body any) (*http.Request, error) {
	var bodyReader io.Reader
	var contentType string
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshaling request body: %w", err)
		}
		bodyReader = bytes.NewReader(b)
		contentType = "application/json"
	}

	return c.newRequestWithBody(ctx, method, path, bodyReader, contentType)
}

func (c *Client) newRequestWithBody(ctx context.Context, method, path string, body io.Reader, contentType string) (*http.Request, error) {
	u := c.baseURL + path

	req, err := http.NewRequestWithContext(ctx, method, u, body)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("User-Agent", c.userAgent)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if c.organizationID != "" {
		req.Header.Set("x-organization-id", c.organizationID)
	}

	return req, nil
}

// do executes an HTTP request and decodes the JSON response into v.
func (c *Client) do(req *http.Request, v any) error {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return parseError(resp)
	}

	if v != nil {
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Errorf("reading response body: %w", err)
		}
		if err := json.Unmarshal(body, v); err != nil {
			return fmt.Errorf("decoding response: %w", err)
		}
	}

	return nil
}

// doRaw executes an HTTP request and returns the raw response body.
func (c *Client) doRaw(req *http.Request) ([]byte, error) {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, parseError(resp)
	}

	return io.ReadAll(resp.Body)
}

// addQueryParams encodes query parameters from a map and appends to a path.
func addQueryParams(path string, params map[string]string) string {
	if len(params) == 0 {
		return path
	}
	v := url.Values{}
	for key, val := range params {
		if val != "" {
			v.Set(key, val)
		}
	}
	encoded := v.Encode()
	if encoded == "" {
		return path
	}
	return path + "?" + encoded
}

// Helper functions for optional parameters.

// String returns a pointer to the given string.
func String(v string) *string { return &v }

// Int returns a pointer to the given int.
func Int(v int) *int { return &v }

// Int64 returns a pointer to the given int64.
func Int64(v int64) *int64 { return &v }

// Float64 returns a pointer to the given float64.
func Float64(v float64) *float64 { return &v }

// Bool returns a pointer to the given bool.
func Bool(v bool) *bool { return &v }
