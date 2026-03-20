package dubbl

import (
	"context"
	"encoding/json"
	"net/http"
)

// ReportsService handles communication with the reports related endpoints.
type ReportsService struct {
	client *Client
}

// AccountTransactionsParams are the parameters for the account transactions report.
type AccountTransactionsParams struct {
	ReportParams

	// AccountID is the account to get transactions for.
	AccountID string `json:"account_id"`

	// EntryType filters by entry type.
	EntryType *string `json:"entry_type,omitempty"`
}

func (p *AccountTransactionsParams) toMap() map[string]string {
	m := make(map[string]string)
	if p == nil {
		return m
	}
	for k, v := range p.ReportParams.toMap() {
		m[k] = v
	}
	m["account_id"] = p.AccountID
	if p.EntryType != nil {
		m["entry_type"] = *p.EntryType
	}
	return m
}

// SaveReportParams are the parameters for saving a report.
type SaveReportParams struct {
	Name   string          `json:"name"`
	Type   string          `json:"type"`
	Params json.RawMessage `json:"params"`
}

// TrialBalanceAccount represents a single account in a trial balance.

// TrialBalanceReport represents a trial balance report.

// ReportSection represents a section in a financial report.

// BalanceSheetReport represents a balance sheet report.

// ProfitAndLossReport represents a profit and loss report.

// CashFlowReport represents a cash flow report.

// GeneralLedgerEntry represents an entry in the general ledger.

// GeneralLedgerAccount represents an account in the general ledger report.

// GeneralLedgerReport represents a general ledger report.

// AgedContact represents a contact in an aged report.

// AgedReport represents an aged receivables or payables report.

// TrialBalance retrieves the trial balance report.
func (s *ReportsService) TrialBalance(ctx context.Context, params *ReportParams) (*TrialBalanceReport, error) {
	path := "/reports/trial-balance"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp TrialBalanceReport
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// BalanceSheet retrieves the balance sheet report.
func (s *ReportsService) BalanceSheet(ctx context.Context, params *ReportParams) (*BalanceSheetReport, error) {
	path := "/reports/balance-sheet"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp BalanceSheetReport
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// IncomeStatement retrieves the income statement report.
func (s *ReportsService) IncomeStatement(ctx context.Context, params *ReportParams) (*ProfitAndLossReport, error) {
	path := "/reports/income-statement"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ProfitAndLossReport
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ProfitAndLoss retrieves the profit and loss report.
func (s *ReportsService) ProfitAndLoss(ctx context.Context, params *ReportParams) (*ProfitAndLossReport, error) {
	path := "/reports/profit-and-loss"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ProfitAndLossReport
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CashFlow retrieves the cash flow report.
func (s *ReportsService) CashFlow(ctx context.Context, params *ReportParams) (*CashFlowReport, error) {
	path := "/reports/cash-flow"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp CashFlowReport
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GeneralLedger retrieves the general ledger report.
func (s *ReportsService) GeneralLedger(ctx context.Context, params *ReportParams) (*GeneralLedgerReport, error) {
	path := "/reports/general-ledger"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp GeneralLedgerReport
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// AgedReceivables retrieves the aged receivables report.
func (s *ReportsService) AgedReceivables(ctx context.Context, params *ReportParams) (*AgedReport, error) {
	path := "/reports/aged-receivables"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp AgedReport
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// AgedPayables retrieves the aged payables report.
func (s *ReportsService) AgedPayables(ctx context.Context, params *ReportParams) (*AgedReport, error) {
	path := "/reports/aged-payables"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp AgedReport
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// BudgetVsActual retrieves the budget vs actual report.
func (s *ReportsService) BudgetVsActual(ctx context.Context, params *ReportParams) (json.RawMessage, error) {
	path := "/reports/budget-vs-actual"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// CashFlowForecast retrieves the cash flow forecast report.
func (s *ReportsService) CashFlowForecast(ctx context.Context, params *ReportParams) (json.RawMessage, error) {
	path := "/reports/cash-flow-forecast"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// TaxSummary retrieves the tax summary report.
func (s *ReportsService) TaxSummary(ctx context.Context, params *ReportParams) (json.RawMessage, error) {
	path := "/reports/tax-summary"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// SalesTax retrieves the sales tax report.
func (s *ReportsService) SalesTax(ctx context.Context, params *ReportParams) (json.RawMessage, error) {
	path := "/reports/sales-tax"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// VATReturn retrieves the VAT return report.
func (s *ReportsService) VATReturn(ctx context.Context, params *ReportParams) (json.RawMessage, error) {
	path := "/reports/vat-return"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// ScheduleC retrieves the Schedule C report.
func (s *ReportsService) ScheduleC(ctx context.Context, params *ReportParams) (json.RawMessage, error) {
	path := "/reports/schedule-c"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// BAS retrieves the BAS (Business Activity Statement) report.
func (s *ReportsService) BAS(ctx context.Context, params *ReportParams) (json.RawMessage, error) {
	path := "/reports/bas"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// FinancialRatios retrieves the financial ratios report.
func (s *ReportsService) FinancialRatios(ctx context.Context, params *ReportParams) (json.RawMessage, error) {
	path := "/reports/financial-ratios"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// VendorSpend retrieves the vendor spend report.
func (s *ReportsService) VendorSpend(ctx context.Context, params *ReportParams) (json.RawMessage, error) {
	path := "/reports/vendor-spend"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// ExpenseAnalytics retrieves the expense analytics report.
func (s *ReportsService) ExpenseAnalytics(ctx context.Context, params *ReportParams) (json.RawMessage, error) {
	path := "/reports/expense-analytics"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// Profitability retrieves the profitability report.
func (s *ReportsService) Profitability(ctx context.Context, params *ReportParams) (json.RawMessage, error) {
	path := "/reports/profitability"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// PaymentPerformance retrieves the payment performance report.
func (s *ReportsService) PaymentPerformance(ctx context.Context, params *ReportParams) (json.RawMessage, error) {
	path := "/reports/payment-performance"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// DuplicateDetection retrieves the duplicate detection report.
func (s *ReportsService) DuplicateDetection(ctx context.Context) (json.RawMessage, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, "/reports/duplicate-detection", nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// FinancialCalendar retrieves the financial calendar report.
func (s *ReportsService) FinancialCalendar(ctx context.Context, params *ReportParams) (json.RawMessage, error) {
	path := "/reports/financial-calendar"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// AccountTransactions retrieves the account transactions report.
func (s *ReportsService) AccountTransactions(ctx context.Context, params *AccountTransactionsParams) (json.RawMessage, error) {
	path := "/reports/account-transactions"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// RecurringTransactions retrieves the recurring transactions report.
func (s *ReportsService) RecurringTransactions(ctx context.Context) (json.RawMessage, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, "/reports/recurring-transactions", nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// UnrealizedGainsLosses retrieves the unrealized gains/losses report.
func (s *ReportsService) UnrealizedGainsLosses(ctx context.Context, params *ReportParams) (json.RawMessage, error) {
	path := "/reports/unrealized-gains-losses"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// InventoryValuation retrieves the inventory valuation report.
func (s *ReportsService) InventoryValuation(ctx context.Context, params *ReportParams) (json.RawMessage, error) {
	path := "/reports/inventory-valuation"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// BankReconciliationStatus retrieves the bank reconciliation status report.
func (s *ReportsService) BankReconciliationStatus(ctx context.Context) (json.RawMessage, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, "/reports/bank-reconciliation-status", nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// MonthlyTrends retrieves the monthly trends report.
func (s *ReportsService) MonthlyTrends(ctx context.Context, params *ReportParams) (json.RawMessage, error) {
	path := "/reports/monthly-trends"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// PnLComparison retrieves the P&L comparison report.
func (s *ReportsService) PnLComparison(ctx context.Context, params *ReportParams) (json.RawMessage, error) {
	path := "/reports/pnl-comparison"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// ComparativeBalanceSheet retrieves the comparative balance sheet report.
func (s *ReportsService) ComparativeBalanceSheet(ctx context.Context, params *ReportParams) (json.RawMessage, error) {
	path := "/reports/comparative-balance-sheet"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// ListSavedReports returns a list of saved reports.
func (s *ReportsService) ListSavedReports(ctx context.Context, params *ListParams) (json.RawMessage, error) {
	path := "/reports/saved"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// SaveReport saves a report configuration.
func (s *ReportsService) SaveReport(ctx context.Context, params *SaveReportParams) (json.RawMessage, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/reports/saved", params)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}
