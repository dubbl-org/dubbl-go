package dubbl

import (
	"context"
	"fmt"
	"net/http"
)

// AccrualSchedulesService handles communication with the accrual schedules related endpoints.
type AccrualSchedulesService struct {
	client *Client
}

// AccrualSchedule represents an accrual schedule in the Dubbl system.

// CreateAccrualScheduleParams contains parameters for creating an accrual schedule.
type CreateAccrualScheduleParams struct {
	EntryID   string `json:"entryId"`
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
	Frequency string `json:"frequency"`
	Amount    int64  `json:"amount"`
}

// List returns a paginated list of accrual schedules.
func (s *AccrualSchedulesService) List(ctx context.Context, params *ListParams) (*ListResponse[AccrualSchedule], error) {
	path := "/accrual-schedules"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[AccrualSchedule]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves an accrual schedule by ID.
func (s *AccrualSchedulesService) Get(ctx context.Context, id string) (*AccrualSchedule, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/accrual-schedules/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		AccrualSchedule *AccrualSchedule `json:"accrualSchedule"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.AccrualSchedule, nil
}

// Create creates a new accrual schedule.
func (s *AccrualSchedulesService) Create(ctx context.Context, params *CreateAccrualScheduleParams) (*AccrualSchedule, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/accrual-schedules", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		AccrualSchedule *AccrualSchedule `json:"accrualSchedule"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.AccrualSchedule, nil
}

// Delete deletes an accrual schedule by ID.
func (s *AccrualSchedulesService) Delete(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/accrual-schedules/%s", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}
