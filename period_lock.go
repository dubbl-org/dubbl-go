package dubbl

import (
	"context"
	"net/http"
)

// PeriodLockService handles communication with the period lock related endpoints.
type PeriodLockService struct {
	client *Client
}

// SetPeriodLockParams contains parameters for setting a period lock.
type SetPeriodLockParams struct {
	LockDate string `json:"lockDate"`
}

// Get retrieves the current period lock.
func (s *PeriodLockService) Get(ctx context.Context) (*PeriodLock, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, "/period-lock", nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		PeriodLock *PeriodLock `json:"periodLock"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.PeriodLock, nil
}

// Set sets the period lock date.
func (s *PeriodLockService) Set(ctx context.Context, params *SetPeriodLockParams) (*PeriodLock, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/period-lock", params)
	if err != nil {
		return nil, err
	}

	var resp struct {
		PeriodLock *PeriodLock `json:"periodLock"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.PeriodLock, nil
}

// Remove removes the period lock.
func (s *PeriodLockService) Remove(ctx context.Context) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, "/period-lock", nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}
