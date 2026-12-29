package mooted

import (
	"fmt"
	"net/http"
	"time"
)

// ErrorCodeGatewayReplayLimit is returned with HTTP 429 when a bot reads too
// many events it has already received. APIError.Cursor holds the cursor to
// continue from.
const ErrorCodeGatewayReplayLimit = "GATEWAY_REPLAY_LIMIT"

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
	// Cursor is the event cursor sent with GATEWAY_REPLAY_LIMIT errors. Start
	// the next gateway poll after this cursor. It is nil when not sent.
	Cursor *int64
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

// IsNotFound reports whether the API answered with HTTP 404 or code NOT_FOUND.
func (e *APIError) IsNotFound() bool {
	return e != nil && (e.StatusCode == http.StatusNotFound || e.Code == "NOT_FOUND")
}

// UserMessage returns a short message that can be shown to a user. It uses
// fixed text for common HTTP errors and returns the API message for other
// errors when one is present.
func (e *APIError) UserMessage() string {
	if e == nil {
		return "Something went wrong. Please try again."
	}
	switch {
	case e.IsNotFound():
		return "I could not find that."
	case e.StatusCode == http.StatusUnauthorized:
		return "The bot is not signed in correctly. Please ask an admin to check the bot token."
	case e.StatusCode == http.StatusForbidden:
		return "I do not have permission to do that."
	case e.StatusCode == http.StatusTooManyRequests:
		return "I am doing too much at once. Please try again in a moment."
	case e.StatusCode >= 500:
		return "Mooted is having trouble right now. Please try again later."
	case e.Message != "":
		return e.Message
	default:
		return "Something went wrong. Please try again."
	}
}
