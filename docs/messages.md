# Messages

## Message and request types

`Message` is the message object returned by send, edit and get calls. Its main
fields are:

- `ID`, `ChannelID`, `CommunityID`, `UserID`
- `Content`, `Embeds`, `Components`, `Attachments`, `Reactions`
- `Pinned`, `CreatedAt`, `UpdatedAt`
- `ReplyToID *int64`
- `Author User`, `Mentions []User`, `MentionRoleIDs []int64`
- `Ephemeral`, `DM`, `Pending`, `WebhookID`, `AlreadyResponded`

`MessageOptions` is the body for `SendMessage`. `MessageContent` is the body for
direct messages. `ReplyOptions` is used for interaction replies and follow ups.

`EditMessageOptions` uses `Optional` fields so that unset fields stay
unchanged. To clear embeds or components, send an empty list with `Some`:

```go
opts := mooted.EditMessageOptions{
	Content:    mooted.Some("New text"),
	Components: mooted.Some([]mooted.Component{}),
}
```

The `AllowedMentions` field is `*AllowedMentions` in `MessageOptions`,
`MessageContent`, `ReplyOptions` and `EditMessageOptions`.

## Send, get, edit and delete

```go
func (c *Client) SendMessage(ctx context.Context, channelID int64, opts MessageOptions) (*Message, error)
func (c *Client) GetMessage(ctx context.Context, channelID, messageID int64) (*Message, error)
func (c *Client) EditMessage(ctx context.Context, channelID, messageID int64, opts EditMessageOptions) (*Message, error)
func (c *Client) DeleteMessage(ctx context.Context, channelID, messageID int64) error
```

```go
msg, err := client.SendMessage(ctx, channelID, mooted.MessageOptions{
	Content: "Hello from mooted-go",
})
if err != nil {
	return err
}

edited, err := client.EditMessage(ctx, channelID, msg.ID, mooted.EditMessageOptions{
	Content: mooted.Some("Hello again"),
})
if err != nil {
	return err
}

err = client.DeleteMessage(ctx, channelID, edited.ID)
```

Deleting another person's message needs `PermissionManageMessages`.

### Idempotency key

Set `MessageOptions.IdempotencyKey` to retry a send safely. The key goes in the
`Idempotency-Key` header, not in the JSON body:

```go
msg, err := client.SendMessage(ctx, channelID, mooted.MessageOptions{
	Content:        "Deploy finished",
	IdempotencyKey: "deploy-2027-01-02",
})
```

Repeating the same key and body returns the original message. Reusing a key
with a different body returns HTTP 409.

### History

`ListMessages` returns channel messages, newest first:

```go
func (c *Client) ListMessages(ctx context.Context, channelID int64, opts *ListMessagesOptions) ([]Message, error)
```

`ListMessagesOptions` has `Limit` (1 to 100, zero uses the API default of 50)
and `Before` (return messages with a lower ID). Pass the smallest ID received as
the next `Before` value.

```go
page, err := client.ListMessages(ctx, channelID, &mooted.ListMessagesOptions{
	Limit: 50,
})
```

## Replies

Set `ReplyToID` to the parent message ID:

```go
reply, err := client.SendMessage(ctx, channelID, mooted.MessageOptions{
	Content:   "This is a reply",
	ReplyToID: mooted.Ptr(parentMessageID),
})
```

## Embeds

`Embed` has these fields: `Title`, `Description`, `URL`, `Color *int`,
`Fields []EmbedField`, `Author *EmbedAuthor`, `Footer *EmbedFooter`,
`Image *EmbedImage` and `Thumbnail *EmbedImage`.

`Color` is a pointer so that black (`0`) can be sent. Use `Ptr` for it.
`EmbedAuthor` has `Name`, `URL` and `IconURL`. `EmbedFooter` has `Text` and
`IconURL`. `EmbedImage` has `URL`. `EmbedField` has `Name`, `Value` and `Inline`.

```go
msg, err := client.SendMessage(ctx, channelID, mooted.MessageOptions{
	Embeds: []mooted.Embed{{
		Title:       "Deploy finished",
		Description: "Version 1.4 is live.",
		Color:       mooted.Ptr(0x2ECC71),
		Fields: []mooted.EmbedField{
			{Name: "Service", Value: "api", Inline: true},
		},
		Author: &mooted.EmbedAuthor{Name: "Deploy bot"},
		Footer: &mooted.EmbedFooter{Text: "Mooted"},
	}},
})
```

## Components

Component type constants:

- `ComponentActionRow`, `ComponentButton`, `ComponentStringSelect`
- `ComponentTextInput`, `ComponentUserSelect`, `ComponentRoleSelect`
- `ComponentChannelSelect`, `ComponentTextDisplay`, `ComponentLabel`
- `ComponentRadioGroup`, `ComponentCheckboxGroup`, `ComponentCheckbox`

Button style constants:

- `ButtonStylePrimary`, `ButtonStyleSecondary`, `ButtonStyleSuccess`
- `ButtonStyleDanger`, `ButtonStyleLink`

Text input style constants: `TextInputStyleShort` and
`TextInputStyleParagraph`.

`Component` has a `Type` field that selects which other fields apply. Shared
fields include `CustomID`, `Label`, `Style`, `URL`, `Emoji *Emoji`, `Disabled`,
`Placeholder`, `MinValues *int`, `MaxValues *int`, `Options []SelectOption`,
`Required *bool`, `Value`, `MinLength *int`, `MaxLength *int`,
`DefaultValues []DefaultValue`, `ChannelTypes []string`, `Default *bool`,
`Content`, `Description` and `OnPress *ButtonPress`.

`SelectOption` has `Label`, `Value`, `Description`, `Emoji *Emoji` and
`Default`. `DefaultValue` has `ID` and `Type`. `Emoji` marshals as
`{"name":"..."}` and accepts a plain string or an object when decoded.

```go
msg, err := client.SendMessage(ctx, channelID, mooted.MessageOptions{
	Content: "Approve the request?",
	Components: []mooted.Component{{
		Type: mooted.ComponentActionRow,
		Components: []mooted.Component{{
			Type:     mooted.ComponentButton,
			Style:    mooted.ButtonStylePrimary,
			Label:    "Approve",
			CustomID: "approve:42",
		}},
	}},
})
```

Handle button presses in an `INTERACTION_CREATE` event. See
[Commands and interactions](commands.md). `on_press` buttons on webhook messages
are covered in [Webhooks](webhooks.md).

## Allowed mentions

`AllowedMentions` controls who a message notifies:

```go
type AllowedMentions struct {
	Parse []string
	Users []int64
	Roles []int64
}
```

A nil field is omitted. An empty `Parse` slice that is not nil sends `{"parse": []}`, which notifies nobody. `NoMentions()` returns a pointer set up that way.

```go
msg, err := client.SendMessage(ctx, channelID, mooted.MessageOptions{
	Content:         "Release notes are ready for <@123>",
	AllowedMentions: mooted.NoMentions(),
})
```

Use explicit lists to notify only some people or roles:

```go
msg, err := client.SendMessage(ctx, channelID, mooted.MessageOptions{
	Content: "Release notes are ready for <@123>",
	AllowedMentions: &mooted.AllowedMentions{
		Users: []int64{123},
	},
})
```

## Reactions

```go
func (c *Client) AddReaction(ctx context.Context, channelID, messageID int64, emoji string) error
func (c *Client) RemoveOwnReaction(ctx context.Context, channelID, messageID int64, emoji string) error
func (c *Client) RemoveUserReaction(ctx context.Context, channelID, messageID, userID int64, emoji string) error
func (c *Client) ListReactions(ctx context.Context, channelID, messageID int64, emoji string, opts *PageOptions) (*ReactionUsers, error)
```

`emoji` can be a Unicode emoji, `:name:`, or `name:id`. Adding the same
reaction twice does nothing. `ListReactions` returns a `ReactionUsers` value
with `Users []User` and `Next *int64`. Removing another person's reaction needs
`PermissionManageMessages`.

```go
err := client.AddReaction(ctx, channelID, messageID, ":42_party_cat:")
if err != nil {
	return err
}

users, err := client.ListReactions(ctx, channelID, messageID, ":42_party_cat:", nil)
```

## Bulk delete, typing and pins

```go
func (c *Client) BulkDeleteMessages(ctx context.Context, channelID int64, messageIDs []int64, reason string) ([]int64, error)
func (c *Client) TriggerTyping(ctx context.Context, channelID int64) error
func (c *Client) ListPinnedMessages(ctx context.Context, channelID int64) ([]Message, error)
func (c *Client) PinMessage(ctx context.Context, channelID, messageID int64) error
func (c *Client) UnpinMessage(ctx context.Context, channelID, messageID int64) error
```

`BulkDeleteMessages` deletes up to 100 messages from one channel and returns
the deleted IDs. `ListPinnedMessages` returns up to 100 pinned messages, newest
first. An empty reason is omitted.

```go
deleted, err := client.BulkDeleteMessages(ctx, channelID, []int64{1, 2, 3}, "cleanup")
if err != nil {
	return err
}
fmt.Println("Deleted:", deleted)

err = client.TriggerTyping(ctx, channelID)
```

## Direct messages

```go
func (c *Client) SendDM(ctx context.Context, userID string, content MessageContent) (*Message, error)
func (c *Client) EditDM(ctx context.Context, userID string, messageID int64, opts EditMessageOptions) (*Message, error)
func (c *Client) DeleteDM(ctx context.Context, userID string, messageID int64) error
```

`userID` can be an internal user ID or a public ID, as a string. `SendDM`
takes `MessageContent`, not `MessageOptions`.

```go
dm, err := client.SendDM(ctx, "123", mooted.MessageContent{
	Content: "Hello in private",
})
if err != nil {
	return err
}

_, err = client.EditDM(ctx, "123", dm.ID, mooted.EditMessageOptions{
	Content: mooted.Some("Hello again"),
})
```
