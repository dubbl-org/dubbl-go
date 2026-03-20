package dubbl

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Error represents an API error returned by the Dubbl API.
type Error struct {
	StatusCode int
	Message    string
	Err        error
}

// Error returns a string representation of the API error.
func (e *Error) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("dubbl: %d %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("dubbl: %d %s", e.StatusCode, http.StatusText(e.StatusCode))
}

// Unwrap returns the underlying error.
func (e *Error) Unwrap() error {
	return e.Err
}

// parseError reads the response body and constructs an Error.
func parseError(resp *http.Response) *Error {
	apiErr := &Error{
		StatusCode: resp.StatusCode,
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		apiErr.Message = http.StatusText(resp.StatusCode)
		apiErr.Err = err
		return apiErr
	}

	var errResp struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(body, &errResp); err == nil && errResp.Error != "" {
		apiErr.Message = errResp.Error
	} else {
		apiErr.Message = http.StatusText(resp.StatusCode)
	}

	return apiErr
}

// IsNotFound returns true if the error is a 404 Not Found error.
func IsNotFound(err error) bool {
	if e, ok := err.(*Error); ok {
		return e.StatusCode == http.StatusNotFound
	}
	return false
}

// IsForbidden returns true if the error is a 403 Forbidden error.
func IsForbidden(err error) bool {
	if e, ok := err.(*Error); ok {
		return e.StatusCode == http.StatusForbidden
	}
	return false
}

// IsUnauthorized returns true if the error is a 401 Unauthorized error.
func IsUnauthorized(err error) bool {
	if e, ok := err.(*Error); ok {
		return e.StatusCode == http.StatusUnauthorized
	}
	return false
}

// IsConflict returns true if the error is a 409 Conflict error.
func IsConflict(err error) bool {
	if e, ok := err.(*Error); ok {
		return e.StatusCode == http.StatusConflict
	}
	return false
}
