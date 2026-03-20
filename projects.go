package dubbl

import (
	"context"
	"fmt"
	"net/http"
)

// ProjectsService handles communication with the projects related endpoints.
type ProjectsService struct {
	client *Client
}

// Project represents a project in the Dubbl system.

// TimeEntry represents a time entry on a project.

// Task represents a task within a project.

// Milestone represents a milestone within a project.

// ProjectListParams are the parameters for listing projects.
type ProjectListParams struct {
	ListParams

	// Status filters projects by status.
	Status *string `json:"status,omitempty"`

	// ContactID filters projects by contact.
	ContactID *string `json:"contact_id,omitempty"`
}

func (p *ProjectListParams) toMap() map[string]string {
	m := make(map[string]string)
	if p == nil {
		return m
	}
	for k, v := range p.ListParams.toMap() {
		m[k] = v
	}
	if p.Status != nil {
		m["status"] = *p.Status
	}
	if p.ContactID != nil {
		m["contact_id"] = *p.ContactID
	}
	return m
}

// CreateProjectParams are the parameters for creating a project.
type CreateProjectParams struct {
	Name         string  `json:"name"`
	Description  *string `json:"description,omitempty"`
	ContactID    *string `json:"contact_id,omitempty"`
	StartDate    *string `json:"start_date,omitempty"`
	EndDate      *string `json:"end_date,omitempty"`
	Budget       *int64  `json:"budget,omitempty"`
	CurrencyCode *string `json:"currency_code,omitempty"`
}

// UpdateProjectParams are the parameters for updating a project.
type UpdateProjectParams struct {
	Name         *string `json:"name,omitempty"`
	Description  *string `json:"description,omitempty"`
	ContactID    *string `json:"contact_id,omitempty"`
	Status       *string `json:"status,omitempty"`
	StartDate    *string `json:"start_date,omitempty"`
	EndDate      *string `json:"end_date,omitempty"`
	Budget       *int64  `json:"budget,omitempty"`
	CurrencyCode *string `json:"currency_code,omitempty"`
}

// CreateTimeEntryParams are the parameters for creating a time entry.
type CreateTimeEntryParams struct {
	Date        string   `json:"date"`
	Hours       float64  `json:"hours"`
	Description *string  `json:"description,omitempty"`
	TaskID      *string  `json:"task_id,omitempty"`
	IsBillable  *bool    `json:"is_billable,omitempty"`
}

// CreateTaskParams are the parameters for creating a task.
type CreateTaskParams struct {
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	Status      *string `json:"status,omitempty"`
}

// CreateMilestoneParams are the parameters for creating a milestone.
type CreateMilestoneParams struct {
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	DueDate     *string `json:"due_date,omitempty"`
}

// ProgressInvoiceParams are the parameters for creating a progress invoice.
type ProgressInvoiceParams struct {
	Percentage *float64 `json:"percentage,omitempty"`
	Amount     *int64   `json:"amount,omitempty"`
}

// List returns a list of projects.
func (s *ProjectsService) List(ctx context.Context, params *ProjectListParams) (*ListResponse[Project], error) {
	path := "/projects"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[Project]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a project by ID.
func (s *ProjectsService) Get(ctx context.Context, id string) (*Project, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/projects/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Project *Project `json:"project"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Project, nil
}

// Create creates a new project.
func (s *ProjectsService) Create(ctx context.Context, params *CreateProjectParams) (*Project, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/projects", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Project *Project `json:"project"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Project, nil
}

// Update updates an existing project.
func (s *ProjectsService) Update(ctx context.Context, id string, params *UpdateProjectParams) (*Project, error) {
	req, err := s.client.newRequest(ctx, http.MethodPatch, fmt.Sprintf("/projects/%s", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Project *Project `json:"project"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Project, nil
}

// Delete deletes a project by ID.
func (s *ProjectsService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/projects/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}

// ListTimeEntries returns a list of time entries for a project.
func (s *ProjectsService) ListTimeEntries(ctx context.Context, projectID string, params *ListParams) (*ListResponse[TimeEntry], error) {
	path := fmt.Sprintf("/projects/%s/time-entries", projectID)
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[TimeEntry]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateTimeEntry creates a new time entry for a project.
func (s *ProjectsService) CreateTimeEntry(ctx context.Context, projectID string, params *CreateTimeEntryParams) (*TimeEntry, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/projects/%s/time-entries", projectID), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		TimeEntry *TimeEntry `json:"time_entry"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.TimeEntry, nil
}

// ListTasks returns a list of tasks for a project.
func (s *ProjectsService) ListTasks(ctx context.Context, projectID string, params *ListParams) (*ListResponse[Task], error) {
	path := fmt.Sprintf("/projects/%s/tasks", projectID)
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[Task]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateTask creates a new task for a project.
func (s *ProjectsService) CreateTask(ctx context.Context, projectID string, params *CreateTaskParams) (*Task, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/projects/%s/tasks", projectID), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Task *Task `json:"task"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Task, nil
}

// ListMilestones returns a list of milestones for a project.
func (s *ProjectsService) ListMilestones(ctx context.Context, projectID string, params *ListParams) (*ListResponse[Milestone], error) {
	path := fmt.Sprintf("/projects/%s/milestones", projectID)
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[Milestone]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateMilestone creates a new milestone for a project.
func (s *ProjectsService) CreateMilestone(ctx context.Context, projectID string, params *CreateMilestoneParams) (*Milestone, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/projects/%s/milestones", projectID), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Milestone *Milestone `json:"milestone"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Milestone, nil
}

// CreateInvoice creates an invoice from a project.
func (s *ProjectsService) CreateInvoice(ctx context.Context, projectID string) (*Invoice, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/projects/%s/invoice", projectID), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Invoice *Invoice `json:"invoice"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Invoice, nil
}

// CreateProgressInvoice creates a progress invoice from a project.
func (s *ProjectsService) CreateProgressInvoice(ctx context.Context, projectID string, params *ProgressInvoiceParams) (*Invoice, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/projects/%s/progress-invoice", projectID), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Invoice *Invoice `json:"invoice"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Invoice, nil
}
