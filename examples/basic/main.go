package main

import (
	"context"
	"fmt"
	"log"
	"os"

	dubbl "github.com/dubbl-org/dubbl-go"
)

func main() {
	apiKey := os.Getenv("DUBBL_API_KEY")
	if apiKey == "" {
		log.Fatal("DUBBL_API_KEY environment variable is required")
	}

	client := dubbl.NewClient(apiKey,
		dubbl.WithOrganizationID(os.Getenv("DUBBL_ORG_ID")),
	)

	ctx := context.Background()

	// List accounts
	accounts, err := client.Accounts.List(ctx, &dubbl.ListParams{
		Limit: dubbl.Int(10),
	})
	if err != nil {
		log.Fatalf("listing accounts: %v", err)
	}
	fmt.Printf("Found %d accounts (total: %d)\n", len(accounts.Data), accounts.Pagination.Total)

	for _, a := range accounts.Data {
		fmt.Printf("  %s - %s (%s)\n", a.Code, a.Name, a.Type)
	}

	// Create a contact
	contact, err := client.Contacts.Create(ctx, &dubbl.CreateContactParams{
		Name:  "Acme Corp",
		Email: dubbl.String("billing@acme.com"),
		Type:  dubbl.String("customer"),
	})
	if err != nil {
		log.Fatalf("creating contact: %v", err)
	}
	fmt.Printf("\nCreated contact: %s (ID: %s)\n", contact.Name, contact.ID)

	// Create an invoice
	invoice, err := client.Invoices.Create(ctx, &dubbl.CreateInvoiceParams{
		ContactID: contact.ID,
		IssueDate: "2025-01-15",
		DueDate:   dubbl.String("2025-02-15"),
		Lines: []dubbl.CreateInvoiceLineParams{
			{
				Description: "Consulting services",
				Quantity:    dubbl.Float64(10),
				UnitPrice:   dubbl.Float64(150.00),
			},
			{
				Description: "Project management",
				Quantity:    dubbl.Float64(5),
				UnitPrice:   dubbl.Float64(200.00),
			},
		},
	})
	if err != nil {
		log.Fatalf("creating invoice: %v", err)
	}
	fmt.Printf("Created invoice %s: $%.2f\n", invoice.Number, float64(invoice.Total)/100)

	// Send the invoice
	invoice, err = client.Invoices.Send(ctx, invoice.ID, &dubbl.SendInvoiceParams{
		SendEmail:      true,
		RecipientEmail: "billing@acme.com",
		Subject:        fmt.Sprintf("Invoice %s from Our Company", invoice.Number),
	})
	if err != nil {
		log.Fatalf("sending invoice: %v", err)
	}
	fmt.Printf("Invoice %s sent (status: %s)\n", invoice.Number, invoice.Status)

	// Create a journal entry
	entry, err := client.Entries.Create(ctx, &dubbl.CreateEntryParams{
		Date:        "2025-01-15",
		Description: "Office supplies purchase",
		Lines: []dubbl.CreateEntryLineParams{
			{AccountID: "expense-account-id", DebitAmount: dubbl.Int64(5000)},
			{AccountID: "bank-account-id", CreditAmount: dubbl.Int64(5000)},
		},
	})
	if err != nil {
		log.Fatalf("creating entry: %v", err)
	}
	fmt.Printf("Created journal entry: %s\n", entry.Number)

	// Get balance sheet report
	balanceSheet, err := client.Reports.BalanceSheet(ctx, &dubbl.ReportParams{
		EndDate: dubbl.String("2025-01-31"),
	})
	if err != nil {
		log.Fatalf("getting balance sheet: %v", err)
	}
	fmt.Printf("\nBalance Sheet:\n")
	fmt.Printf("  Total Assets:      $%.2f\n", float64(balanceSheet.TotalAssets)/100)
	fmt.Printf("  Total Liabilities: $%.2f\n", float64(balanceSheet.TotalLiabilities)/100)
	fmt.Printf("  Total Equity:      $%.2f\n", float64(balanceSheet.TotalEquity)/100)

	// List invoices with filters
	invoices, err := client.Invoices.List(ctx, &dubbl.InvoiceListParams{
		ListParams: dubbl.ListParams{
			Limit:     dubbl.Int(25),
			SortBy:    dubbl.String("date"),
			SortOrder: dubbl.String("desc"),
		},
		Status: dubbl.String("sent"),
	})
	if err != nil {
		log.Fatalf("listing invoices: %v", err)
	}
	fmt.Printf("\nSent invoices: %d\n", invoices.Pagination.Total)
	for _, inv := range invoices.Data {
		fmt.Printf("  %s - %s - $%.2f (due: %s)\n",
			inv.Number, inv.Status, float64(inv.Total)/100, inv.DueDate)
	}
}
