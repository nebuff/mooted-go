package mooted

import (
	"fmt"
	"time"
)

// APIError is returned when the Mooted API answers with a non-success HTTP status.
type APIError struct {
	// StatusCode is the HTTP status code, for example 404.
	StatusCode int
	// Code is the stable API error code, for example "NOT_FOUND". It is empty
	// when the API did not send a code.
	Code string
	// Message is the human-readable error text from the API "error" field.
	Message string
	// RetryAfter is the wait time taken from the Retry-After header or the
	// retryAfter field. It is zero when the API did not send one.
	RetryAfter time.Duration
}

// Error returns a short description of the API error.
func (e *APIError) Error() string {
	if e == nil {
		return "mooted: <nil APIError>"
	}
	switch {
	case e.Code != "" && e.Message != "":
		return fmt.Sprintf("mooted: %s (%d): %s", e.Code, e.StatusCode, e.Message)
	case e.Code != "":
		return fmt.Sprintf("mooted: %s (%d)", e.Code, e.StatusCode)
	case e.Message != "":
		return fmt.Sprintf("mooted: HTTP %d: %s", e.StatusCode, e.Message)
	default:
		return fmt.Sprintf("mooted: HTTP %d", e.StatusCode)
	}
}
