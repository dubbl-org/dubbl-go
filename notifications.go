package dubbl

import (
	"context"
	"fmt"
	"net/http"
)

// NotificationsService handles communication with the notifications related endpoints.
type NotificationsService struct {
	client *Client
}

// Notification represents a notification in the Dubbl system.

// List returns a paginated list of notifications.
func (s *NotificationsService) List(ctx context.Context, params *ListParams) (*ListResponse[Notification], error) {
	path := "/notifications"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[Notification]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// MarkRead marks a notification as read.
func (s *NotificationsService) MarkRead(ctx context.Context, id string) error {
	req, err := s.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/notifications/%s/read", id), nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}

// MarkAllRead marks all notifications as read.
func (s *NotificationsService) MarkAllRead(ctx context.Context) error {
	req, err := s.client.newRequest(ctx, http.MethodPost, "/notifications/read-all", nil)
	if err != nil {
		return err
	}
	return s.client.do(req, nil)
}
