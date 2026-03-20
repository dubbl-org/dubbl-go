package dubbl

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// ReportSchedulesService handles communication with the report schedules related endpoints.
type ReportSchedulesService struct {
	client *Client
}

// ReportSchedule represents a report schedule in the Dubbl system.
type ReportSchedule struct {
	ID         string          `json:"id"`
	ReportType string          `json:"reportType,omitempty"`
	Frequency  string          `json:"frequency,omitempty"`
	Recipients []string        `json:"recipients,omitempty"`
	Params     json.RawMessage `json:"params,omitempty"`
	CreatedAt  string          `json:"createdAt,omitempty"`
	UpdatedAt  string          `json:"updatedAt,omitempty"`
}

// CreateReportScheduleParams contains parameters for creating a report schedule.
type CreateReportScheduleParams struct {
	ReportType string          `json:"reportType"`
	Frequency  string          `json:"frequency"`
	Recipients []string        `json:"recipients"`
	Params     json.RawMessage `json:"params,omitempty"`
}

// UpdateReportScheduleParams contains parameters for updating a report schedule.
type UpdateReportScheduleParams struct {
	ReportType *string         `json:"reportType,omitempty"`
	Frequency  *string         `json:"frequency,omitempty"`
	Recipients []string        `json:"recipients,omitempty"`
	Params     json.RawMessage `json:"params,omitempty"`
}

// List returns a paginated list of report schedules.
func (s *ReportSchedulesService) List(ctx context.Context, params *ListParams) (*ListResponse[ReportSchedule], error) {
	path := "/report-schedules"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[ReportSchedule]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a report schedule by ID.
func (s *ReportSchedulesService) Get(ctx context.Context, id string) (*ReportSchedule, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/report-schedules/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		ReportSchedule *ReportSchedule `json:"reportSchedule"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.ReportSchedule, nil
}

// Create creates a new report schedule.
func (s *ReportSchedulesService) Create(ctx context.Context, params *CreateReportScheduleParams) (*ReportSchedule, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/report-schedules", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		ReportSchedule *ReportSchedule `json:"reportSchedule"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.ReportSchedule, nil
}

// Update updates an existing report schedule.
func (s *ReportSchedulesService) Update(ctx context.Context, id string, params *UpdateReportScheduleParams) (*ReportSchedule, error) {
	req, err := s.client.newRequest(ctx, http.MethodPatch, fmt.Sprintf("/report-schedules/%s", id), params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		ReportSchedule *ReportSchedule `json:"reportSchedule"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.ReportSchedule, nil
}

// Delete deletes a report schedule by ID.
func (s *ReportSchedulesService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/report-schedules/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}
