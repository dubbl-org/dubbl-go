package dubbl

import (
	"context"
	"net/http"
)

// AuditLogService handles communication with the audit log related endpoints.
type AuditLogService struct {
	client *Client
}

// AuditLogEntry represents an entry in the audit log.

// AuditLogListParams are the parameters for listing audit log entries.
type AuditLogListParams struct {
	ListParams

	Action     *string `json:"action,omitempty"`
	EntityType *string `json:"entityType,omitempty"`
	EntityID   *string `json:"entityId,omitempty"`
	UserID     *string `json:"userId,omitempty"`
}

func (p *AuditLogListParams) toMap() map[string]string {
	m := make(map[string]string)
	if p == nil {
		return m
	}
	for k, v := range p.ListParams.toMap() {
		m[k] = v
	}
	if p.Action != nil {
		m["action"] = *p.Action
	}
	if p.EntityType != nil {
		m["entityType"] = *p.EntityType
	}
	if p.EntityID != nil {
		m["entityId"] = *p.EntityID
	}
	if p.UserID != nil {
		m["userId"] = *p.UserID
	}
	return m
}

// List returns a paginated list of audit log entries.
func (s *AuditLogService) List(ctx context.Context, params *AuditLogListParams) (*ListResponse[AuditLogEntry], error) {
	path := "/audit-log"
	if params != nil {
		path = addQueryParams(path, params.toMap())
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp ListResponse[AuditLogEntry]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
