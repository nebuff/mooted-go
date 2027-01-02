# Errors

## APIError

API errors return `*APIError`. Use `errors.As` to read it:

```go
var apiErr *mooted.APIError
if errors.As(err, &apiErr) {
	fmt.Println(apiErr.StatusCode, apiErr.Code, apiErr.Message)
}
```

`APIError` has these fields:

- `StatusCode int`: the HTTP status code.
- `Code string`: the stable API error code, or empty when the API did not send
  one.
- `Message string`: the human readable text from the JSON `error` field, or the
  HTTP status text when the body has no message.
- `RetryAfter time.Duration`: the wait time from the `Retry-After` header or the
  JSON `retryAfter` field. It is zero when the API did not send one.
- `Cursor *int64`: the event cursor sent with `GATEWAY_REPLAY_LIMIT` errors. It
  is nil when not sent.

`APIError.Error()` returns a short description. It includes the code and status
when a code is present, such as `mooted: NOT_FOUND (404): not found`. It does
not include the request URL, so a webhook token cannot leak through an error.

### IsNotFound

```go
func (e *APIError) IsNotFound() bool
```

`IsNotFound` reports whether the API answered with HTTP 404 or code
`NOT_FOUND`. It returns false for a nil error.

```go
if apiErr.IsNotFound() {
	// The resource does not exist or the bot cannot see it.
}
```

### UserMessage

```go
func (e *APIError) UserMessage() string
```

`UserMessage` returns a short message that can be shown to a user. It uses
fixed text for common errors:

- A nil error or unknown error: "Something went wrong. Please try again."
- Not found: "I could not find that."
- HTTP 401: "The bot is not signed in correctly. Please ask an admin to check
  the bot token."
- HTTP 403: "I do not have permission to do that."
- HTTP 429: "I am doing too much at once. Please try again in a moment."
- HTTP 500 or higher: "Mooted is having trouble right now. Please try again
  later."

For other errors, it returns `APIError.Message` when that is not empty.

```go
if err != nil {
	var apiErr *mooted.APIError
	if errors.As(err, &apiErr) {
		reply(apiErr.UserMessage())
	}
}
```

## Error code constants

All codes are exported as constants in `errors.go`:

| Constant | API code | HTTP status | Meaning |
| --- | --- | --- | --- |
| `ErrorCodeInvalidToken` | `INVALID_TOKEN` | 401 | The Authorization header is missing or malformed, or the token was reset or revoked. |
| `ErrorCodeMissingPermissions` | `MISSING_PERMISSIONS` | 403 | The bot lacks the needed permission, or a channel overwrite denies it. |
| `ErrorCodeBotSuspended` | `BOT_SUSPENDED` | 403 | The bot or its owner is suspended. |
| `ErrorCodeCannotDM` | `CANNOT_DM` | 403 | A direct message cannot be delivered. |
| `ErrorCodeNotFound` | `NOT_FOUND` | 404 | The resource does not exist or the bot cannot see it. Unknown API paths also return it. |
| `ErrorCodeAlreadyResponded` | `ALREADY_RESPONDED` | 409 | The interaction already has a response. |
| `ErrorCodeGatewayLimit` | `GATEWAY_LIMIT` | 429 | Too many open gateway polls. |
| `ErrorCodeGatewayRateLimit` | `GATEWAY_RATE_LIMIT` | 429 | Too many gateway polls started in a minute. |
| `ErrorCodeGatewayReplayLimit` | `GATEWAY_REPLAY_LIMIT` | 429 | Too many events read a second time. `APIError.Cursor` holds the cursor to continue from. |
| `ErrorCodeInteractionLimit` | `INTERACTION_LIMIT` | 429 | Too many calls for one interaction. |
| `ErrorCodeVerificationRequired` | `VERIFICATION_REQUIRED` | 403 | The bot is in 100 or more communities and needs verification for intent data. |
| `ErrorCodeMissingIntent` | `MISSING_INTENT` | 403 | A required privileged intent is off. |
| `ErrorCodeNotResponded` | `NOT_RESPONDED` | 404 | The interaction has no response yet, the response has no message, or the interaction expired. |
| `ErrorCodeInteractionExpired` | `INTERACTION_EXPIRED` | 404 | The interaction is unknown or the time to respond has passed. |
| `ErrorCodeFollowupLimit` | `FOLLOWUP_LIMIT` | 400 | The interaction already has the maximum of 5 follow ups. |
| `ErrorCodeWebhookLimit` | `WEBHOOK_LIMIT` | 400 | The community already has the maximum of 15 webhooks. |

Use the constants with `APIError.Code`:

```go
if apiErr != nil && apiErr.Code == mooted.ErrorCodeGatewayReplayLimit {
	cursor := *apiErr.Cursor
	fmt.Println("Continue after", cursor)
}
```

`errors.Is` compares error values, not `APIError.Code`. Check `apiErr.Code`
directly, or use `APIError.IsNotFound` for not found errors.

## RetryAfter and 429 responses

For bot REST calls, the client handles HTTP 429 automatically. It waits for
`APIError.RetryAfter` and retries up to 3 times. It does not retry these codes:

- `ErrorCodeInteractionLimit`: the call limit for one interaction is fixed.
- `ErrorCodeGatewayReplayLimit`: the gateway loop moves to the cursor instead.

For `Gateway`, `GATEWAY_REPLAY_LIMIT` moves to `APIError.Cursor` and continues.
If `Cursor` is nil, the loop returns the error. See [Gateway](gateway.md).

For `WebhookClient`, the client waits for `RetryAfter` and retries a 429 up to 2
times.

Always check `RetryAfter` when you handle a 429 yourself. It can come from the
`Retry-After` header in seconds or HTTP date form, or from the JSON
`retryAfter` field in seconds.
