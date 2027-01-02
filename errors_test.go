package mooted

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestErrorCodeConstants(t *testing.T) {
	cases := []struct {
		name string
		got  string
		want string
	}{
		{"INVALID_TOKEN", ErrorCodeInvalidToken, "INVALID_TOKEN"},
		{"MISSING_PERMISSIONS", ErrorCodeMissingPermissions, "MISSING_PERMISSIONS"},
		{"BOT_SUSPENDED", ErrorCodeBotSuspended, "BOT_SUSPENDED"},
		{"CANNOT_DM", ErrorCodeCannotDM, "CANNOT_DM"},
		{"NOT_FOUND", ErrorCodeNotFound, "NOT_FOUND"},
		{"ALREADY_RESPONDED", ErrorCodeAlreadyResponded, "ALREADY_RESPONDED"},
		{"GATEWAY_LIMIT", ErrorCodeGatewayLimit, "GATEWAY_LIMIT"},
		{"GATEWAY_RATE_LIMIT", ErrorCodeGatewayRateLimit, "GATEWAY_RATE_LIMIT"},
		{"GATEWAY_REPLAY_LIMIT", ErrorCodeGatewayReplayLimit, "GATEWAY_REPLAY_LIMIT"},
		{"INTERACTION_LIMIT", ErrorCodeInteractionLimit, "INTERACTION_LIMIT"},
		{"VERIFICATION_REQUIRED", ErrorCodeVerificationRequired, "VERIFICATION_REQUIRED"},
		{"MISSING_INTENT", ErrorCodeMissingIntent, "MISSING_INTENT"},
		{"NOT_RESPONDED", ErrorCodeNotResponded, "NOT_RESPONDED"},
		{"INTERACTION_EXPIRED", ErrorCodeInteractionExpired, "INTERACTION_EXPIRED"},
		{"FOLLOWUP_LIMIT", ErrorCodeFollowupLimit, "FOLLOWUP_LIMIT"},
		{"WEBHOOK_LIMIT", ErrorCodeWebhookLimit, "WEBHOOK_LIMIT"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got != tc.want {
				t.Errorf("constant = %q, want %q", tc.got, tc.want)
			}
		})
	}
}

func TestReadAPIErrorCursor(t *testing.T) {
	resp := &http.Response{
		StatusCode: http.StatusTooManyRequests,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(`{"error":"Too many events read again.","code":"GATEWAY_REPLAY_LIMIT","retryAfter":5,"cursor":21965}`)),
	}
	apiErr := readAPIError(resp)
	if apiErr.StatusCode != http.StatusTooManyRequests || apiErr.Code != ErrorCodeGatewayReplayLimit || apiErr.Message != "Too many events read again." {
		t.Errorf("APIError = %+v", apiErr)
	}
	if apiErr.Cursor == nil || *apiErr.Cursor != 21965 {
		t.Errorf("Cursor = %v, want 21965", apiErr.Cursor)
	}
	if apiErr.RetryAfter != 5*time.Second {
		t.Errorf("RetryAfter = %v, want 5s", apiErr.RetryAfter)
	}

	noCursor := &http.Response{
		StatusCode: http.StatusNotFound,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(`{"error":"not found","code":"NOT_FOUND"}`)),
	}
	if got := readAPIError(noCursor); got.Cursor != nil {
		t.Errorf("Cursor = %v, want nil", got.Cursor)
	}
}

func TestAPIErrorHelpers(t *testing.T) {
	cursor := int64(21965)
	cases := []struct {
		name string
		err  *APIError
		want string
	}{
		{
			name: "nil",
			err:  nil,
			want: "Something went wrong. Please try again.",
		},
		{
			name: "not found status",
			err:  &APIError{StatusCode: http.StatusNotFound},
			want: "I could not find that.",
		},
		{
			name: "not found code",
			err:  &APIError{StatusCode: http.StatusBadRequest, Code: "NOT_FOUND"},
			want: "I could not find that.",
		},
		{
			name: "unauthorized",
			err:  &APIError{StatusCode: http.StatusUnauthorized},
			want: "The bot is not signed in correctly. Please ask an admin to check the bot token.",
		},
		{
			name: "forbidden",
			err:  &APIError{StatusCode: http.StatusForbidden},
			want: "I do not have permission to do that.",
		},
		{
			name: "rate limited",
			err:  &APIError{StatusCode: http.StatusTooManyRequests, Code: ErrorCodeGatewayReplayLimit, Cursor: &cursor},
			want: "I am doing too much at once. Please try again in a moment.",
		},
		{
			name: "server error",
			err:  &APIError{StatusCode: http.StatusBadGateway},
			want: "Mooted is having trouble right now. Please try again later.",
		},
		{
			name: "api message fallback",
			err:  &APIError{StatusCode: http.StatusBadRequest, Message: "content is too long"},
			want: "content is too long",
		},
		{
			name: "empty fallback",
			err:  &APIError{StatusCode: http.StatusBadRequest},
			want: "Something went wrong. Please try again.",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.err.UserMessage(); got != tc.want {
				t.Errorf("UserMessage() = %q, want %q", got, tc.want)
			}
		})
	}

	if (&APIError{StatusCode: http.StatusNotFound}).IsNotFound() != true {
		t.Error("404 IsNotFound() = false, want true")
	}
	if (&APIError{StatusCode: http.StatusBadRequest, Code: "NOT_FOUND"}).IsNotFound() != true {
		t.Error("NOT_FOUND code IsNotFound() = false, want true")
	}
	if (&APIError{StatusCode: http.StatusForbidden}).IsNotFound() != false {
		t.Error("403 IsNotFound() = true, want false")
	}
	var nilErr *APIError
	if nilErr.IsNotFound() {
		t.Error("nil IsNotFound() = true, want false")
	}
}
