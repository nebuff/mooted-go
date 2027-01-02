# Gateway

## Overview

Mooted has no WebSocket gateway. The gateway sends events through HTTP long
polling. Use `Client.Gateway` to get a `*Gateway` helper:

```go
gateway := client.Gateway()
```

`Gateway` has these exported fields:

- `OnCursor func(cursor int64)`: called after each successful poll with the new
  cursor. It runs after the events in the batch are handled.
- `RetryUnauthorized time.Duration`: when positive, `Run` and `RunFrom` wait
  this long after a 401 response and poll again. When zero, a 401 stops the
  loop.

The helper is connected to the client and uses its options and HTTP client.

## Gateway info

```go
func (g *Gateway) Info(ctx context.Context) (*GatewayInfo, error)
```

`GatewayInfo` has `Transport`, `EventsURL`, `Cursor`, `PollTimeout` and
`Bot GatewayBot`. `Cursor` is the newest event cursor. Use it as the first
`after` value. `PollTimeout` is the long poll wait in milliseconds.

`GatewayBot` has `ApplicationID`, `UserID`, `Username`, `Name`, `Bio`,
`BannerURL`, `Public`, `UserInstall`, `MessageContent`, `MembersIntent`,
`PresenceIntent`, `HasToken`, `Online` and `IconURL`.

`Info` counts toward the bot REST budget.

```go
info, err := gateway.Info(ctx)
if err != nil {
	return err
}
fmt.Println(info.Cursor, info.PollTimeout, info.Bot.Username)
```

## Poll events

```go
func (g *Gateway) Poll(ctx context.Context, after int64) (*EventBatch, error)
```

`Poll` waits for events after the cursor, up to the poll timeout. It does not
count toward the bot REST budget. `EventBatch` has `Events []Event` and
`Cursor int64`. Always continue from `Cursor`, even when `Events` is empty.

```go
batch, err := gateway.Poll(ctx, info.Cursor)
if err != nil {
	return err
}
for _, event := range batch.Events {
	fmt.Println(event.ID, event.Type)
}
cursor := batch.Cursor
```

## Run and RunFrom

```go
func (g *Gateway) Run(ctx context.Context, handler EventHandler) error
func (g *Gateway) RunFrom(ctx context.Context, cursor int64, handler EventHandler) error
```

`Run` calls `Info` and starts after the newest cursor. `RunFrom` starts after
the cursor you pass. Use `RunFrom(ctx, 0, handler)` to read all events kept from
the last seven days.

`EventHandler` is `func(ctx context.Context, event Event) error`. If a handler
returns an error, the loop stops and returns that error. A nil handler returns
an error.

```go
err := gateway.Run(ctx, func(ctx context.Context, event mooted.Event) error {
	switch event.Type {
	case mooted.EventMessageCreate:
		var msg mooted.Message
		if err := event.Decode(&msg); err != nil {
			return err
		}
		fmt.Println("New message:", msg.Content)
	case mooted.EventInteractionCreate:
		var interaction mooted.Interaction
		if err := event.Decode(&interaction); err != nil {
			return err
		}
		return client.DeferInteraction(ctx, interaction.ID, false)
	}
	return nil
})
```

Save the cursor to resume after a restart:

```go
gateway.OnCursor = func(cursor int64) {
	if err := saveCursor(cursor); err != nil {
		log.Println("save cursor:", err)
	}
}
```

## Event type

`Event` has `ID int64`, `Type string` and `Data json.RawMessage`.

```go
func (e Event) Decode(v any) error
```

`Decode` unmarshals the event data into `v`. It uses `json.Number` for numbers
in interface values such as `Interaction.Options`. It returns nil when `Data`
is empty or null.

## Event type constants

- `EventMessageCreate`, `EventMessageUpdate`, `EventMessageDelete`
- `EventMessageReactionAdd`, `EventMessageReactionRemove`
- `EventForumPostCreate`, `EventForumReplyCreate`
- `EventInteractionCreate`
- `EventCommunityCreate`, `EventCommunityDelete`
- `EventMemberAdd`, `EventMemberRemove`, `EventMemberUpdate`
- `EventMemberBanAdd`, `EventMemberBanRemove`
- `EventChannelCreate`, `EventChannelUpdate`, `EventChannelDelete`
- `EventRoleCreate`, `EventRoleUpdate`, `EventRoleDelete`
- `EventVoiceStateUpdate`
- `EventPresenceUpdate`

## Event payload types

Decode an event into the matching struct.

`EventMessageUpdate`: `MessageUpdateEvent` embeds `Message` and adds
`PreviousContent`.

`EventMessageDelete`: `MessageDeleteEvent` has `ID`, `MessageID`, `ChannelID`,
`CommunityID`, `UserID`, `AuthorID`, `Author`, `Content`, `Attachments`,
`Pinned` and `CreatedAt`. `MessageID` is an alias for `ID`. `AuthorID` is an
alias for `Author.ID`, or `UserID` when `Author` is empty.

`EventMessageReactionAdd` and `EventMessageReactionRemove`: `ReactionEvent`
has `MessageID`, `ChannelID`, `CommunityID`, `UserID`, `Emoji`, `EmojiName`,
`MessageAuthorID` and `User`.

`EventForumPostCreate`: `ForumPostEvent` has `ID`, `ChannelID`, `CommunityID`,
`UserID`, `Title`, `Content`, `Tags`, `Attachments` and `Author`.

`EventForumReplyCreate`: `ForumReplyEvent` has `ID`, `PostID`, `ChannelID`,
`CommunityID`, `UserID`, `Content`, `ReplyToID *int64`, `Attachments` and
`Author`.

`EventInteractionCreate`: use `Interaction` from
[Commands and interactions](commands.md).

`EventCommunityCreate`: `CommunityCreateEvent` has `CommunityID`, `Name`,
`IconURL`, `OwnerID` and `Permissions []string`. The API also sends this event
when the bot's permissions in the community change.

`EventCommunityDelete`: `CommunityDeleteEvent` has `CommunityID`.

`EventMemberAdd`: `MemberAddEvent` has `CommunityID`, `UserID`, `User`,
`Nickname *string` and `RoleIDs []int64`.

`EventMemberRemove`: `MemberRemoveEvent` has `CommunityID`, `UserID`, `User`,
`Reason` and `RoleIDs []int64`. `Reason` is `"leave"`, `"kick"` or `"ban"`.

`EventMemberUpdate`: `MemberUpdateEvent` has `CommunityID`, `UserID`, `User`,
`RoleIDs`, `Nickname *string` and `TimeoutUntil *string`.

`EventMemberBanAdd` and `EventMemberBanRemove`: `MemberBanEvent` has
`CommunityID` and `UserID`.

`EventChannelCreate`, `EventChannelUpdate` and `EventChannelDelete`:
`ChannelEvent` embeds `Channel` and adds `Previous *ChannelPrevious`, which is
set for updates. `ChannelPrevious` has `Name`, `Topic`, `Slowmode` and
`CategoryID *int64`.

`EventRoleCreate`, `EventRoleUpdate` and `EventRoleDelete`: `RoleEvent` embeds
`Role`, adds `CommunityID` and adds `Previous *RolePrevious`, which is set for
updates. `RolePrevious` has `Name` and `Color`.

`EventVoiceStateUpdate`: `VoiceStateUpdateEvent` has `CommunityID`, `UserID`,
`ChannelID *int64` and `PreviousChannelID *int64`. `ChannelID` is nil when the
member left voice. `PreviousChannelID` is nil when they joined.

`EventPresenceUpdate`: `PresenceUpdateEvent` has `CommunityID`, `UserID`,
`Status`, `Activity` and `Online`.

## Reconnect and backoff

`Run` and `RunFrom` loop until the context ends or an error is final.

- After a network error, a server error or a 429 response, the loop waits with
  exponential backoff and jitter. It starts at 1 second, doubles each time, and
  caps at 30 seconds. A successful poll resets the delay.
- `ErrorCodeGatewayReplayLimit` moves the cursor to `APIError.Cursor` and
  continues. If `Cursor` is nil, the loop returns the error.
- A 401 response stops the loop unless `RetryUnauthorized` is positive. When it
  is positive, the loop waits that fixed delay and polls again.
- Other 4xx responses stop the loop and are returned.
- A handler error stops the loop and is returned.
- A cancelled context stops the loop and returns the context error.

Rate limits for gateway polls:

- A bot can have 2 open polls at once. More returns `ErrorCodeGatewayLimit`.
- A bot can start 300 polls per minute. More returns
  `ErrorCodeGatewayRateLimit`.
- Reading events already received is limited to 10,000 events in 10 minutes.
  More returns `ErrorCodeGatewayReplayLimit` with a cursor to continue from.
