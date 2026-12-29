# mooted-go

A Go client for the Mooted chat API.

## Install

Go 1.24 or newer is required.

```sh
go get github.com/nebuff/mooted-go
```

## Quick start

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/nebuff/mooted-go"
)

func main() {
	client := mooted.New(os.Getenv("MOOTED_BOT_TOKEN"), mooted.WithUserAgent("my-bot/1.0"))

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	me, err := client.GetCurrentBot(ctx)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Bot:", me.Username)
}
```

The client sends `Authorization: Bot <token>` on every request. The default base URL is `https://mooted.app/api/v1`.

## Options

Pass options to `New` or `NewWebhook`:

- `WithBaseURL(url)` sets a different API base URL.
- `WithHTTPClient(httpClient)` sets the HTTP client.
- `WithUserAgent(agent)` sets the User-Agent header.

The client is safe for concurrent use. Every API method takes a `context.Context`.

## Examples

Send a message:

```go
msg, err := client.SendMessage(ctx, channelID, mooted.MessageOptions{
	Content: "Hello from mooted-go",
})
if err != nil {
	return err
}
fmt.Println("Message ID:", msg.ID)
```

Read messages:

```go
messages, err := client.ListMessages(ctx, channelID, &mooted.ListMessagesOptions{
	Limit: 50,
})
```

Send a reply:

```go
msg, err := client.SendMessage(ctx, channelID, mooted.MessageOptions{
	Content:   "This is a reply",
	ReplyToID: mooted.Ptr(parentMessageID),
})
```

Read events with long polling:

```go
gateway := client.Gateway()

err := gateway.Run(ctx, func(ctx context.Context, event mooted.Event) error {
	if event.Type == mooted.EventMessageCreate {
		var msg mooted.Message
		if err := event.Decode(&msg); err != nil {
			return err
		}
		fmt.Println("New message:", msg.Content)
	}
	return nil
})
```

`Gateway` also has `Info`, `Poll`, and `RunFrom`. Mooted has no WebSocket gateway. Save `batch.Cursor` or use `OnCursor` to resume later.

When the API returns `GATEWAY_REPLAY_LIMIT`, `Run` and `RunFrom` move to the cursor in the error and continue. Set `gateway.RetryUnauthorized = 30 * time.Second` to retry a 401 response after a fixed delay. Without this setting, a 401 stops the loop.

Send a webhook message without a bot token:

```go
webhook, err := mooted.NewWebhook(webhookURL)
if err != nil {
	return err
}

msg, err := webhook.Send(ctx, mooted.WebhookMessageOptions{
	Content: "Hello from a webhook",
})
```

Keep webhook URLs secret. The client does not log them.

## Optional fields

Request structs use `Optional[T]` for fields with three states: omit, set, or set to JSON null.

```go
opts := mooted.EditChannelOptions{
	Name:     mooted.Some("new-name"),
	Position: mooted.Null[int](),
}
```

- `Some(value)` sends a value.
- `Null[T]()` sends JSON null.
- The zero value is omitted.
- `Ptr(value)` helps set optional pointer fields.
- `Optional[T]` has `IsSet`, `IsNull`, and `Get`.

Use `PageOptions` with `limit` and `after` list endpoints. Use `BeforeOptions` with `limit` and `before` list endpoints.

## Helpers

- `User.Name()` returns the display name, or the username when it is empty.
- `User.Mention()` returns `<@id>` for a user, or `<@publicId>` when the ID is zero.
- `User.IsBot()` reports whether the user is a bot.
- `Member.HasPermission("sendMessages")` checks community-level permissions. Owners and administrators return true.
- `NoMentions()` returns mention rules that notify nobody: `AllowedMentions: mooted.NoMentions()`.
- `APIError.IsNotFound()` reports a 404 or `NOT_FOUND` error.
- `APIError.UserMessage()` returns a short message for chat.

## API areas

The `mooted` package covers:

- Bot account, communities, discovery, presence, and bot profile
- Channels and categories
- Messages, reactions, pins, typing, and direct messages
- Members, presences, bans, and member roles
- Roles
- Application commands
- Interactions: replies, follow-ups, updates, modals, autocomplete, and deferred responses
- Gateway long polling and event types
- Webhooks, including webhooks created by a bot
- Invites
- Audit log
- Custom emojis
- Stickers
- Forum posts and replies
- Polls
- Community events
- Voice states, moving members, and disconnecting members

Exported items have Go doc comments. See `go doc github.com/nebuff/mooted-go` for the full list.

## Errors and rate limits

API errors return `*mooted.APIError`. Use `errors.As` to read it.

```go
var apiErr *mooted.APIError
if errors.As(err, &apiErr) {
	fmt.Println(apiErr.StatusCode, apiErr.Code, apiErr.Message)
}
```

The client keeps a local limit of 120 requests per minute for bot REST calls. It reads `X-RateLimit-*` headers and updates its budget. On HTTP 429, it waits for the retry delay and tries again up to 3 times. It stops early when the context ends. `GATEWAY_REPLAY_LIMIT` is not retried with the same cursor; `Gateway` moves to `APIError.Cursor` instead.

Interaction responses and gateway long polls do not use the bot REST budget.

## API notes

- The API has no documented endpoint to create or upload stickers. The client can list stickers.
- The API has no documented endpoint for bot poll voting. The client can create, get, and end polls. Delete a poll message with `DeleteMessage`.
- A forum post tag must already be defined on the forum. Otherwise the API returns a 400 error.
- To clear an event end time, use `mooted.Null[string]()` for `ScheduledEnd`.
- To create an invite that never expires, use `mooted.Ptr(0)` for `ExpiresIn`.
- `MessageDeleteEvent` has `MessageID` and `AuthorID` aliases, plus `Author`, `Attachments`, `Pinned`, and `CreatedAt` when the API sends them.
- `previousContent` is on `MessageUpdateEvent`, not `Message`.
- Member events have optional `User` and `Nickname` fields. The public docs list only `userId`, `roleIds`, nickname, and timeout for these events. Fall back to `GetUser` or `GetMember` when the fields are empty.
- `EditMember` sends `timeoutUntil` as RFC 3339, for example `2026-11-08T13:00:00Z`. The live API accepts this form and the `.000Z` form.
