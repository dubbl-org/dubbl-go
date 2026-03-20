<p align="center">
  <img src="https://raw.githubusercontent.com/dubbl-org/dubbl/main/public/logo.svg" alt="dubbl logo" width="80" height="64" />
</p>
<h1 align="center">dubbl-go</h1>
<p align="center">Go client library for the <a href="https://dubbl.dev">Dubbl</a> API.</p>

<p align="center">
  <a href="https://pkg.go.dev/github.com/dubbl-org/dubbl-go"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/dubbl-org/dubbl-go.svg" /></a>
  <a href="/LICENSE"><img alt="License" src="https://img.shields.io/badge/license-Apache%202.0-blue.svg" /></a>
  <a href="https://github.com/dubbl-org/dubbl-go/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/dubbl-org/dubbl-go/actions/workflows/ci.yml/badge.svg" /></a>
  <a href="https://goreportcard.com/report/github.com/dubbl-org/dubbl-go"><img alt="Go Report Card" src="https://goreportcard.com/badge/github.com/dubbl-org/dubbl-go" /></a>
  <a href="https://codecov.io/gh/dubbl-org/dubbl-go"><img alt="Coverage" src="https://codecov.io/gh/dubbl-org/dubbl-go/branch/main/graph/badge.svg" /></a>
  <a href="https://github.com/dubbl-org/dubbl-go/pulls"><img alt="PRs Welcome" src="https://img.shields.io/badge/PRs-welcome-brightgreen.svg" /></a>
</p>

---

**dubbl-go** is the official Go client for the [Dubbl API](https://dubbl.dev/docs) — an open-source, API-first alternative to Xero and QuickBooks. It provides full coverage of the Dubbl REST API with idiomatic Go types, error handling, and pagination.

## Installation

```bash
go get github.com/dubbl-org/dubbl-go
```

Requires Go 1.21 or later.

## Quick Start

```go
package main

import (
	"context"
	"fmt"
	"log"

	dubbl "github.com/dubbl-org/dubbl-go"
)

func main() {
	client := dubbl.NewClient("dk_your_api_key",
		dubbl.WithOrganizationID("your-org-id"),
	)
	ctx := context.Background()

	// Create an invoice
	invoice, err := client.Invoices.Create(ctx, &dubbl.CreateInvoiceParams{
		ContactID: "contact-uuid",
		IssueDate: "2025-01-15",
		DueDate:   dubbl.String("2025-02-15"),
		Lines: []dubbl.CreateInvoiceLineParams{
			{
				Description: "Consulting services",
				Quantity:    dubbl.Float64(10),
				UnitPrice:   dubbl.Float64(150.00),
			},
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Invoice %s created: $%.2f\n", invoice.Number, float64(invoice.Total)/100)
}
```

## Configuration

```go
// Basic client
client := dubbl.NewClient("dk_your_api_key")

// With options
client := dubbl.NewClient("dk_your_api_key",
	dubbl.WithOrganizationID("org-uuid"),       // Set organization context
	dubbl.WithBaseURL("https://self-hosted/api/v1"), // Self-hosted instance
	dubbl.WithHTTPClient(customHTTPClient),      // Custom HTTP client
	dubbl.WithUserAgent("my-app/1.0"),           // Custom user agent
)

// Switch organization at runtime
client.SetOrganizationID("other-org-uuid")
```

## Services

The client organizes all API endpoints into services:

### Core Accounting

| Service | Description |
|---------|-------------|
| `client.Accounts` | Chart of accounts |
| `client.Entries` | Journal entries |
| `client.Contacts` | Customers and suppliers |
| `client.Invoices` | Sales invoices |
| `client.Bills` | Purchase bills |
| `client.Payments` | Payment recording |
| `client.Quotes` | Quotations |
| `client.CreditNotes` | Credit notes |
| `client.DebitNotes` | Debit notes |
| `client.TaxRates` | Tax rate configuration |
| `client.Currencies` | Available currencies |
| `client.ExchangeRates` | Exchange rates |
| `client.CostCenters` | Cost center tracking |

### Banking

| Service | Description |
|---------|-------------|
| `client.BankAccounts` | Bank account management |
| `client.BankTransactions` | Transaction import and categorization |
| `client.BankRules` | Auto-categorization rules |
| `client.BankImports` | CSV import management |
| `client.ScheduledPayments` | Scheduled transactions |

### Inventory

| Service | Description |
|---------|-------------|
| `client.Inventory` | Products, categories, assembly, BOM, transfers, stock takes |
| `client.Warehouses` | Warehouse management and stock levels |
| `client.LandedCosts` | Landed cost allocation |

### Payroll

| Service | Description |
|---------|-------------|
| `client.Payroll` | Employees, contractors, pay runs, payslips, leave, timesheets, tax forms |

### Projects

| Service | Description |
|---------|-------------|
| `client.Projects` | Projects, time entries, tasks, milestones, project invoicing |

### CRM

| Service | Description |
|---------|-------------|
| `client.CRM` | Deals, pipelines, analytics |

### Reports

| Service | Description |
|---------|-------------|
| `client.Reports` | 30+ financial reports (P&L, balance sheet, cash flow, aged receivables, and more) |

### Financial Planning

| Service | Description |
|---------|-------------|
| `client.Budgets` | Budget management |
| `client.FixedAssets` | Asset depreciation and disposal |
| `client.Recurring` | Recurring transactions |
| `client.AccrualSchedules` | Accrual scheduling |
| `client.FiscalYears` | Fiscal year configuration |
| `client.PeriodLock` | Period locking |
| `client.TaxPeriods` | Tax period tracking |

### Administration

| Service | Description |
|---------|-------------|
| `client.Organization` | Organization settings |
| `client.Members` | Team member management |
| `client.Roles` | Role-based access control |
| `client.APIKeys` | API key management |
| `client.AuditLog` | Audit trail |
| `client.Invitations` | Team invitations |
| `client.InviteLinks` | Public invite links |
| `client.Advisors` | Advisor/accountant access |

### Integrations & Automation

| Service | Description |
|---------|-------------|
| `client.Integrations` | Stripe integration |
| `client.Webhooks` | Event webhooks |
| `client.Workflows` | Automation workflows |
| `client.ApprovalWorkflows` | Approval chain configuration |
| `client.ApprovalRequests` | Approval request management |
| `client.Notifications` | Notification management |
| `client.Reminders` | Reminder rules |

### Data Management

| Service | Description |
|---------|-------------|
| `client.Bulk` | Bulk import and operations |
| `client.Export` | Data export |
| `client.Documents` | File management |
| `client.DocumentTemplates` | Document templates |
| `client.Trash` | Soft-deleted item recovery |
| `client.Backups` | Backup and restore |
| `client.ReportSchedules` | Automated report scheduling |
| `client.Consolidation` | Multi-company consolidation |
| `client.Portal` | Customer/supplier portal |
| `client.EmailConfig` | Email template configuration |

## Usage Examples

### List with Pagination and Filters

```go
invoices, err := client.Invoices.List(ctx, &dubbl.InvoiceListParams{
	ListParams: dubbl.ListParams{
		Page:      dubbl.Int(1),
		Limit:     dubbl.Int(25),
		SortBy:    dubbl.String("date"),
		SortOrder: dubbl.String("desc"),
		Search:    dubbl.String("acme"),
	},
	Status:    dubbl.String("sent"),
	ContactID: dubbl.String("contact-uuid"),
	From:      dubbl.String("2025-01-01"),
	To:        dubbl.String("2025-03-31"),
})

fmt.Printf("Page %d of %d\n", invoices.Pagination.Page, invoices.Pagination.TotalPages)
for _, inv := range invoices.Data {
	fmt.Printf("  %s: $%.2f\n", inv.Number, float64(inv.Total)/100)
}
```

### Invoice Lifecycle

```go
// Create draft
invoice, _ := client.Invoices.Create(ctx, &dubbl.CreateInvoiceParams{
	ContactID: "contact-id",
	IssueDate: "2025-01-15",
	Lines: []dubbl.CreateInvoiceLineParams{
		{Description: "Widget", Quantity: dubbl.Float64(100), UnitPrice: dubbl.Float64(9.99)},
	},
})

// Send to customer
invoice, _ = client.Invoices.Send(ctx, invoice.ID, &dubbl.SendInvoiceParams{
	SendEmail:      true,
	RecipientEmail: "customer@example.com",
	Subject:        "Invoice " + invoice.Number,
})

// Download PDF
pdf, _ := client.Invoices.GetPDF(ctx, invoice.ID)
os.WriteFile("invoice.pdf", pdf, 0644)

// Record payment
invoice, _ = client.Invoices.MarkPaid(ctx, invoice.ID)
```

### Journal Entries

```go
entry, _ := client.Entries.Create(ctx, &dubbl.CreateEntryParams{
	Date:        "2025-01-15",
	Description: "Monthly rent",
	Lines: []dubbl.CreateEntryLineParams{
		{AccountID: "rent-expense-id", DebitAmount: dubbl.Int64(200000)},  // $2,000.00
		{AccountID: "bank-account-id", CreditAmount: dubbl.Int64(200000)},
	},
})

// Post the entry
entry, _ = client.Entries.Post(ctx, entry.ID)
```

### Financial Reports

```go
// Balance sheet
bs, _ := client.Reports.BalanceSheet(ctx, &dubbl.ReportParams{
	EndDate: dubbl.String("2025-12-31"),
})
fmt.Printf("Assets: $%.2f\n", float64(bs.TotalAssets)/100)

// Profit and loss
pnl, _ := client.Reports.ProfitAndLoss(ctx, &dubbl.ReportParams{
	StartDate: dubbl.String("2025-01-01"),
	EndDate:   dubbl.String("2025-12-31"),
})
fmt.Printf("Net Income: $%.2f\n", float64(pnl.NetIncome)/100)

// Aged receivables
aged, _ := client.Reports.AgedReceivables(ctx, &dubbl.ReportParams{
	EndDate: dubbl.String("2025-03-31"),
})
for _, row := range aged.Rows {
	fmt.Printf("  %s: $%.2f total\n", row.ContactName, float64(row.Total)/100)
}
```

### Bulk Operations

```go
result, _ := client.Bulk.ImportContacts(ctx, []dubbl.CreateContactParams{
	{Name: "Customer A", Email: dubbl.String("a@example.com")},
	{Name: "Customer B", Email: dubbl.String("b@example.com")},
	{Name: "Customer C", Email: dubbl.String("c@example.com")},
})
```

### Error Handling

```go
invoice, err := client.Invoices.Get(ctx, "non-existent-id")
if err != nil {
	if dubbl.IsNotFound(err) {
		fmt.Println("Invoice not found")
	} else if dubbl.IsUnauthorized(err) {
		fmt.Println("Check your API key")
	} else if dubbl.IsForbidden(err) {
		fmt.Println("Insufficient permissions")
	} else {
		var apiErr *dubbl.Error
		if errors.As(err, &apiErr) {
			fmt.Printf("API error %d: %s\n", apiErr.StatusCode, apiErr.Message)
		}
	}
}
```

### Self-Hosted Instances

```go
client := dubbl.NewClient("dk_your_api_key",
	dubbl.WithBaseURL("https://accounting.yourcompany.com/api/v1"),
)
```

## Monetary Values

All monetary amounts are represented as `int64` in **cents** to avoid floating-point precision issues:

| Value | Representation | Field Type |
|-------|---------------|------------|
| `$12.50` | `1250` | `int64` |
| `10%` tax rate | `1000` (basis points) | `int` |
| `15%` discount | `1500` (basis points) | `int` |
| `1.0` exchange rate | `1000000` (6 decimals) | `int64` |

```go
// Convert dollars to cents for API
amountCents := int64(99.99 * 100) // 9999

// Convert cents from API to dollars for display
dollars := float64(invoice.Total) / 100 // e.g., 99.99
```

## Contributing

We welcome contributions! See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## License

Licensed under the [Apache License 2.0](LICENSE).
