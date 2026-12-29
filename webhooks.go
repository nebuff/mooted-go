package mooted

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// Webhook is a channel webhook returned by the bot management endpoints.
// Token and URL are empty for webhooks this bot did not create.
type Webhook struct {
	ID          int64  `json:"id"`
	CommunityID int64  `json:"communityId"`
	ChannelID   int64  `json:"channelId"`
	Name        string `json:"name"`
	AvatarURL   string `json:"avatarUrl"`
	CreatorID   int64  `json:"creatorId"`
	CreatedAt   string `json:"createdAt"`
	Token       string `json:"token"`
	URL         string `json:"url"`
}

// WebhookEditOptions changes a webhook. Use Some to set Name or ChannelID.
type WebhookEditOptions struct {
	Name      Optional[string] `json:"name,omitzero"`
	ChannelID Optional[int64]  `json:"channelId,omitzero"`
}

// WebhookInfo is the public webhook description from GET /api/webhooks/{token}.
type WebhookInfo struct {
	ID          int64  `json:"id"`
	CommunityID int64  `json:"communityId"`
	ChannelID   int64  `json:"channelId"`
	Name        string `json:"name"`
	AvatarURL   string `json:"avatarUrl"`
	ChannelName string `json:"channelName"`
	Interactive bool   `json:"interactive"`
}

// MessageReference is the Discord-compatible reply shape accepted by webhook
// execution.
type MessageReference struct {
	MessageID       int64 `json:"message_id"`
	FailIfNotExists *bool `json:"fail_if_not_exists,omitempty"`
}

// WebhookMessageOptions is the body for WebhookClient.Send. Content is
// required when Embeds is empty. Username and AvatarURL apply to this message
// only.
type WebhookMessageOptions struct {
	Content          string            `json:"content,omitempty"`
	Embeds           []Embed           `json:"embeds,omitempty"`
	Components       []Component       `json:"components,omitempty"`
	AllowedMentions  *AllowedMentions  `json:"allowed_mentions,omitempty"`
	Username         string            `json:"username,omitempty"`
	AvatarURL        string            `json:"avatar_url,omitempty"`
	ReplyToID        *int64            `json:"replyToId,omitempty"`
	MessageReference *MessageReference `json:"message_reference,omitempty"`
}

// CreateWebhook creates a webhook in a text or announcement channel and
// returns its URL and token. Keep them secret.
func (c *Client) CreateWebhook(ctx context.Context, channelID int64, name string) (*Webhook, error) {
	body := struct {
		Name string `json:"name"`
	}{Name: name}
	var out Webhook
	path := "/channels/" + strconv.FormatInt(channelID, 10) + "/webhooks"
	if err := c.do(ctx, http.MethodPost, path, nil, body, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListWebhooks lists every webhook in a channel.
func (c *Client) ListWebhooks(ctx context.Context, channelID int64) ([]Webhook, error) {
	var out struct {
		Webhooks []Webhook `json:"webhooks"`
	}
	path := "/channels/" + strconv.FormatInt(channelID, 10) + "/webhooks"
	if err := c.do(ctx, http.MethodGet, path, nil, nil, nil, &out); err != nil {
		return nil, err
	}
	return out.Webhooks, nil
}

// EditWebhook renames a webhook or moves it to another text channel.
func (c *Client) EditWebhook(ctx context.Context, webhookID int64, opts WebhookEditOptions) (*Webhook, error) {
	var out Webhook
	path := "/webhooks/" + strconv.FormatInt(webhookID, 10)
	if err := c.do(ctx, http.MethodPatch, path, nil, opts, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteWebhook deletes a webhook. Its URL stops working immediately.
func (c *Client) DeleteWebhook(ctx context.Context, webhookID int64) error {
	path := "/webhooks/" + strconv.FormatInt(webhookID, 10)
	return c.do(ctx, http.MethodDelete, path, nil, nil, nil, nil)
}

// WebhookClient posts messages through a webhook URL without a bot token. It
// is safe for concurrent use.
type WebhookClient struct {
	url        string
	httpClient *http.Client
	userAgent  string
}

// NewWebhook creates a client for a full webhook URL such as
// https://mooted.app/api/webhooks/TOKEN. It accepts WithHTTPClient and
// WithUserAgent. The URL contains a secret; do not log it.
func NewWebhook(webhookURL string, opts ...Option) (*WebhookClient, error) {
	trimmed := strings.TrimRight(strings.TrimSpace(webhookURL), "/")
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, errors.New("mooted: invalid webhook URL")
	}
	if parsed.Path == "" || parsed.Path == "/" {
		return nil, errors.New("mooted: webhook URL must include the webhook token path")
	}
	cfg := applyOptions(opts)
	return &WebhookClient{
		url:        trimmed,
		httpClient: cfg.httpClient,
		userAgent:  cfg.userAgent,
	}, nil
}

func (w *WebhookClient) do(ctx context.Context, method, suffix string, body any, out any) error {
	return doJSON(ctx, requestConfig{
		httpClient: w.httpClient,
		userAgent:  w.userAgent,
		maxRetries: maxWebhookRetries,
	}, method, w.url+suffix, body, out)
}

// Get returns the webhook's name, channel and whether a bot created it.
func (w *WebhookClient) Get(ctx context.Context) (*WebhookInfo, error) {
	var out struct {
		Webhook WebhookInfo `json:"webhook"`
	}
	if err := w.do(ctx, http.MethodGet, "", nil, &out); err != nil {
		return nil, err
	}
	return &out.Webhook, nil
}

// Send posts a message through the webhook with ?wait=true and returns the
// created message.
func (w *WebhookClient) Send(ctx context.Context, opts WebhookMessageOptions) (*Message, error) {
	var out *Message
	if err := w.do(ctx, http.MethodPost, "?wait=true", opts, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetMessage returns a message this webhook sent.
func (w *WebhookClient) GetMessage(ctx context.Context, messageID int64) (*Message, error) {
	var out Message
	if err := w.do(ctx, http.MethodGet, "/messages/"+strconv.FormatInt(messageID, 10), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// EditMessage edits a message this webhook sent. Use Some([]Embed{}) or
// Some([]Component{}) to send an empty list and clear them.
func (w *WebhookClient) EditMessage(ctx context.Context, messageID int64, opts EditMessageOptions) (*Message, error) {
	var out Message
	if err := w.do(ctx, http.MethodPatch, "/messages/"+strconv.FormatInt(messageID, 10), opts, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteMessage deletes a message this webhook sent.
func (w *WebhookClient) DeleteMessage(ctx context.Context, messageID int64) error {
	return w.do(ctx, http.MethodDelete, "/messages/"+strconv.FormatInt(messageID, 10), nil, nil)
}
