# Client and options

## New

`New` creates a bot API client:

```go
func New(token string, opts ...Option) *Client
```

The token is sent as `Authorization: Bot <token>` on every request. Use a bot
token, not a user token. A client is safe for concurrent use.

```go
client := mooted.New(os.Getenv("MOOTED_BOT_TOKEN"))
```

## Options

Pass options to `New`. The same `Option` type is used by `NewWebhook`.

| Option | Effect |
| --- | --- |
| `WithBaseURL(url string) Option` | Sets the API base URL. A trailing slash is removed. Empty values are ignored. |
| `WithHTTPClient(httpClient *http.Client) Option` | Sets the HTTP client. A nil value is ignored. |
| `WithUserAgent(userAgent string) Option` | Sets the `User-Agent` header. Empty values are ignored. |

Defaults:

- `DefaultBaseURL` is `"https://mooted.app/api/v1"`.
- `DefaultUserAgent` is `"mooted-go/1.0"`.
- The default `http.Client` has a 60 second timeout.
- `DefaultRateLimit` is `120` requests per minute.

```go
client := mooted.New(token,
	mooted.WithBaseURL("https://mooted.example/api/v1"),
	mooted.WithHTTPClient(&http.Client{Timeout: 20 * time.Second}),
	mooted.WithUserAgent("my-bot/1.0"),
)
```

`WithBaseURL` is not used by `WebhookClient`. A webhook URL is the full URL.

## Rate limit handling

The client keeps a local limit of `DefaultRateLimit` requests per minute. It
reads these response headers and updates its budget:

- `X-RateLimit-Limit`
- `X-RateLimit-Remaining`
- `X-RateLimit-Reset` as Unix seconds

If the budget is empty, the client waits for the reset time before it sends the
next request. Headers with `X-RateLimit-Scope: interaction` are ignored.

On HTTP 429, the client waits for the delay in `APIError.RetryAfter`. That value
comes from the `Retry-After` header or the JSON `retryAfter` field. If neither is
present, the client waits one second. It retries up to 3 times. It does not
retry these codes:

- `ErrorCodeInteractionLimit`: the call limit for one interaction is fixed.
- `ErrorCodeGatewayReplayLimit`: the gateway loop moves to the cursor instead.

If the context ends while the client waits, the method returns the context
error.

Interaction responses and gateway long polls do not use the bot REST budget.
Most other calls do. See [Gateway](gateway.md) and
[Commands and interactions](commands.md).

## Optional fields

Request structs use `Optional[T]` for fields with three states: omitted, set to
a value, or set to JSON null.

- `Some(value)` returns an `Optional` set to the value.
- `Null[T]()` returns an `Optional` that sends JSON null.
- `Ptr(value)` returns a pointer to a value. Use it for pointer fields.
- `Optional.IsSet()` reports whether the field was set to a value or to null.
- `Optional.IsNull()` reports whether the field was set to null.
- `Optional.Get()` returns the value and true, or the zero value and false when
  the field is unset or null.

An unset `Optional` is omitted when the struct is encoded.

```go
opts := mooted.EditChannelOptions{
	Name:     mooted.Some("new-name"),
	Position: mooted.Null[int](),
}

name, ok := opts.Name.Get()
```

`Ptr` helps with request fields that use pointers, such as `ReplyToID` and
`Position`:

```go
opts := mooted.MessageOptions{
	Content:   "This is a reply",
	ReplyToID: mooted.Ptr(parentMessageID),
}
```

## Paging options

`PageOptions` selects a page for endpoints that use `limit` and `after`:

```go
type PageOptions struct {
	Limit int
	After int64
}
```

`BeforeOptions` selects a page for endpoints that use `limit` and `before`:

```go
type BeforeOptions struct {
	Limit int
	Before int64
}
```

Zero values omit that query parameter. `ListMembersOptions` in
[Members](members.md) has its own fields.

## Discovery and bot account

`Discovery` calls `GET /api/v1` and returns API metadata:

```go
type Discovery struct {
	Name           string
	Version        string
	BaseURL        string
	Documentation  string
	OpenAPI        string
	LLMS           string
	Authentication DiscoveryAuth
}

type DiscoveryAuth struct {
	Header      string
	Format      string
	RequiredFor string
}
```

```go
info, err := client.Discovery(ctx)
if err != nil {
	return err
}
fmt.Println(info.Name, info.Version, info.Documentation)
```

`GetCurrentBot` returns the bot account that owns the token:

```go
bot, err := client.GetCurrentBot(ctx)
```

### Presence

`SetPresence` sets the bot status and activity in every community. An empty
status uses `"online"`. An empty activity clears the activity text.

```go
func (c *Client) SetPresence(ctx context.Context, status PresenceStatus, activity string) error
```

The status constants are `PresenceOnline`, `PresenceIdle`, `PresenceDND` and
`PresenceInvisible`.

```go
err := client.SetPresence(ctx, mooted.PresenceOnline, "Watching deploys")
```
