# Webhooks

## Webhook management with a bot

`Webhook` has `ID`, `CommunityID`, `ChannelID`, `Name`, `AvatarURL`,
`CreatorID`, `CreatedAt`, `Token` and `URL`. `Token` and `URL` are empty for
webhooks this bot did not create. Keep them secret.

```go
func (c *Client) CreateWebhook(ctx context.Context, channelID int64, name string) (*Webhook, error)
func (c *Client) ListWebhooks(ctx context.Context, channelID int64) ([]Webhook, error)
func (c *Client) EditWebhook(ctx context.Context, webhookID int64, opts WebhookEditOptions) (*Webhook, error)
func (c *Client) DeleteWebhook(ctx context.Context, webhookID int64) error
```

`WebhookEditOptions` has `Optional` fields for `Name` and `ChannelID`. Use
`Some` to set a field.

```go
webhook, err := client.CreateWebhook(ctx, channelID, "Deploys")
if err != nil {
	return err
}
fmt.Println("Webhook URL:", webhook.URL)

webhooks, err := client.ListWebhooks(ctx, channelID)

renamed, err := client.EditWebhook(ctx, webhook.ID, mooted.WebhookEditOptions{
	Name: mooted.Some("Release deploys"),
})

err = client.DeleteWebhook(ctx, webhook.ID)
```

Creating, listing, editing and deleting webhooks needs
`PermissionManageWebhooks` and `PermissionViewChannel`. Creating one also needs
`PermissionSendMessages`. A community can have up to 15 webhooks. More returns
`ErrorCodeWebhookLimit`.

## WebhookClient

`WebhookClient` posts messages through a webhook URL without a bot token. It is
safe for concurrent use.

```go
func NewWebhook(webhookURL string, opts ...Option) (*WebhookClient, error)
```

The URL must be a full URL with the webhook token in the path, such as
`https://mooted.app/api/webhooks/TOKEN`. `NewWebhook` returns an error for an
invalid URL. It accepts `WithHTTPClient` and `WithUserAgent`. It does not use
`WithBaseURL`.

The URL contains a secret. Do not log it.

```go
webhook, err := mooted.NewWebhook(os.Getenv("MOOTED_WEBHOOK_URL"))
if err != nil {
	return err
}
```

### Get, send, edit and delete

```go
func (w *WebhookClient) Get(ctx context.Context) (*WebhookInfo, error)
func (w *WebhookClient) Send(ctx context.Context, opts WebhookMessageOptions) (*Message, error)
func (w *WebhookClient) GetMessage(ctx context.Context, messageID int64) (*Message, error)
func (w *WebhookClient) EditMessage(ctx context.Context, messageID int64, opts EditMessageOptions) (*Message, error)
func (w *WebhookClient) DeleteMessage(ctx context.Context, messageID int64) error
```

`Get` returns a `WebhookInfo` with `ID`, `CommunityID`, `ChannelID`, `Name`,
`AvatarURL`, `ChannelName` and `Interactive`.

`Send` always sends `?wait=true` and returns the created message.

`WebhookMessageOptions` has `Content`, `Embeds`, `Components`,
`AllowedMentions`, `Username`, `AvatarURL`, `ReplyToID *int64` and
`MessageReference *MessageReference`. `Username` and `AvatarURL` apply to this
message only. `MessageReference` has `MessageID` and `FailIfNotExists *bool`.
Content is required when `Embeds` is empty.

```go
sent, err := webhook.Send(ctx, mooted.WebhookMessageOptions{
	Content: "Deploy finished",
	Embeds: []mooted.Embed{{
		Title:       "Version 1.4 is live",
		Description: "All checks passed.",
	}},
	Username: "Deploys",
})
if err != nil {
	return err
}

got, err := webhook.GetMessage(ctx, sent.ID)
if err != nil {
	return err
}

edited, err := webhook.EditMessage(ctx, got.ID, mooted.EditMessageOptions{
	Content: mooted.Some("Deploy finished on all servers"),
})
if err != nil {
	return err
}

err = webhook.DeleteMessage(ctx, edited.ID)
```

`EditMessage` returns `*Message`. To clear embeds or components, send an empty
list with `Some`:

```go
edited, err := webhook.EditMessage(ctx, messageID, mooted.EditMessageOptions{
	Embeds: mooted.Some([]mooted.Embed{}),
})
```

A webhook can send 30 messages per minute. On HTTP 429, `WebhookClient` waits
for `RetryAfter` and retries up to 2 times. It does not use the bot REST
budget.

## on_press buttons

A webhook message can use link buttons, and buttons with `on_press`. Pressing
an `on_press` button sends another message. A webhook can use `on_press`
buttons without a bot.

Set `Component.OnPress` to a `ButtonPress`:

```go
type ButtonPress struct {
	Message   *WebhookPressMessage
	Reply     bool
	Ephemeral bool
}

type WebhookPressMessage struct {
	Content    string
	Embeds     []Embed
	Components []Component
	Username   string
	AvatarURL  string
}
```

- `Message` is the message sent when the button is pressed.
- `Reply` makes the message a reply to the pressed message.
- `Ephemeral` makes the reply visible only to the person who pressed the
  button.

```go
sent, err := webhook.Send(ctx, mooted.WebhookMessageOptions{
	Content: "New release is out.",
	Components: []mooted.Component{{
		Type: mooted.ComponentActionRow,
		Components: []mooted.Component{
			{
				Type:     mooted.ComponentButton,
				Style:    mooted.ButtonStylePrimary,
				Label:    "What changed?",
				CustomID: "changes",
				OnPress: &mooted.ButtonPress{
					Message: &mooted.WebhookPressMessage{
						Content: "Faster search and a new inbox.",
					},
					Reply:     true,
					Ephemeral: true,
				},
			},
			{
				Type:  mooted.ComponentButton,
				Style: mooted.ButtonStyleLink,
				Label: "View release",
				URL:   "https://example.com/release",
			},
		},
	}},
})
```

Buttons without `on_press` and select menus need a webhook created by a bot.
The bot receives an `INTERACTION_CREATE` event for presses and answers it like
an interaction on its own message. See
[Commands and interactions](commands.md).

`@everyone` and `@here` notify only when the webhook creator currently has
`PermissionMentionEveryone` in that channel. People and roles are notified only
when `AllowedMentions` lists them.
