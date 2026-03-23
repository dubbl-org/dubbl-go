package dubbl

import (
	"encoding/json"
	"fmt"
)

// ---------- Pagination & List helpers ----------

// Pagination holds pagination metadata from list responses.
type Pagination struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"totalPages"`
}

// ListParams provides common query parameters for list endpoints.
type ListParams struct {
	Page      *int    `json:"page,omitempty"`
	Limit     *int    `json:"limit,omitempty"`
	SortBy    *string `json:"sortBy,omitempty"`
	SortOrder *string `json:"sortOrder,omitempty"`
	Search    *string `json:"search,omitempty"`
}

func (p *ListParams) toMap() map[string]string {
	m := map[string]string{}
	if p == nil {
		return m
	}
	if p.Page != nil {
		m["page"] = fmt.Sprintf("%d", *p.Page)
	}
	if p.Limit != nil {
		m["limit"] = fmt.Sprintf("%d", *p.Limit)
	}
	if p.SortBy != nil {
		m["sortBy"] = *p.SortBy
	}
	if p.SortOrder != nil {
		m["sortOrder"] = *p.SortOrder
	}
	if p.Search != nil {
		m["search"] = *p.Search
	}
	return m
}

// ListResponse is a generic paginated list response.
type ListResponse[T any] struct {
	Data       []T        `json:"data"`
	Pagination Pagination `json:"pagination"`
}

// ---------- Date range ----------

// DateRange represents a from/to date filter.
type DateRange struct {
	From *string `json:"from,omitempty"`
	To   *string `json:"to,omitempty"`
}

func (d *DateRange) toMap() map[string]string {
	m := map[string]string{}
	if d == nil {
		return m
	}
	if d.From != nil {
		m["from"] = *d.From
	}
	if d.To != nil {
		m["to"] = *d.To
	}
	return m
}

func mergeStringMaps(dst, src map[string]string) map[string]string {
	if dst == nil {
		dst = map[string]string{}
	}
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

// ---------- Address ----------

// Address represents a physical address.
type Address struct {
	Line1      *string `json:"line1,omitempty"`
	Line2      *string `json:"line2,omitempty"`
	City       *string `json:"city,omitempty"`
	Region     *string `json:"region,omitempty"`
	PostalCode *string `json:"postalCode,omitempty"`
	Country    *string `json:"country,omitempty"`
}

// ========== Account types ==========

// Account type constants.
const (
	AccountTypeAsset     = "asset"
	AccountTypeLiability = "liability"
	AccountTypeEquity    = "equity"
	AccountTypeRevenue   = "revenue"
	AccountTypeExpense   = "expense"
)

// Account represents a chart-of-accounts entry.
type Account struct {
	ID           string  `json:"id"`
	Code         string  `json:"code"`
	Name         string  `json:"name"`
	Type         string  `json:"type"`
	SubType      *string `json:"subType"`
	ParentID     *string `json:"parentId"`
	CurrencyCode *string `json:"currencyCode"`
	Description  *string `json:"description"`
	IsActive     bool    `json:"isActive"`
	Balance      int64   `json:"balance"`
	TotalDebits  int64   `json:"totalDebits"`
	TotalCredits int64   `json:"totalCredits"`
	EntryCount   int     `json:"entryCount"`
	CreatedAt    string  `json:"createdAt"`
	UpdatedAt    string  `json:"updatedAt"`
}

// CreateAccountParams are the parameters for creating an account.
type CreateAccountParams struct {
	Code         string  `json:"code"`
	Name         string  `json:"name"`
	Type         string  `json:"type"`
	SubType      *string `json:"subType,omitempty"`
	ParentID     *string `json:"parentId,omitempty"`
	CurrencyCode *string `json:"currencyCode,omitempty"`
	Description  *string `json:"description,omitempty"`
}

// UpdateAccountParams are the parameters for updating an account.
type UpdateAccountParams struct {
	Code        *string `json:"code,omitempty"`
	Name        *string `json:"name,omitempty"`
	SubType     *string `json:"subType,omitempty"`
	Description *string `json:"description,omitempty"`
	IsActive    *bool   `json:"isActive,omitempty"`
}

// ========== Contact types ==========

// ContactAddresses holds billing and shipping addresses for a contact.
type ContactAddresses struct {
	Billing  *Address `json:"billing,omitempty"`
	Shipping *Address `json:"shipping,omitempty"`
}

// Contact represents a customer or supplier.
type Contact struct {
	ID               string            `json:"id"`
	Name             string            `json:"name"`
	Email            *string           `json:"email"`
	Phone            *string           `json:"phone"`
	TaxNumber        *string           `json:"taxNumber"`
	Type             *string           `json:"type"`
	PaymentTermsDays *int              `json:"paymentTermsDays"`
	CurrencyCode     *string           `json:"currencyCode"`
	Notes            *string           `json:"notes"`
	Addresses        *ContactAddresses `json:"addresses"`
	CreatedAt        string            `json:"createdAt"`
	UpdatedAt        string            `json:"updatedAt"`
}

// CreateContactParams are the parameters for creating a contact.
type CreateContactParams struct {
	Name             string            `json:"name"`
	Email            *string           `json:"email,omitempty"`
	Phone            *string           `json:"phone,omitempty"`
	TaxNumber        *string           `json:"taxNumber,omitempty"`
	Type             *string           `json:"type,omitempty"`
	PaymentTermsDays *int              `json:"paymentTermsDays,omitempty"`
	CurrencyCode     *string           `json:"currencyCode,omitempty"`
	Notes            *string           `json:"notes,omitempty"`
	Addresses        *ContactAddresses `json:"addresses,omitempty"`
}

// UpdateContactParams are the parameters for updating a contact.
type UpdateContactParams struct {
	Name             *string           `json:"name,omitempty"`
	Email            *string           `json:"email,omitempty"`
	Phone            *string           `json:"phone,omitempty"`
	TaxNumber        *string           `json:"taxNumber,omitempty"`
	Type             *string           `json:"type,omitempty"`
	PaymentTermsDays *int              `json:"paymentTermsDays,omitempty"`
	CurrencyCode     *string           `json:"currencyCode,omitempty"`
	Notes            *string           `json:"notes,omitempty"`
	Addresses        *ContactAddresses `json:"addresses,omitempty"`
}

// ========== Invoice types ==========

// InvoiceLine represents a single line item on an invoice.
type InvoiceLine struct {
	ID              string  `json:"id"`
	Description     string  `json:"description"`
	Quantity        float64 `json:"quantity"`
	UnitPrice       int64   `json:"unitPrice"`
	AccountID       *string `json:"accountId"`
	TaxRateID       *string `json:"taxRateId"`
	DiscountPercent *int    `json:"discountPercent"`
	TaxAmount       int64   `json:"taxAmount"`
	LineTotal       int64   `json:"lineTotal"`
}

// Invoice represents a sales invoice.
type Invoice struct {
	ID               string        `json:"id"`
	Number           string        `json:"number"`
	ContactID        string        `json:"contactId"`
	Contact          *Contact      `json:"contact,omitempty"`
	Status           string        `json:"status"`
	IssueDate        string        `json:"issueDate"`
	DueDate          string        `json:"dueDate"`
	Reference        *string       `json:"reference"`
	Notes            *string       `json:"notes"`
	CurrencyCode     *string       `json:"currencyCode"`
	Subtotal         int64         `json:"subtotal"`
	TaxTotal         int64         `json:"taxTotal"`
	Total            int64         `json:"total"`
	AmountPaid       int64         `json:"amountPaid"`
	AmountDue        int64         `json:"amountDue"`
	SentAt           *string       `json:"sentAt"`
	PaidAt           *string       `json:"paidAt"`
	PaymentLinkToken *string       `json:"paymentLinkToken"`
	Lines            []InvoiceLine `json:"lines"`
	CreatedAt        string        `json:"createdAt"`
	UpdatedAt        string        `json:"updatedAt"`
}

// InvoiceListParams are the query parameters for listing invoices.
type InvoiceListParams struct {
	ListParams
	Status    *string `json:"status,omitempty"`
	ContactID *string `json:"contactId,omitempty"`
	From      *string `json:"from,omitempty"`
	To        *string `json:"to,omitempty"`
}

func (p *InvoiceListParams) toMap() map[string]string {
	m := map[string]string{}
	if p == nil {
		return m
	}
	m = p.ListParams.toMap()
	m = mergeStringMaps(m, (&DateRange{From: p.From, To: p.To}).toMap())
	if p.Status != nil {
		m["status"] = *p.Status
	}
	if p.ContactID != nil {
		m["contactId"] = *p.ContactID
	}
	return m
}

// CreateInvoiceLineParams are the parameters for a line on a new invoice.
type CreateInvoiceLineParams struct {
	Description     string   `json:"description"`
	Quantity        *float64 `json:"quantity,omitempty"`
	UnitPrice       *float64 `json:"unitPrice,omitempty"`
	AccountID       *string  `json:"accountId,omitempty"`
	TaxRateID       *string  `json:"taxRateId,omitempty"`
	DiscountPercent *int     `json:"discountPercent,omitempty"`
}

// CreateInvoiceParams are the parameters for creating an invoice.
type CreateInvoiceParams struct {
	ContactID    string                    `json:"contactId"`
	IssueDate    string                    `json:"issueDate"`
	DueDate      *string                   `json:"dueDate,omitempty"`
	Reference    *string                   `json:"reference,omitempty"`
	Notes        *string                   `json:"notes,omitempty"`
	CurrencyCode *string                   `json:"currencyCode,omitempty"`
	Lines        []CreateInvoiceLineParams `json:"lines"`
}

// UpdateInvoiceParams are the parameters for updating an invoice.
type UpdateInvoiceParams struct {
	ContactID    *string                   `json:"contactId,omitempty"`
	IssueDate    *string                   `json:"issueDate,omitempty"`
	DueDate      *string                   `json:"dueDate,omitempty"`
	Reference    *string                   `json:"reference,omitempty"`
	Notes        *string                   `json:"notes,omitempty"`
	CurrencyCode *string                   `json:"currencyCode,omitempty"`
	Lines        []CreateInvoiceLineParams `json:"lines,omitempty"`
}

// SendInvoiceParams are the parameters for sending an invoice.
type SendInvoiceParams struct {
	SendEmail          bool   `json:"sendEmail"`
	RecipientEmail     string `json:"recipientEmail"`
	Subject            string `json:"subject"`
	AttachPdf          *bool  `json:"attachPdf,omitempty"`
	IncludePaymentLink *bool  `json:"includePaymentLink,omitempty"`
}

// ========== Bill types ==========

// Bill status constants.
const (
	BillStatusDraft           = "draft"
	BillStatusPendingApproval = "pending_approval"
	BillStatusReceived        = "received"
	BillStatusPartial         = "partial"
	BillStatusPaid            = "paid"
	BillStatusOverdue         = "overdue"
	BillStatusVoid            = "void"
)

// BillLine represents a single line item on a bill.
type BillLine struct {
	ID              string  `json:"id"`
	Description     string  `json:"description"`
	Quantity        float64 `json:"quantity"`
	UnitPrice       int64   `json:"unitPrice"`
	AccountID       *string `json:"accountId"`
	TaxRateID       *string `json:"taxRateId"`
	DiscountPercent *int    `json:"discountPercent"`
	TaxAmount       int64   `json:"taxAmount"`
	LineTotal       int64   `json:"lineTotal"`
}

// Bill represents a purchase bill (vendor invoice).
type Bill struct {
	ID           string     `json:"id"`
	Number       string     `json:"number"`
	ContactID    string     `json:"contactId"`
	Contact      *Contact   `json:"contact,omitempty"`
	Status       string     `json:"status"`
	IssueDate    string     `json:"issueDate"`
	DueDate      string     `json:"dueDate"`
	Reference    *string    `json:"reference"`
	Notes        *string    `json:"notes"`
	CurrencyCode *string    `json:"currencyCode"`
	Subtotal     int64      `json:"subtotal"`
	TaxTotal     int64      `json:"taxTotal"`
	Total        int64      `json:"total"`
	AmountPaid   int64      `json:"amountPaid"`
	AmountDue    int64      `json:"amountDue"`
	Lines        []BillLine `json:"lines"`
	CreatedAt    string     `json:"createdAt"`
	UpdatedAt    string     `json:"updatedAt"`
}

// BillListParams are the query parameters for listing bills.
type BillListParams struct {
	ListParams
	Status    *string `json:"status,omitempty"`
	ContactID *string `json:"contactId,omitempty"`
	From      *string `json:"from,omitempty"`
	To        *string `json:"to,omitempty"`
}

func (p *BillListParams) toMap() map[string]string {
	m := map[string]string{}
	if p == nil {
		return m
	}
	m = p.ListParams.toMap()
	m = mergeStringMaps(m, (&DateRange{From: p.From, To: p.To}).toMap())
	if p.Status != nil {
		m["status"] = *p.Status
	}
	if p.ContactID != nil {
		m["contactId"] = *p.ContactID
	}
	return m
}

// CreateBillLineParams are the parameters for a line on a new bill.
type CreateBillLineParams struct {
	Description     string   `json:"description"`
	Quantity        *float64 `json:"quantity,omitempty"`
	UnitPrice       *float64 `json:"unitPrice,omitempty"`
	AccountID       *string  `json:"accountId,omitempty"`
	TaxRateID       *string  `json:"taxRateId,omitempty"`
	DiscountPercent *int     `json:"discountPercent,omitempty"`
}

// CreateBillParams are the parameters for creating a bill.
type CreateBillParams struct {
	ContactID    string                 `json:"contactId"`
	IssueDate    string                 `json:"issueDate"`
	DueDate      *string                `json:"dueDate,omitempty"`
	Reference    *string                `json:"reference,omitempty"`
	Notes        *string                `json:"notes,omitempty"`
	CurrencyCode *string                `json:"currencyCode,omitempty"`
	Lines        []CreateBillLineParams `json:"lines"`
}

// UpdateBillParams are the parameters for updating a bill.
type UpdateBillParams struct {
	ContactID    *string                `json:"contactId,omitempty"`
	IssueDate    *string                `json:"issueDate,omitempty"`
	DueDate      *string                `json:"dueDate,omitempty"`
	Reference    *string                `json:"reference,omitempty"`
	Notes        *string                `json:"notes,omitempty"`
	CurrencyCode *string                `json:"currencyCode,omitempty"`
	Lines        []CreateBillLineParams `json:"lines,omitempty"`
}

// ========== Journal Entry types ==========

// JournalEntry represents a journal entry.
type JournalEntry struct {
	ID           string        `json:"id"`
	Number       string        `json:"number"`
	Date         string        `json:"date"`
	Description  string        `json:"description"`
	Reference    *string       `json:"reference"`
	Status       string        `json:"status"`
	FiscalYearID *string       `json:"fiscalYearId"`
	Lines        []JournalLine `json:"lines,omitempty"`
	CreatedAt    string        `json:"createdAt"`
	UpdatedAt    string        `json:"updatedAt"`
}

// JournalLine represents a single line in a journal entry.
type JournalLine struct {
	ID           string  `json:"id"`
	EntryID      string  `json:"entryId"`
	AccountID    string  `json:"accountId"`
	Description  *string `json:"description"`
	DebitAmount  int64   `json:"debitAmount"`
	CreditAmount int64   `json:"creditAmount"`
	CurrencyCode *string `json:"currencyCode"`
	ExchangeRate int64   `json:"exchangeRate"`
}

// CreateEntryLineParams are the parameters for a line in a new journal entry.
type CreateEntryLineParams struct {
	AccountID    string  `json:"accountId"`
	Description  *string `json:"description,omitempty"`
	DebitAmount  *int64  `json:"debitAmount,omitempty"`
	CreditAmount *int64  `json:"creditAmount,omitempty"`
	CurrencyCode *string `json:"currencyCode,omitempty"`
	ExchangeRate *int64  `json:"exchangeRate,omitempty"`
}

// CreateEntryParams are the parameters for creating a journal entry.
type CreateEntryParams struct {
	Date         string                  `json:"date"`
	Description  string                  `json:"description"`
	Reference    *string                 `json:"reference,omitempty"`
	FiscalYearID *string                 `json:"fiscalYearId,omitempty"`
	Lines        []CreateEntryLineParams `json:"lines"`
}

// EntryListParams are the query parameters for listing journal entries.
type EntryListParams struct {
	ListParams
	Status    *string `json:"status,omitempty"`
	AccountID *string `json:"accountId,omitempty"`
	From      *string `json:"from,omitempty"`
	To        *string `json:"to,omitempty"`
}

func (p *EntryListParams) toMap() map[string]string {
	m := map[string]string{}
	if p == nil {
		return m
	}
	m = p.ListParams.toMap()
	m = mergeStringMaps(m, (&DateRange{From: p.From, To: p.To}).toMap())
	if p.Status != nil {
		m["status"] = *p.Status
	}
	if p.AccountID != nil {
		m["accountId"] = *p.AccountID
	}
	return m
}

// ========== Payment types ==========

// Payment represents a payment transaction.
type Payment struct {
	ID            string  `json:"id"`
	PaymentNumber string  `json:"paymentNumber"`
	Date          string  `json:"date"`
	Amount        int64   `json:"amount"`
	Method        *string `json:"method"`
	Reference     *string `json:"reference"`
	ContactID     *string `json:"contactId"`
	InvoiceID     *string `json:"invoiceId"`
	BillID        *string `json:"billId"`
	AccountID     *string `json:"accountId"`
	Notes         *string `json:"notes"`
	CreatedAt     string  `json:"createdAt"`
}

// CreatePaymentParams are the parameters for creating a payment.
type CreatePaymentParams struct {
	Date      string  `json:"date"`
	Amount    int64   `json:"amount"`
	Method    *string `json:"method,omitempty"`
	Reference *string `json:"reference,omitempty"`
	ContactID *string `json:"contactId,omitempty"`
	InvoiceID *string `json:"invoiceId,omitempty"`
	BillID    *string `json:"billId,omitempty"`
	AccountID *string `json:"accountId,omitempty"`
	Notes     *string `json:"notes,omitempty"`
}

// PaymentListParams are the query parameters for listing payments.
type PaymentListParams struct {
	ListParams
	ContactID *string `json:"contactId,omitempty"`
	InvoiceID *string `json:"invoiceId,omitempty"`
	BillID    *string `json:"billId,omitempty"`
	From      *string `json:"from,omitempty"`
	To        *string `json:"to,omitempty"`
}

func (p *PaymentListParams) toMap() map[string]string {
	m := map[string]string{}
	if p == nil {
		return m
	}
	m = p.ListParams.toMap()
	m = mergeStringMaps(m, (&DateRange{From: p.From, To: p.To}).toMap())
	if p.ContactID != nil {
		m["contactId"] = *p.ContactID
	}
	if p.InvoiceID != nil {
		m["invoiceId"] = *p.InvoiceID
	}
	if p.BillID != nil {
		m["billId"] = *p.BillID
	}
	return m
}

// ========== Quote types ==========

// Quote represents a sales quote/estimate.
type Quote struct {
	ID           string        `json:"id"`
	Number       string        `json:"number"`
	ContactID    string        `json:"contactId"`
	Status       string        `json:"status"`
	IssueDate    string        `json:"issueDate"`
	ExpiryDate   *string       `json:"expiryDate"`
	Reference    *string       `json:"reference"`
	Notes        *string       `json:"notes"`
	CurrencyCode *string       `json:"currencyCode"`
	Subtotal     int64         `json:"subtotal"`
	TaxTotal     int64         `json:"taxTotal"`
	Total        int64         `json:"total"`
	Lines        []InvoiceLine `json:"lines"`
	CreatedAt    string        `json:"createdAt"`
	UpdatedAt    string        `json:"updatedAt"`
}

// CreateQuoteParams are the parameters for creating a quote.
type CreateQuoteParams struct {
	ContactID    string                    `json:"contactId"`
	IssueDate    string                    `json:"issueDate"`
	ExpiryDate   *string                   `json:"expiryDate,omitempty"`
	Reference    *string                   `json:"reference,omitempty"`
	Notes        *string                   `json:"notes,omitempty"`
	CurrencyCode *string                   `json:"currencyCode,omitempty"`
	Lines        []CreateInvoiceLineParams `json:"lines"`
}

// QuoteListParams are the query parameters for listing quotes.
type QuoteListParams struct {
	ListParams
	Status    *string `json:"status,omitempty"`
	ContactID *string `json:"contactId,omitempty"`
	From      *string `json:"from,omitempty"`
	To        *string `json:"to,omitempty"`
}

func (p *QuoteListParams) toMap() map[string]string {
	m := map[string]string{}
	if p == nil {
		return m
	}
	m = p.ListParams.toMap()
	m = mergeStringMaps(m, (&DateRange{From: p.From, To: p.To}).toMap())
	if p.Status != nil {
		m["status"] = *p.Status
	}
	if p.ContactID != nil {
		m["contactId"] = *p.ContactID
	}
	return m
}

// ========== Credit Note types ==========

// CreditNote represents a credit note.
type CreditNote struct {
	ID           string        `json:"id"`
	Number       string        `json:"number"`
	ContactID    string        `json:"contactId"`
	Status       string        `json:"status"`
	Date         string        `json:"date"`
	Reference    *string       `json:"reference"`
	Notes        *string       `json:"notes"`
	CurrencyCode *string       `json:"currencyCode"`
	Subtotal     int64         `json:"subtotal"`
	TaxTotal     int64         `json:"taxTotal"`
	Total        int64         `json:"total"`
	Lines        []InvoiceLine `json:"lines"`
	CreatedAt    string        `json:"createdAt"`
	UpdatedAt    string        `json:"updatedAt"`
}

// CreateCreditNoteParams are the parameters for creating a credit note.
type CreateCreditNoteParams struct {
	ContactID    string                    `json:"contactId"`
	Date         string                    `json:"date"`
	Reference    *string                   `json:"reference,omitempty"`
	Notes        *string                   `json:"notes,omitempty"`
	CurrencyCode *string                   `json:"currencyCode,omitempty"`
	Lines        []CreateInvoiceLineParams `json:"lines"`
}

// ========== Debit Note types ==========

// DebitNote represents a debit note.
type DebitNote struct {
	ID           string        `json:"id"`
	Number       string        `json:"number"`
	ContactID    string        `json:"contactId"`
	Status       string        `json:"status"`
	Date         string        `json:"date"`
	Reference    *string       `json:"reference"`
	Notes        *string       `json:"notes"`
	CurrencyCode *string       `json:"currencyCode"`
	Subtotal     int64         `json:"subtotal"`
	TaxTotal     int64         `json:"taxTotal"`
	Total        int64         `json:"total"`
	Lines        []InvoiceLine `json:"lines"`
	CreatedAt    string        `json:"createdAt"`
	UpdatedAt    string        `json:"updatedAt"`
}

// CreateDebitNoteParams are the parameters for creating a debit note.
type CreateDebitNoteParams struct {
	ContactID    string                    `json:"contactId"`
	Date         string                    `json:"date"`
	Reference    *string                   `json:"reference,omitempty"`
	Notes        *string                   `json:"notes,omitempty"`
	CurrencyCode *string                   `json:"currencyCode,omitempty"`
	Lines        []CreateInvoiceLineParams `json:"lines"`
}

// ========== Tax Rate types ==========

// TaxRate represents a tax rate definition.
type TaxRate struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Rate      int    `json:"rate"` // basis points
	Type      string `json:"type"`
	IsActive  bool   `json:"isActive"`
	CreatedAt string `json:"createdAt"`
}

// CreateTaxRateParams are the parameters for creating a tax rate.
type CreateTaxRateParams struct {
	Name string `json:"name"`
	Rate int    `json:"rate"`
	Type string `json:"type"`
}

// UpdateTaxRateParams are the parameters for updating a tax rate.
type UpdateTaxRateParams struct {
	Name     *string `json:"name,omitempty"`
	Rate     *int    `json:"rate,omitempty"`
	Type     *string `json:"type,omitempty"`
	IsActive *bool   `json:"isActive,omitempty"`
}

// ========== Currency types ==========

// Currency represents a supported currency.
type Currency struct {
	Code          string `json:"code"`
	Name          string `json:"name"`
	Symbol        string `json:"symbol"`
	DecimalPlaces int    `json:"decimalPlaces"`
}

// ExchangeRate represents a currency exchange rate.
type ExchangeRate struct {
	ID             string `json:"id"`
	BaseCurrency   string `json:"baseCurrency"`
	TargetCurrency string `json:"targetCurrency"`
	Rate           int64  `json:"rate"`
	EffectiveDate  string `json:"effectiveDate"`
	CreatedAt      string `json:"createdAt"`
}

// ========== Bank types ==========

// BankAccount represents a linked bank account.
type BankAccount struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	AccountID     *string `json:"accountId"`
	BankName      *string `json:"bankName"`
	AccountNumber *string `json:"accountNumber"`
	RoutingNumber *string `json:"routingNumber"`
	CurrencyCode  *string `json:"currencyCode"`
	Balance       int64   `json:"balance"`
	IsActive      bool    `json:"isActive"`
	CreatedAt     string  `json:"createdAt"`
}

// BankTransaction represents a bank transaction.
type BankTransaction struct {
	ID                string  `json:"id"`
	BankAccountID     string  `json:"bankAccountId"`
	Date              string  `json:"date"`
	Description       string  `json:"description"`
	Amount            int64   `json:"amount"`
	Type              string  `json:"type"`
	Reference         *string `json:"reference"`
	Status            string  `json:"status"`
	CategoryAccountID *string `json:"categoryAccountId"`
	ContactID         *string `json:"contactId"`
	IsReconciled      bool    `json:"isReconciled"`
	CreatedAt         string  `json:"createdAt"`
}

// BankRule represents an auto-categorization rule for bank transactions.
type BankRule struct {
	ID         string          `json:"id"`
	Name       string          `json:"name"`
	Conditions json.RawMessage `json:"conditions"`
	Actions    json.RawMessage `json:"actions"`
	Priority   int             `json:"priority"`
	IsActive   bool            `json:"isActive"`
	CreatedAt  string          `json:"createdAt"`
}

// BankImport represents a bank statement import.
type BankImport struct {
	ID            string `json:"id"`
	BankAccountID string `json:"bankAccountId"`
	FileName      string `json:"fileName"`
	Status        string `json:"status"`
	TotalRows     int    `json:"totalRows"`
	ProcessedRows int    `json:"processedRows"`
	CreatedAt     string `json:"createdAt"`
}

// ========== Cost Center types ==========

// CostCenter represents a cost center for tracking expenses.
type CostCenter struct {
	ID          string  `json:"id"`
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	IsActive    bool    `json:"isActive"`
	CreatedAt   string  `json:"createdAt"`
}

// ========== Project types ==========

// Project represents a project for tracking time and costs.
type Project struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Description  *string `json:"description"`
	ContactID    *string `json:"contactId"`
	Status       string  `json:"status"`
	StartDate    *string `json:"startDate"`
	EndDate      *string `json:"endDate"`
	Budget       int64   `json:"budget"`
	CurrencyCode *string `json:"currencyCode"`
	CreatedAt    string  `json:"createdAt"`
	UpdatedAt    string  `json:"updatedAt"`
}

// TimeEntry represents a time entry on a project.
type TimeEntry struct {
	ID          string  `json:"id"`
	ProjectID   string  `json:"projectId"`
	TaskID      *string `json:"taskId"`
	UserID      *string `json:"userId"`
	Date        string  `json:"date"`
	Hours       float64 `json:"hours"`
	Description *string `json:"description"`
	IsBillable  bool    `json:"isBillable"`
	CreatedAt   string  `json:"createdAt"`
}

// Task represents a task within a project.
type Task struct {
	ID          string  `json:"id"`
	ProjectID   string  `json:"projectId"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Status      string  `json:"status"`
	CreatedAt   string  `json:"createdAt"`
}

// Milestone represents a milestone within a project.
type Milestone struct {
	ID          string  `json:"id"`
	ProjectID   string  `json:"projectId"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	DueDate     *string `json:"dueDate"`
	Status      string  `json:"status"`
	CreatedAt   string  `json:"createdAt"`
}

// ========== Fixed Asset types ==========

// FixedAsset represents a fixed/capital asset.
type FixedAsset struct {
	ID                      string  `json:"id"`
	Name                    string  `json:"name"`
	Description             *string `json:"description"`
	AccountID               *string `json:"accountId"`
	PurchaseDate            string  `json:"purchaseDate"`
	PurchaseCost            int64   `json:"purchaseCost"`
	ResidualValue           int64   `json:"residualValue"`
	UsefulLifeMonths        int     `json:"usefulLifeMonths"`
	DepreciationMethod      string  `json:"depreciationMethod"`
	AccumulatedDepreciation int64   `json:"accumulatedDepreciation"`
	Status                  string  `json:"status"`
	CreatedAt               string  `json:"createdAt"`
}

// CreateFixedAssetParams are the parameters for creating a fixed asset.
type CreateFixedAssetParams struct {
	Name               string  `json:"name"`
	Description        *string `json:"description,omitempty"`
	AccountID          *string `json:"accountId,omitempty"`
	PurchaseDate       string  `json:"purchaseDate"`
	PurchaseCost       int64   `json:"purchaseCost"`
	ResidualValue      *int64  `json:"residualValue,omitempty"`
	UsefulLifeMonths   int     `json:"usefulLifeMonths"`
	DepreciationMethod string  `json:"depreciationMethod"`
}

// UpdateFixedAssetParams are the parameters for updating a fixed asset.
type UpdateFixedAssetParams struct {
	Name               *string `json:"name,omitempty"`
	Description        *string `json:"description,omitempty"`
	AccountID          *string `json:"accountId,omitempty"`
	ResidualValue      *int64  `json:"residualValue,omitempty"`
	UsefulLifeMonths   *int    `json:"usefulLifeMonths,omitempty"`
	DepreciationMethod *string `json:"depreciationMethod,omitempty"`
	Status             *string `json:"status,omitempty"`
}

// ========== Budget types ==========

// Budget represents a budget.
type Budget struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Description  *string `json:"description"`
	FiscalYearID *string `json:"fiscalYearId"`
	Status       string  `json:"status"`
	CreatedAt    string  `json:"createdAt"`
}

// BudgetPeriod represents a budget allocation for a specific period and account.
type BudgetPeriod struct {
	ID        string `json:"id"`
	BudgetID  string `json:"budgetId"`
	AccountID string `json:"accountId"`
	Period    string `json:"period"`
	Amount    int64  `json:"amount"`
}

// ========== Recurring Transaction types ==========

// RecurringTransaction represents a recurring transaction template.
type RecurringTransaction struct {
	ID           string          `json:"id"`
	Type         string          `json:"type"`
	ContactID    *string         `json:"contactId"`
	CurrencyCode *string         `json:"currencyCode"`
	Frequency    string          `json:"frequency"`
	NextDate     string          `json:"nextDate"`
	EndDate      *string         `json:"endDate"`
	Status       string          `json:"status"`
	Amount       int64           `json:"amount"`
	Description  *string         `json:"description"`
	TemplateData json.RawMessage `json:"templateData"`
	CreatedAt    string          `json:"createdAt"`
}

// ========== Webhook types ==========

// Webhook represents a webhook subscription.
type Webhook struct {
	ID        string   `json:"id"`
	URL       string   `json:"url"`
	Events    []string `json:"events"`
	Secret    *string  `json:"secret"`
	IsActive  bool     `json:"isActive"`
	CreatedAt string   `json:"createdAt"`
}

// WebhookDelivery represents a webhook delivery attempt.
type WebhookDelivery struct {
	ID         string          `json:"id"`
	WebhookID  string          `json:"webhookId"`
	Event      string          `json:"event"`
	Payload    json.RawMessage `json:"payload"`
	StatusCode int             `json:"statusCode"`
	Response   *string         `json:"response"`
	CreatedAt  string          `json:"createdAt"`
}

// ========== Document types ==========

// Document represents an uploaded document.
type Document struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	FileName   string  `json:"fileName"`
	FileSize   int64   `json:"fileSize"`
	MimeType   string  `json:"mimeType"`
	EntityType *string `json:"entityType"`
	EntityID   *string `json:"entityId"`
	URL        string  `json:"url"`
	CreatedAt  string  `json:"createdAt"`
}

// ========== Organization types ==========

// Organization represents an organization/company.
type Organization struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	Email           *string  `json:"email"`
	Phone           *string  `json:"phone"`
	TaxNumber       *string  `json:"taxNumber"`
	BaseCurrency    *string  `json:"baseCurrency"`
	FiscalYearStart *string  `json:"fiscalYearStart"`
	Logo            *string  `json:"logo"`
	Address         *Address `json:"address"`
	CreatedAt       string   `json:"createdAt"`
	UpdatedAt       string   `json:"updatedAt"`
}

// ========== Member & API Key types ==========

// Member represents an organization member.
type Member struct {
	ID             string `json:"id"`
	UserID         string `json:"userId"`
	OrganizationID string `json:"organizationId"`
	Role           string `json:"role"`
	CreatedAt      string `json:"createdAt"`
}

// APIKey represents an API key.
type APIKey struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	KeyPrefix  string  `json:"keyPrefix"`
	ExpiresAt  *string `json:"expiresAt"`
	LastUsedAt *string `json:"lastUsedAt"`
	CreatedAt  string  `json:"createdAt"`
}

// ========== Audit Log types ==========

// AuditLogEntry represents an audit log entry.
type AuditLogEntry struct {
	ID         string          `json:"id"`
	Action     string          `json:"action"`
	EntityType string          `json:"entityType"`
	EntityID   string          `json:"entityId"`
	UserID     *string         `json:"userId"`
	Changes    json.RawMessage `json:"changes"`
	IPAddress  *string         `json:"ipAddress"`
	UserAgent  *string         `json:"userAgent"`
	CreatedAt  string          `json:"createdAt"`
}

// ========== Fiscal Year & Period types ==========

// FiscalYear represents a fiscal year.
type FiscalYear struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
	IsClosed  bool   `json:"isClosed"`
	CreatedAt string `json:"createdAt"`
}

// PeriodLock represents a period lock preventing changes before a date.
type PeriodLock struct {
	ID        string `json:"id"`
	LockDate  string `json:"lockDate"`
	LockedBy  string `json:"lockedBy"`
	CreatedAt string `json:"createdAt"`
}

// TaxPeriod represents a tax reporting period.
type TaxPeriod struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
	Status    string `json:"status"`
	CreatedAt string `json:"createdAt"`
}

// ========== Approval types ==========

// ApprovalWorkflow represents an approval workflow definition.
type ApprovalWorkflow struct {
	ID         string          `json:"id"`
	Name       string          `json:"name"`
	EntityType string          `json:"entityType"`
	Steps      json.RawMessage `json:"steps"`
	IsActive   bool            `json:"isActive"`
	CreatedAt  string          `json:"createdAt"`
}

// ApprovalRequest represents an approval request.
type ApprovalRequest struct {
	ID          string `json:"id"`
	WorkflowID  string `json:"workflowId"`
	EntityType  string `json:"entityType"`
	EntityID    string `json:"entityId"`
	Status      string `json:"status"`
	RequestedBy string `json:"requestedBy"`
	CreatedAt   string `json:"createdAt"`
}

// ========== Notification types ==========

// Notification represents a notification.
type Notification struct {
	ID         string  `json:"id"`
	Type       string  `json:"type"`
	Title      string  `json:"title"`
	Message    string  `json:"message"`
	IsRead     bool    `json:"isRead"`
	EntityType *string `json:"entityType"`
	EntityID   *string `json:"entityId"`
	CreatedAt  string  `json:"createdAt"`
}

// Reminder represents a reminder rule.
type Reminder struct {
	ID         string          `json:"id"`
	Name       string          `json:"name"`
	Type       string          `json:"type"`
	Conditions json.RawMessage `json:"conditions"`
	IsActive   bool            `json:"isActive"`
	CreatedAt  string          `json:"createdAt"`
}

// ========== Scheduled Payment types ==========

// ScheduledPayment represents a scheduled payment.
type ScheduledPayment struct {
	ID            string  `json:"id"`
	BankAccountID string  `json:"bankAccountId"`
	ContactID     *string `json:"contactId"`
	Amount        int64   `json:"amount"`
	Frequency     string  `json:"frequency"`
	NextDate      string  `json:"nextDate"`
	EndDate       *string `json:"endDate"`
	Status        string  `json:"status"`
	Description   *string `json:"description"`
	CreatedAt     string  `json:"createdAt"`
}

// ========== Landed Cost & Accrual types ==========

// LandedCost represents a landed cost allocation.
type LandedCost struct {
	ID               string `json:"id"`
	BillID           string `json:"billId"`
	Description      string `json:"description"`
	Amount           int64  `json:"amount"`
	AllocationMethod string `json:"allocationMethod"`
	CreatedAt        string `json:"createdAt"`
}

// AccrualSchedule represents an accrual schedule.
type AccrualSchedule struct {
	ID        string `json:"id"`
	EntryID   string `json:"entryId"`
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
	Frequency string `json:"frequency"`
	Amount    int64  `json:"amount"`
	Status    string `json:"status"`
	CreatedAt string `json:"createdAt"`
}

// ========== Invitation types ==========

// Invitation represents an email invitation to join an organization.
type Invitation struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	Status    string `json:"status"`
	InvitedBy string `json:"invitedBy"`
	CreatedAt string `json:"createdAt"`
}

// InviteLink represents a reusable invite link.
type InviteLink struct {
	ID        string  `json:"id"`
	Code      string  `json:"code"`
	Role      string  `json:"role"`
	MaxUses   *int    `json:"maxUses"`
	UsedCount int     `json:"usedCount"`
	ExpiresAt *string `json:"expiresAt"`
	CreatedAt string  `json:"createdAt"`
}

// ========== Payroll types ==========

// Employee represents an employee.
type Employee struct {
	ID             string  `json:"id"`
	FirstName      string  `json:"firstName"`
	LastName       string  `json:"lastName"`
	Email          *string `json:"email"`
	EmployeeNumber *string `json:"employeeNumber"`
	Department     *string `json:"department"`
	Position       *string `json:"position"`
	StartDate      string  `json:"startDate"`
	Salary         int64   `json:"salary"`
	PayFrequency   *string `json:"payFrequency"`
	Status         string  `json:"status"`
	CreatedAt      string  `json:"createdAt"`
}

// Contractor represents an independent contractor.
type Contractor struct {
	ID               string  `json:"id"`
	FirstName        string  `json:"firstName"`
	LastName         string  `json:"lastName"`
	Email            *string `json:"email"`
	ContractorNumber *string `json:"contractorNumber"`
	Rate             int64   `json:"rate"`
	RateType         *string `json:"rateType"`
	Status           string  `json:"status"`
	CreatedAt        string  `json:"createdAt"`
}

// PayrollRun represents a payroll run.
type PayrollRun struct {
	ID          string `json:"id"`
	PeriodStart string `json:"periodStart"`
	PeriodEnd   string `json:"periodEnd"`
	Status      string `json:"status"`
	TotalGross  int64  `json:"totalGross"`
	TotalNet    int64  `json:"totalNet"`
	TotalTax    int64  `json:"totalTax"`
	CreatedAt   string `json:"createdAt"`
}

// Payslip represents an individual payslip.
type Payslip struct {
	ID           string `json:"id"`
	PayrollRunID string `json:"payrollRunId"`
	EmployeeID   string `json:"employeeId"`
	GrossPay     int64  `json:"grossPay"`
	NetPay       int64  `json:"netPay"`
	TaxAmount    int64  `json:"taxAmount"`
	CreatedAt    string `json:"createdAt"`
}

// LeavePolicy represents a leave/time-off policy.
type LeavePolicy struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Type        string  `json:"type"`
	DaysPerYear float64 `json:"daysPerYear"`
	CreatedAt   string  `json:"createdAt"`
}

// LeaveRequest represents a leave request.
type LeaveRequest struct {
	ID         string  `json:"id"`
	EmployeeID string  `json:"employeeId"`
	PolicyID   string  `json:"policyId"`
	StartDate  string  `json:"startDate"`
	EndDate    string  `json:"endDate"`
	Status     string  `json:"status"`
	Days       float64 `json:"days"`
	CreatedAt  string  `json:"createdAt"`
}

// Timesheet represents a timesheet submission.
type Timesheet struct {
	ID          string  `json:"id"`
	EmployeeID  string  `json:"employeeId"`
	PeriodStart string  `json:"periodStart"`
	PeriodEnd   string  `json:"periodEnd"`
	Status      string  `json:"status"`
	TotalHours  float64 `json:"totalHours"`
	CreatedAt   string  `json:"createdAt"`
}

// ========== CRM types ==========

// Deal represents a CRM deal/opportunity.
type Deal struct {
	ID                string  `json:"id"`
	Name              string  `json:"name"`
	ContactID         *string `json:"contactId"`
	PipelineID        *string `json:"pipelineId"`
	StageID           *string `json:"stageId"`
	Amount            int64   `json:"amount"`
	Probability       int     `json:"probability"`
	ExpectedCloseDate *string `json:"expectedCloseDate"`
	Status            string  `json:"status"`
	CreatedAt         string  `json:"createdAt"`
}

// Pipeline represents a CRM sales pipeline.
type Pipeline struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Stages    json.RawMessage `json:"stages"`
	IsDefault bool            `json:"isDefault"`
	CreatedAt string          `json:"createdAt"`
}

// ========== Report types ==========

// ReportAccount represents an account in a report section.
type ReportAccount struct {
	ID      string `json:"id"`
	Code    string `json:"code"`
	Name    string `json:"name"`
	Balance int64  `json:"balance"`
}

// ReportSection represents a section (group of accounts) in a report.
type ReportSection struct {
	Name     string          `json:"name"`
	Accounts []ReportAccount `json:"accounts"`
	Total    int64           `json:"total"`
}

// BalanceSheetReport represents a balance sheet report.
type BalanceSheetReport struct {
	Assets           []ReportSection `json:"assets"`
	Liabilities      []ReportSection `json:"liabilities"`
	Equity           []ReportSection `json:"equity"`
	TotalAssets      int64           `json:"totalAssets"`
	TotalLiabilities int64           `json:"totalLiabilities"`
	TotalEquity      int64           `json:"totalEquity"`
}

// ProfitAndLossReport represents a profit and loss (income) statement.
type ProfitAndLossReport struct {
	Revenue       []ReportSection `json:"revenue"`
	Expenses      []ReportSection `json:"expenses"`
	TotalRevenue  int64           `json:"totalRevenue"`
	TotalExpenses int64           `json:"totalExpenses"`
	NetIncome     int64           `json:"netIncome"`
}

// TrialBalanceAccount represents an account in a trial balance.
type TrialBalanceAccount struct {
	ID     string `json:"id"`
	Code   string `json:"code"`
	Name   string `json:"name"`
	Debit  int64  `json:"debit"`
	Credit int64  `json:"credit"`
}

// TrialBalanceReport represents a trial balance report.
type TrialBalanceReport struct {
	Accounts     []TrialBalanceAccount `json:"accounts"`
	TotalDebits  int64                 `json:"totalDebits"`
	TotalCredits int64                 `json:"totalCredits"`
}

// CashFlowItem represents a single item in a cash flow report section.
type CashFlowItem struct {
	Description string `json:"description"`
	Amount      int64  `json:"amount"`
}

// CashFlowReport represents a cash flow statement.
type CashFlowReport struct {
	Operating   []CashFlowItem `json:"operating"`
	Investing   []CashFlowItem `json:"investing"`
	Financing   []CashFlowItem `json:"financing"`
	NetCashFlow int64          `json:"netCashFlow"`
}

// LedgerEntry represents a single entry in the general ledger.
type LedgerEntry struct {
	Date        string `json:"date"`
	Description string `json:"description"`
	Reference   string `json:"reference"`
	Debit       int64  `json:"debit"`
	Credit      int64  `json:"credit"`
	Balance     int64  `json:"balance"`
}

// GeneralLedgerAccount represents an account with its ledger entries.
type GeneralLedgerAccount struct {
	ID             string        `json:"id"`
	Code           string        `json:"code"`
	Name           string        `json:"name"`
	OpeningBalance int64         `json:"openingBalance"`
	Entries        []LedgerEntry `json:"entries"`
	ClosingBalance int64         `json:"closingBalance"`
}

// GeneralLedgerReport represents a general ledger report.
type GeneralLedgerReport struct {
	Accounts []GeneralLedgerAccount `json:"accounts"`
}

// AgedTotals represents the totals row in an aged report.
type AgedTotals struct {
	Current  int64 `json:"current"`
	Period30 int64 `json:"period30"`
	Period60 int64 `json:"period60"`
	Period90 int64 `json:"period90"`
	Over90   int64 `json:"over90"`
	Total    int64 `json:"total"`
}

// AgedRow represents a single contact row in an aged report.
type AgedRow struct {
	ContactID   string `json:"contactId"`
	ContactName string `json:"contactName"`
	Current     int64  `json:"current"`
	Period30    int64  `json:"period30"`
	Period60    int64  `json:"period60"`
	Period90    int64  `json:"period90"`
	Over90      int64  `json:"over90"`
	Total       int64  `json:"total"`
}

// AgedReport represents an aged receivables or payables report.
type AgedReport struct {
	Rows   []AgedRow  `json:"rows"`
	Totals AgedTotals `json:"totals"`
}

// ReportParams are common parameters for generating reports.
type ReportParams struct {
	StartDate *string `json:"startDate,omitempty"`
	EndDate   *string `json:"endDate,omitempty"`
}

func (p *ReportParams) toMap() map[string]string {
	m := map[string]string{}
	if p == nil {
		return m
	}
	if p.StartDate != nil {
		m["startDate"] = *p.StartDate
	}
	if p.EndDate != nil {
		m["endDate"] = *p.EndDate
	}
	return m
}
