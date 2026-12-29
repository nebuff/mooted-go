package mooted

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
)

// Component types used in messages and modals.
const (
	ComponentActionRow     = 1
	ComponentButton        = 2
	ComponentStringSelect  = 3
	ComponentTextInput     = 4
	ComponentUserSelect    = 5
	ComponentRoleSelect    = 6
	ComponentChannelSelect = 8
	ComponentTextDisplay   = 10
	ComponentLabel         = 18
	ComponentRadioGroup    = 21
	ComponentCheckboxGroup = 22
	ComponentCheckbox      = 23
)

// Button styles.
const (
	ButtonStylePrimary   = 1
	ButtonStyleSecondary = 2
	ButtonStyleSuccess   = 3
	ButtonStyleDanger    = 4
	ButtonStyleLink      = 5
)

// Text input styles used in modals.
const (
	TextInputStyleShort     = 1
	TextInputStyleParagraph = 2
)

// Attachment is an uploaded file on a message.
type Attachment struct {
	URL string `json:"url"`
}

// Reaction is the summary of reactions with one emoji on a message.
type Reaction struct {
	Emoji string `json:"emoji"`
	Count int    `json:"count"`
	Me    bool   `json:"me"`
}

// Message is a Mooted message. Some fields are present only in DMs, gateway
// events or interaction responses; omitempty-like zero values mean absent.
type Message struct {
	ID               int64        `json:"id"`
	ChannelID        int64        `json:"channelId"`
	CommunityID      int64        `json:"communityId,omitempty"`
	UserID           int64        `json:"userId,omitempty"`
	Content          string       `json:"content"`
	Embeds           []Embed      `json:"embeds"`
	Components       []Component  `json:"components"`
	Attachments      []Attachment `json:"attachments"`
	Pinned           bool         `json:"pinned"`
	Reactions        []Reaction   `json:"reactions,omitempty"`
	CreatedAt        string       `json:"createdAt"`
	UpdatedAt        string       `json:"updatedAt"`
	ReplyToID        *int64       `json:"replyToId"`
	Author           User         `json:"author"`
	Mentions         []User       `json:"mentions"`
	MentionRoleIDs   []int64      `json:"mentionRoleIds"`
	Ephemeral        bool         `json:"ephemeral,omitempty"`
	DM               bool         `json:"dm,omitempty"`
	Pending          bool         `json:"pending,omitempty"`
	WebhookID        int64        `json:"webhookId,omitempty"`
	AlreadyResponded bool         `json:"alreadyResponded,omitempty"`
}

// EmbedField is one field in an embed.
type EmbedField struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Inline bool   `json:"inline,omitempty"`
}

// EmbedAuthor is the author block of an embed.
type EmbedAuthor struct {
	Name    string `json:"name"`
	URL     string `json:"url,omitempty"`
	IconURL string `json:"icon_url,omitempty"`
}

// EmbedFooter is the footer block of an embed.
type EmbedFooter struct {
	Text    string `json:"text"`
	IconURL string `json:"icon_url,omitempty"`
}

// EmbedImage is an embed image or thumbnail.
type EmbedImage struct {
	URL string `json:"url"`
}

// Embed is a rich embed. Color is a number from 0 to 16777215; use Ptr to set
// it, including black (0).
type Embed struct {
	Title       string       `json:"title,omitempty"`
	Description string       `json:"description,omitempty"`
	URL         string       `json:"url,omitempty"`
	Color       *int         `json:"color,omitempty"`
	Fields      []EmbedField `json:"fields,omitempty"`
	Author      *EmbedAuthor `json:"author,omitempty"`
	Footer      *EmbedFooter `json:"footer,omitempty"`
	Image       *EmbedImage  `json:"image,omitempty"`
	Thumbnail   *EmbedImage  `json:"thumbnail,omitempty"`
}

// Emoji is a button, option or modal emoji. The API accepts either a plain
// string or an object with a name; this type marshals as {"name": "..."} and
// unmarshals both forms.
type Emoji struct {
	Name string `json:"name,omitempty"`
}

// UnmarshalJSON accepts a JSON string or an object with a name field.
func (e *Emoji) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	if trimmed[0] == '"' {
		var name string
		if err := json.Unmarshal(trimmed, &name); err != nil {
			return err
		}
		e.Name = name
		return nil
	}
	var obj struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(trimmed, &obj); err != nil {
		return err
	}
	e.Name = obj.Name
	return nil
}

// MarshalJSON encodes the emoji as an object with a name field.
func (e Emoji) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Name string `json:"name"`
	}{Name: e.Name})
}

// SelectOption is an option in a string select, radio group or checkbox group.
type SelectOption struct {
	Label       string `json:"label"`
	Value       string `json:"value"`
	Description string `json:"description,omitempty"`
	Emoji       *Emoji `json:"emoji,omitempty"`
	Default     bool   `json:"default,omitempty"`
}

// DefaultValue preselects an item in a people, role or channel menu.
type DefaultValue struct {
	ID   int64  `json:"id"`
	Type string `json:"type,omitempty"`
}

// WebhookPressMessage is the message a webhook button sends when pressed.
type WebhookPressMessage struct {
	Content    string      `json:"content,omitempty"`
	Embeds     []Embed     `json:"embeds,omitempty"`
	Components []Component `json:"components,omitempty"`
	Username   string      `json:"username,omitempty"`
	AvatarURL  string      `json:"avatar_url,omitempty"`
}

// ButtonPress is the on_press action of a button on a webhook message.
type ButtonPress struct {
	Message   *WebhookPressMessage `json:"message,omitempty"`
	Reply     bool                 `json:"reply,omitempty"`
	Ephemeral bool                 `json:"ephemeral,omitempty"`
}

// Component is a message component, modal part or modal field. The Type field
// selects which other fields apply. Modal labels (type 18) hold their field in
// Component, not in Components.
type Component struct {
	Type          int            `json:"type"`
	ChannelTypes  []string       `json:"channel_types,omitempty"`
	DefaultValues []DefaultValue `json:"default_values,omitempty"`
	Components    []Component    `json:"components,omitempty"`
	Component     *Component     `json:"component,omitempty"`
	Style         int            `json:"style,omitempty"`
	Label         string         `json:"label,omitempty"`
	CustomID      string         `json:"custom_id,omitempty"`
	URL           string         `json:"url,omitempty"`
	Emoji         *Emoji         `json:"emoji,omitempty"`
	Disabled      bool           `json:"disabled,omitempty"`
	Placeholder   string         `json:"placeholder,omitempty"`
	MinValues     *int           `json:"min_values,omitempty"`
	MaxValues     *int           `json:"max_values,omitempty"`
	Options       []SelectOption `json:"options,omitempty"`
	Required      *bool          `json:"required,omitempty"`
	Value         string         `json:"value,omitempty"`
	MinLength     *int           `json:"min_length,omitempty"`
	MaxLength     *int           `json:"max_length,omitempty"`
	EmojiButton   *bool          `json:"emoji_button,omitempty"`
	Default       *bool          `json:"default,omitempty"`
	Content       string         `json:"content,omitempty"`
	Description   string         `json:"description,omitempty"`
	OnPress       *ButtonPress   `json:"on_press,omitempty"`
}

// AllowedMentions controls who a message notifies. A nil field is omitted; a
// non-nil empty Parse slice sends {"parse": []}, which notifies nobody.
type AllowedMentions struct {
	Parse []string `json:"parse,omitempty"`
	Users []int64  `json:"users,omitempty"`
	Roles []int64  `json:"roles,omitempty"`
}

// MarshalJSON keeps an explicitly empty Parse slice in the output.
func (a AllowedMentions) MarshalJSON() ([]byte, error) {
	out := make(map[string]any, 3)
	if a.Parse != nil {
		out["parse"] = a.Parse
	}
	if a.Users != nil {
		out["users"] = a.Users
	}
	if a.Roles != nil {
		out["roles"] = a.Roles
	}
	return json.Marshal(out)
}

// NoMentions returns mention rules that notify nobody. Pass it as
// AllowedMentions to suppress pings in a message.
func NoMentions() *AllowedMentions {
	return &AllowedMentions{Parse: []string{}}
}

// MessageOptions is the body for SendMessage.
type MessageOptions struct {
	Content         string           `json:"content,omitempty"`
	Embeds          []Embed          `json:"embeds,omitempty"`
	Components      []Component      `json:"components,omitempty"`
	AllowedMentions *AllowedMentions `json:"allowed_mentions,omitempty"`
	ReplyToID       *int64           `json:"replyToId,omitempty"`
	// IdempotencyKey is sent in the Idempotency-Key header, not in the body.
	IdempotencyKey string `json:"-"`
}

// MessageContent is text, embeds, components and mention rules. It is used by
// interaction edits, follow-ups and direct messages.
type MessageContent struct {
	Content         string           `json:"content,omitempty"`
	Embeds          []Embed          `json:"embeds,omitempty"`
	Components      []Component      `json:"components,omitempty"`
	AllowedMentions *AllowedMentions `json:"allowed_mentions,omitempty"`
}

// ReplyOptions is the body for an interaction reply or follow-up.
type ReplyOptions struct {
	Content         string           `json:"content,omitempty"`
	Embeds          []Embed          `json:"embeds,omitempty"`
	Components      []Component      `json:"components,omitempty"`
	AllowedMentions *AllowedMentions `json:"allowed_mentions,omitempty"`
	Ephemeral       bool             `json:"ephemeral,omitempty"`
}

// EditMessageOptions changes a message. Unset fields are omitted; use
// Some([]Embed{}) or Some([]Component{}) to send an empty list and clear them.
type EditMessageOptions struct {
	Content         Optional[string]      `json:"content,omitzero"`
	Embeds          Optional[[]Embed]     `json:"embeds,omitzero"`
	Components      Optional[[]Component] `json:"components,omitzero"`
	AllowedMentions *AllowedMentions      `json:"allowed_mentions,omitempty"`
}

// ListMessagesOptions selects messages from channel history.
type ListMessagesOptions struct {
	// Limit is 1 to 100. Zero uses the API default of 50.
	Limit int
	// Before returns only messages with an ID lower than this value.
	Before int64
}

// ListMessages returns channel messages, newest first. Pass the smallest ID
// received as Before to get the next page.
func (c *Client) ListMessages(ctx context.Context, channelID int64, opts *ListMessagesOptions) ([]Message, error) {
	query := url.Values{}
	if opts != nil {
		if opts.Limit > 0 {
			query.Set("limit", strconv.Itoa(opts.Limit))
		}
		if opts.Before > 0 {
			query.Set("before", strconv.FormatInt(opts.Before, 10))
		}
	}
	var out struct {
		Messages []Message `json:"messages"`
	}
	path := "/channels/" + strconv.FormatInt(channelID, 10) + "/messages"
	if err := c.do(ctx, http.MethodGet, path, query, nil, nil, &out); err != nil {
		return nil, err
	}
	return out.Messages, nil
}

// GetMessage returns one message by ID.
func (c *Client) GetMessage(ctx context.Context, channelID, messageID int64) (*Message, error) {
	var out Message
	path := "/channels/" + strconv.FormatInt(channelID, 10) + "/messages/" + strconv.FormatInt(messageID, 10)
	if err := c.do(ctx, http.MethodGet, path, nil, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SendMessage sends a message to a text channel. Set IdempotencyKey to retry
// safely.
func (c *Client) SendMessage(ctx context.Context, channelID int64, opts MessageOptions) (*Message, error) {
	var headers http.Header
	if opts.IdempotencyKey != "" {
		headers = http.Header{"Idempotency-Key": []string{opts.IdempotencyKey}}
	}
	var out Message
	path := "/channels/" + strconv.FormatInt(channelID, 10) + "/messages"
	if err := c.do(ctx, http.MethodPost, path, nil, opts, headers, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// EditMessage edits a message sent by the bot. Use Some([]Component{}) to
// remove all components.
func (c *Client) EditMessage(ctx context.Context, channelID, messageID int64, opts EditMessageOptions) (*Message, error) {
	var out Message
	path := "/channels/" + strconv.FormatInt(channelID, 10) + "/messages/" + strconv.FormatInt(messageID, 10)
	if err := c.do(ctx, http.MethodPatch, path, nil, opts, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteMessage deletes a message. Deleting another person's message needs
// the manageMessages permission.
func (c *Client) DeleteMessage(ctx context.Context, channelID, messageID int64) error {
	path := "/channels/" + strconv.FormatInt(channelID, 10) + "/messages/" + strconv.FormatInt(messageID, 10)
	return c.do(ctx, http.MethodDelete, path, nil, nil, nil, nil)
}

func reactionPath(channelID, messageID int64, emoji string) string {
	return "/channels/" + strconv.FormatInt(channelID, 10) +
		"/messages/" + strconv.FormatInt(messageID, 10) +
		"/reactions/" + url.PathEscape(emoji)
}

// AddReaction adds the bot's reaction to a message. emoji can be a Unicode
// emoji, :name:, or name:id.
func (c *Client) AddReaction(ctx context.Context, channelID, messageID int64, emoji string) error {
	return c.do(ctx, http.MethodPut, reactionPath(channelID, messageID, emoji), nil, nil, nil, nil)
}

// RemoveOwnReaction removes the bot's own reaction from a message.
func (c *Client) RemoveOwnReaction(ctx context.Context, channelID, messageID int64, emoji string) error {
	return c.do(ctx, http.MethodDelete, reactionPath(channelID, messageID, emoji), nil, nil, nil, nil)
}

// RemoveUserReaction removes another person's reaction from a message.
func (c *Client) RemoveUserReaction(ctx context.Context, channelID, messageID, userID int64, emoji string) error {
	path := reactionPath(channelID, messageID, emoji) + "/" + strconv.FormatInt(userID, 10)
	return c.do(ctx, http.MethodDelete, path, nil, nil, nil, nil)
}

// ReactionUsers is one page from ListReactions.
type ReactionUsers struct {
	Users []User `json:"users"`
	Next  *int64 `json:"next"`
}

// ListReactions lists the users who reacted with emoji, in user ID order.
func (c *Client) ListReactions(ctx context.Context, channelID, messageID int64, emoji string, opts *PageOptions) (*ReactionUsers, error) {
	query := url.Values{}
	addPageQuery(query, opts)
	var out ReactionUsers
	if err := c.do(ctx, http.MethodGet, reactionPath(channelID, messageID, emoji), query, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BulkDeleteMessages deletes up to 100 messages from one channel and returns
// the IDs that were deleted.
func (c *Client) BulkDeleteMessages(ctx context.Context, channelID int64, messageIDs []int64, reason string) ([]int64, error) {
	body := struct {
		Messages []int64 `json:"messages"`
		Reason   string  `json:"reason,omitempty"`
	}{Messages: messageIDs, Reason: reason}
	var out struct {
		Deleted []int64 `json:"deleted"`
	}
	path := "/channels/" + strconv.FormatInt(channelID, 10) + "/messages/bulk-delete"
	if err := c.do(ctx, http.MethodPost, path, nil, body, nil, &out); err != nil {
		return nil, err
	}
	return out.Deleted, nil
}

// TriggerTyping shows the typing indicator in a channel for a few seconds.
func (c *Client) TriggerTyping(ctx context.Context, channelID int64) error {
	path := "/channels/" + strconv.FormatInt(channelID, 10) + "/typing"
	return c.do(ctx, http.MethodPost, path, nil, nil, nil, nil)
}

// ListPinnedMessages returns up to 100 pinned messages, newest first.
func (c *Client) ListPinnedMessages(ctx context.Context, channelID int64) ([]Message, error) {
	var out struct {
		Messages []Message `json:"messages"`
	}
	path := "/channels/" + strconv.FormatInt(channelID, 10) + "/pins"
	if err := c.do(ctx, http.MethodGet, path, nil, nil, nil, &out); err != nil {
		return nil, err
	}
	return out.Messages, nil
}

// PinMessage pins a message in its channel.
func (c *Client) PinMessage(ctx context.Context, channelID, messageID int64) error {
	path := "/channels/" + strconv.FormatInt(channelID, 10) + "/pins/" + strconv.FormatInt(messageID, 10)
	return c.do(ctx, http.MethodPut, path, nil, nil, nil, nil)
}

// UnpinMessage removes a pin from a message.
func (c *Client) UnpinMessage(ctx context.Context, channelID, messageID int64) error {
	path := "/channels/" + strconv.FormatInt(channelID, 10) + "/pins/" + strconv.FormatInt(messageID, 10)
	return c.do(ctx, http.MethodDelete, path, nil, nil, nil, nil)
}

// SendDM sends a direct message to a user. userID can be an internal user ID
// or a public ID.
func (c *Client) SendDM(ctx context.Context, userID string, content MessageContent) (*Message, error) {
	var out Message
	path := "/users/" + url.PathEscape(userID) + "/messages"
	if err := c.do(ctx, http.MethodPost, path, nil, content, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// EditDM edits a direct message sent by the bot.
func (c *Client) EditDM(ctx context.Context, userID string, messageID int64, opts EditMessageOptions) (*Message, error) {
	var out Message
	path := "/users/" + url.PathEscape(userID) + "/messages/" + strconv.FormatInt(messageID, 10)
	if err := c.do(ctx, http.MethodPatch, path, nil, opts, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteDM deletes a direct message sent by the bot.
func (c *Client) DeleteDM(ctx context.Context, userID string, messageID int64) error {
	path := "/users/" + url.PathEscape(userID) + "/messages/" + strconv.FormatInt(messageID, 10)
	return c.do(ctx, http.MethodDelete, path, nil, nil, nil, nil)
}
