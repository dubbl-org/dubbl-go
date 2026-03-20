package dubbl

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// PayrollService handles communication with the payroll related endpoints.
type PayrollService struct {
	client *Client
}

// Employee represents an employee in the Dubbl system.

// Contractor represents a contractor in the Dubbl system.

// PayrollRun represents a payroll run.

// Payslip represents a payslip.

// LeavePolicy represents a leave policy.

// LeaveRequest represents a leave request.

// Timesheet represents a timesheet.

// TaxForm represents a tax form.
type TaxForm struct {
	ID         string `json:"id"`
	EmployeeID string `json:"employee_id,omitempty"`
	Type       string `json:"type,omitempty"`
	Year       int    `json:"year,omitempty"`
	Status     string `json:"status,omitempty"`
	CreatedAt  string `json:"created_at,omitempty"`
}

// CreateEmployeeParams are the parameters for creating an employee.
type CreateEmployeeParams struct {
	FirstName    string  `json:"first_name"`
	LastName     string  `json:"last_name"`
	Email        string  `json:"email"`
	Department   *string `json:"department,omitempty"`
	Position     *string `json:"position,omitempty"`
	StartDate    string  `json:"start_date"`
	Salary       int64   `json:"salary"`
	PayFrequency *string `json:"pay_frequency,omitempty"`
}

// UpdateEmployeeParams are the parameters for updating an employee.
type UpdateEmployeeParams struct {
	FirstName    *string `json:"first_name,omitempty"`
	LastName     *string `json:"last_name,omitempty"`
	Email        *string `json:"email,omitempty"`
	Department   *string `json:"department,omitempty"`
	Position     *string `json:"position,omitempty"`
	StartDate    *string `json:"start_date,omitempty"`
	Salary       *int64  `json:"salary,omitempty"`
	PayFrequency *string `json:"pay_frequency,omitempty"`
}

// CreateContractorParams are the parameters for creating a contractor.
type CreateContractorParams struct {
	FirstName string  `json:"first_name"`
	LastName  string  `json:"last_name"`
	Email     string  `json:"email"`
	Rate      int64   `json:"rate"`
	RateType  *string `json:"rate_type,omitempty"`
}

// UpdateContractorParams are the parameters for updating a contractor.
type UpdateContractorParams struct {
	FirstName *string `json:"first_name,omitempty"`
	LastName  *string `json:"last_name,omitempty"`
	Email     *string `json:"email,omitempty"`
	Rate      *int64  `json:"rate,omitempty"`
	RateType  *string `json:"rate_type,omitempty"`
}

// CreatePayrollRunParams are the parameters for creating a payroll run.
type CreatePayrollRunParams struct {
	PeriodStart string `json:"period_start"`
	PeriodEnd   string `json:"period_end"`
}

// CreateLeavePolicyParams are the parameters for creating a leave policy.
type CreateLeavePolicyParams struct {
	Name string `json:"name"`
	Type string `json:"type"`
	Days int    `json:"days"`
}

// CreateLeaveRequestParams are the parameters for creating a leave request.
type CreateLeaveRequestParams struct {
	EmployeeID string  `json:"employee_id"`
	PolicyID   string  `json:"policy_id"`
	StartDate  string  `json:"start_date"`
	EndDate    string  `json:"end_date"`
	Reason     *string `json:"reason,omitempty"`
}

// CreateTimesheetParams are the parameters for creating a timesheet.
type CreateTimesheetParams struct {
	EmployeeID string  `json:"employee_id"`
	Date       string  `json:"date"`
	Hours      float64 `json:"hours"`
}

// GenerateTaxFormParams are the parameters for generating a tax form.
type GenerateTaxFormParams struct {
	EmployeeID string `json:"employee_id"`
	Type       string `json:"type"`
	Year       int    `json:"year"`
}

// ForecastParams are the parameters for payroll forecasting.
type ForecastParams struct {
	Type   string  `json:"type"`
	Period *string `json:"period,omitempty"`
}

func (p *ForecastParams) toMap() map[string]string {
	m := make(map[string]string)
	if p == nil {
		return m
	}
	m["type"] = p.Type
	if p.Period != nil {
		m["period"] = *p.Period
	}
	return m
}

// ListEmployees returns a list of employees.
func (s *PayrollService) ListEmployees(ctx context.Context, params *ListParams) (*ListResponse[Employee], error) {
	path := "/payroll/employees"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[Employee]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetEmployee retrieves an employee by ID.
func (s *PayrollService) GetEmployee(ctx context.Context, id string) (*Employee, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/payroll/employees/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Employee *Employee `json:"employee"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Employee, nil
}

// CreateEmployee creates a new employee.
func (s *PayrollService) CreateEmployee(ctx context.Context, params *CreateEmployeeParams) (*Employee, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/payroll/employees", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Employee *Employee `json:"employee"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Employee, nil
}

// UpdateEmployee updates an existing employee.
func (s *PayrollService) UpdateEmployee(ctx context.Context, id string, params *UpdateEmployeeParams) (*Employee, error) {
	req, err := s.client.newRequest(ctx, http.MethodPatch, fmt.Sprintf("/payroll/employees/%s", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Employee *Employee `json:"employee"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Employee, nil
}

// DeleteEmployee deletes an employee by ID.
func (s *PayrollService) DeleteEmployee(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/payroll/employees/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}

// ListContractors returns a list of contractors.
func (s *PayrollService) ListContractors(ctx context.Context, params *ListParams) (*ListResponse[Contractor], error) {
	path := "/payroll/contractors"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[Contractor]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetContractor retrieves a contractor by ID.
func (s *PayrollService) GetContractor(ctx context.Context, id string) (*Contractor, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/payroll/contractors/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Contractor *Contractor `json:"contractor"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Contractor, nil
}

// CreateContractor creates a new contractor.
func (s *PayrollService) CreateContractor(ctx context.Context, params *CreateContractorParams) (*Contractor, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/payroll/contractors", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Contractor *Contractor `json:"contractor"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Contractor, nil
}

// UpdateContractor updates an existing contractor.
func (s *PayrollService) UpdateContractor(ctx context.Context, id string, params *UpdateContractorParams) (*Contractor, error) {
	req, err := s.client.newRequest(ctx, http.MethodPatch, fmt.Sprintf("/payroll/contractors/%s", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Contractor *Contractor `json:"contractor"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Contractor, nil
}

// DeleteContractor deletes a contractor by ID.
func (s *PayrollService) DeleteContractor(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/payroll/contractors/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}

// ListRuns returns a list of payroll runs.
func (s *PayrollService) ListRuns(ctx context.Context, params *ListParams) (*ListResponse[PayrollRun], error) {
	path := "/payroll/runs"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[PayrollRun]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetRun retrieves a payroll run by ID.
func (s *PayrollService) GetRun(ctx context.Context, id string) (*PayrollRun, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/payroll/runs/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Run *PayrollRun `json:"run"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Run, nil
}

// CreateRun creates a new payroll run.
func (s *PayrollService) CreateRun(ctx context.Context, params *CreatePayrollRunParams) (*PayrollRun, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/payroll/runs", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Run *PayrollRun `json:"run"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Run, nil
}

// ProcessRun processes a payroll run.
func (s *PayrollService) ProcessRun(ctx context.Context, id string) (*PayrollRun, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/payroll/runs/%s/process", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Run *PayrollRun `json:"run"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Run, nil
}

// ListPayslips returns a list of payslips for a payroll run.
func (s *PayrollService) ListPayslips(ctx context.Context, runID string, params *ListParams) (*ListResponse[Payslip], error) {
	m := make(map[string]string)
	m["runId"] = runID
	if params != nil {
		for k, v := range params.toMap() {
			m[k] = v
		}
	}
	path := addQueryParams("/payroll/payslips", m)

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[Payslip]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetPayslip retrieves a payslip by ID.
func (s *PayrollService) GetPayslip(ctx context.Context, id string) (*Payslip, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/payroll/payslips/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Payslip *Payslip `json:"payslip"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Payslip, nil
}

// ListLeavePolicies returns a list of leave policies.
func (s *PayrollService) ListLeavePolicies(ctx context.Context) (*ListResponse[LeavePolicy], error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, "/payroll/leave/policies", nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[LeavePolicy]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateLeavePolicy creates a new leave policy.
func (s *PayrollService) CreateLeavePolicy(ctx context.Context, params *CreateLeavePolicyParams) (*LeavePolicy, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/payroll/leave/policies", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Policy *LeavePolicy `json:"policy"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Policy, nil
}

// ListLeaveRequests returns a list of leave requests.
func (s *PayrollService) ListLeaveRequests(ctx context.Context, params *ListParams) (*ListResponse[LeaveRequest], error) {
	path := "/payroll/leave/requests"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[LeaveRequest]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateLeaveRequest creates a new leave request.
func (s *PayrollService) CreateLeaveRequest(ctx context.Context, params *CreateLeaveRequestParams) (*LeaveRequest, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/payroll/leave/requests", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Request *LeaveRequest `json:"request"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Request, nil
}

// ApproveLeaveRequest approves a leave request.
func (s *PayrollService) ApproveLeaveRequest(ctx context.Context, id string) (*LeaveRequest, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/payroll/leave/requests/%s/approve", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Request *LeaveRequest `json:"request"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Request, nil
}

// RejectLeaveRequest rejects a leave request.
func (s *PayrollService) RejectLeaveRequest(ctx context.Context, id string) (*LeaveRequest, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/payroll/leave/requests/%s/reject", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Request *LeaveRequest `json:"request"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Request, nil
}

// ListTimesheets returns a list of timesheets.
func (s *PayrollService) ListTimesheets(ctx context.Context, params *ListParams) (*ListResponse[Timesheet], error) {
	path := "/payroll/timesheets"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[Timesheet]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateTimesheet creates a new timesheet.
func (s *PayrollService) CreateTimesheet(ctx context.Context, params *CreateTimesheetParams) (*Timesheet, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/payroll/timesheets", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Timesheet *Timesheet `json:"timesheet"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Timesheet, nil
}

// ApproveTimesheet approves a timesheet.
func (s *PayrollService) ApproveTimesheet(ctx context.Context, id string) (*Timesheet, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/payroll/timesheets/%s/approve", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Timesheet *Timesheet `json:"timesheet"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Timesheet, nil
}

// ListTaxForms returns a list of tax forms.
func (s *PayrollService) ListTaxForms(ctx context.Context, params *ListParams) (*ListResponse[TaxForm], error) {
	path := "/payroll/tax-forms"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[TaxForm]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GenerateTaxForm generates a tax form.
func (s *PayrollService) GenerateTaxForm(ctx context.Context, params *GenerateTaxFormParams) (*TaxForm, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/payroll/tax-forms", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		TaxForm *TaxForm `json:"tax_form"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.TaxForm, nil
}

// GetForecasting retrieves payroll forecasting data.
func (s *PayrollService) GetForecasting(ctx context.Context, params *ForecastParams) (json.RawMessage, error) {
	path := "/payroll/forecasting"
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

// GetEquityAnalysis retrieves compensation equity analysis.
func (s *PayrollService) GetEquityAnalysis(ctx context.Context) (json.RawMessage, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, "/payroll/compensation/equity-analysis", nil)
	if err != nil {
		return nil, err
	}

	var resp json.RawMessage
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}
