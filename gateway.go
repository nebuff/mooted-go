package mooted

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// Gateway event types.
const (
	EventMessageCreate         = "MESSAGE_CREATE"
	EventMessageUpdate         = "MESSAGE_UPDATE"
	EventMessageDelete         = "MESSAGE_DELETE"
	EventMessageReactionAdd    = "MESSAGE_REACTION_ADD"
	EventMessageReactionRemove = "MESSAGE_REACTION_REMOVE"
	EventForumPostCreate       = "FORUM_POST_CREATE"
	EventForumReplyCreate      = "FORUM_REPLY_CREATE"
	EventInteractionCreate     = "INTERACTION_CREATE"
	EventCommunityCreate       = "COMMUNITY_CREATE"
	EventCommunityDelete       = "COMMUNITY_DELETE"
	EventMemberAdd             = "MEMBER_ADD"
	EventMemberRemove          = "MEMBER_REMOVE"
	EventMemberUpdate          = "MEMBER_UPDATE"
	EventMemberBanAdd          = "MEMBER_BAN_ADD"
	EventMemberBanRemove       = "MEMBER_BAN_REMOVE"
	EventChannelCreate         = "CHANNEL_CREATE"
	EventChannelUpdate         = "CHANNEL_UPDATE"
	EventChannelDelete         = "CHANNEL_DELETE"
	EventRoleCreate            = "ROLE_CREATE"
	EventRoleUpdate            = "ROLE_UPDATE"
	EventRoleDelete            = "ROLE_DELETE"
	EventVoiceStateUpdate      = "VOICE_STATE_UPDATE"
	EventPresenceUpdate        = "PRESENCE_UPDATE"
)

// GatewayBot is the bot information in GatewayInfo.
type GatewayBot struct {
	ApplicationID  string `json:"applicationId"`
	UserID         int64  `json:"userId"`
	Username       string `json:"username"`
	Name           string `json:"name"`
	Bio            string `json:"bio"`
	BannerURL      string `json:"bannerUrl"`
	Public         bool   `json:"public"`
	UserInstall    bool   `json:"userInstall"`
	MessageContent bool   `json:"messageContent"`
	MembersIntent  bool   `json:"membersIntent"`
	PresenceIntent bool   `json:"presenceIntent"`
	HasToken       bool   `json:"hasToken"`
	Online         bool   `json:"online"`
	IconURL        string `json:"iconUrl"`
}

// GatewayInfo is returned by GET /gateway.
type GatewayInfo struct {
	Transport string `json:"transport"`
	EventsURL string `json:"eventsUrl"`
	// Cursor is the newest event cursor. Use it as the first after value.
	Cursor int64 `json:"cursor"`
	// PollTimeout is the long-poll wait in milliseconds.
	PollTimeout int        `json:"pollTimeout"`
	Bot         GatewayBot `json:"bot"`
}

// Event is one gateway event. Data holds the event payload.
type Event struct {
	ID   int64           `json:"id"`
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

// Decode unmarshals the event data into v. It uses json.Number for numbers in
// interface values such as Interaction.Options.
func (e Event) Decode(v any) error {
	if len(e.Data) == 0 || bytes.Equal(bytes.TrimSpace(e.Data), []byte("null")) {
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(e.Data))
	dec.UseNumber()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("mooted: decode %s event: %w", e.Type, err)
	}
	return nil
}

// EventBatch is the response from GET /gateway/events. Always continue from
// Cursor, even when Events is empty.
type EventBatch struct {
	Events []Event `json:"events"`
	Cursor int64   `json:"cursor"`
}

// MessageUpdateEvent is the data for MESSAGE_UPDATE.
type MessageUpdateEvent struct {
	Message
	PreviousContent string `json:"previousContent,omitempty"`
}

// MessageDeleteEvent is the data for MESSAGE_DELETE. Content is empty without
// the Message Content intent. Author, Attachments, Pinned and CreatedAt are
// filled when the API sends them.
//
// MessageID is an alias for ID. AuthorID is an alias for Author.ID, or UserID
// when Author is empty.
type MessageDeleteEvent struct {
	ID          int64        `json:"id"`
	MessageID   int64        `json:"-"`
	ChannelID   int64        `json:"channelId"`
	CommunityID int64        `json:"communityId"`
	UserID      int64        `json:"userId,omitempty"`
	AuthorID    int64        `json:"-"`
	Author      User         `json:"author"`
	Content     string       `json:"content"`
	Attachments []Attachment `json:"attachments"`
	Pinned      bool         `json:"pinned"`
	CreatedAt   string       `json:"createdAt"`
}

// UnmarshalJSON decodes the event and fills the MessageID and AuthorID aliases.
func (e *MessageDeleteEvent) UnmarshalJSON(data []byte) error {
	type plain MessageDeleteEvent
	var out plain
	if err := json.Unmarshal(data, &out); err != nil {
		return err
	}
	*e = MessageDeleteEvent(out)
	e.MessageID = e.ID
	e.AuthorID = e.Author.ID
	if e.AuthorID == 0 {
		e.AuthorID = e.UserID
	}
	return nil
}

// ReactionEvent is the data for MESSAGE_REACTION_ADD and
// MESSAGE_REACTION_REMOVE.
type ReactionEvent struct {
	MessageID       int64  `json:"messageId"`
	ChannelID       int64  `json:"channelId"`
	CommunityID     int64  `json:"communityId"`
	UserID          int64  `json:"userId"`
	Emoji           string `json:"emoji"`
	EmojiName       string `json:"emojiName"`
	MessageAuthorID int64  `json:"messageAuthorId"`
	User            User   `json:"user"`
}

// ForumPostEvent is the data for FORUM_POST_CREATE.
type ForumPostEvent struct {
	ID          int64        `json:"id"`
	ChannelID   int64        `json:"channelId"`
	CommunityID int64        `json:"communityId"`
	UserID      int64        `json:"userId"`
	Title       string       `json:"title"`
	Content     string       `json:"content"`
	Tags        []string     `json:"tags"`
	Attachments []Attachment `json:"attachments"`
	Author      User         `json:"author"`
}

// ForumReplyEvent is the data for FORUM_REPLY_CREATE.
type ForumReplyEvent struct {
	ID          int64        `json:"id"`
	PostID      int64        `json:"postId"`
	ChannelID   int64        `json:"channelId"`
	CommunityID int64        `json:"communityId"`
	UserID      int64        `json:"userId"`
	Content     string       `json:"content"`
	ReplyToID   *int64       `json:"replyToId"`
	Attachments []Attachment `json:"attachments"`
	Author      User         `json:"author"`
}

// CommunityCreateEvent is the data for COMMUNITY_CREATE. It is also sent when
// the bot's permissions in the community change.
type CommunityCreateEvent struct {
	CommunityID int64    `json:"communityId"`
	Name        string   `json:"name"`
	IconURL     string   `json:"iconUrl"`
	OwnerID     int64    `json:"ownerId"`
	Permissions []string `json:"permissions"`
}

// CommunityDeleteEvent is the data for COMMUNITY_DELETE.
type CommunityDeleteEvent struct {
	CommunityID int64 `json:"communityId"`
}

// MemberAddEvent is the data for MEMBER_ADD. User and Nickname are filled when
// the API includes them.
type MemberAddEvent struct {
	CommunityID int64   `json:"communityId"`
	UserID      int64   `json:"userId"`
	User        User    `json:"user"`
	Nickname    *string `json:"nickname"`
	RoleIDs     []int64 `json:"roleIds"`
}

// MemberRemoveEvent is the data for MEMBER_REMOVE. Reason is "leave", "kick"
// or "ban". User is filled when the API includes it.
type MemberRemoveEvent struct {
	CommunityID int64   `json:"communityId"`
	UserID      int64   `json:"userId"`
	User        User    `json:"user"`
	Reason      string  `json:"reason"`
	RoleIDs     []int64 `json:"roleIds"`
}

// MemberUpdateEvent is the data for MEMBER_UPDATE. User is filled when the API
// includes it.
type MemberUpdateEvent struct {
	CommunityID  int64   `json:"communityId"`
	UserID       int64   `json:"userId"`
	User         User    `json:"user"`
	RoleIDs      []int64 `json:"roleIds"`
	Nickname     *string `json:"nickname"`
	TimeoutUntil *string `json:"timeoutUntil"`
}

// MemberBanEvent is the data for MEMBER_BAN_ADD and MEMBER_BAN_REMOVE.
type MemberBanEvent struct {
	CommunityID int64 `json:"communityId"`
	UserID      int64 `json:"userId"`
}

// ChannelPrevious holds the old values in a CHANNEL_UPDATE event.
type ChannelPrevious struct {
	Name       string `json:"name"`
	Topic      string `json:"topic"`
	Slowmode   int    `json:"slowmode"`
	CategoryID *int64 `json:"categoryId"`
}

// ChannelEvent is the data for CHANNEL_CREATE, CHANNEL_UPDATE and
// CHANNEL_DELETE. Previous is set for CHANNEL_UPDATE.
type ChannelEvent struct {
	Channel
	Previous *ChannelPrevious `json:"previous,omitempty"`
}

// RolePrevious holds the old values in a ROLE_UPDATE event.
type RolePrevious struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

// RoleEvent is the data for ROLE_CREATE, ROLE_UPDATE and ROLE_DELETE.
// Previous is set for ROLE_UPDATE.
type RoleEvent struct {
	Role
	CommunityID int64         `json:"communityId"`
	Previous    *RolePrevious `json:"previous,omitempty"`
}

// VoiceStateUpdateEvent is the data for VOICE_STATE_UPDATE. ChannelID is nil
// when the member left voice; PreviousChannelID is nil when they joined.
type VoiceStateUpdateEvent struct {
	CommunityID       int64  `json:"communityId"`
	UserID            int64  `json:"userId"`
	ChannelID         *int64 `json:"channelId"`
	PreviousChannelID *int64 `json:"previousChannelId"`
}

// PresenceUpdateEvent is the data for PRESENCE_UPDATE.
type PresenceUpdateEvent struct {
	CommunityID int64  `json:"communityId"`
	UserID      int64  `json:"userId"`
	Status      string `json:"status"`
	Activity    string `json:"activity"`
	Online      bool   `json:"online"`
}

// EventHandler handles one gateway event. If it returns an error, Run stops
// and returns that error.
type EventHandler func(ctx context.Context, event Event) error

// Gateway reads events with long polling. Use Client.Gateway to get one.
type Gateway struct {
	client *Client
	// OnCursor, when set, is called after each successful poll with the new cursor.
	OnCursor func(cursor int64)
	// RetryUnauthorized, when positive, makes Run and RunFrom wait this long
	// after a 401 response and poll again. When zero, a 401 stops the loop.
	RetryUnauthorized time.Duration

	minBackoff time.Duration
	maxBackoff time.Duration
}

// Gateway returns a long-poll gateway helper for this client. Mooted has no
// WebSocket gateway.
func (c *Client) Gateway() *Gateway {
	return &Gateway{
		client:     c,
		minBackoff: time.Second,
		maxBackoff: 30 * time.Second,
	}
}

// Info returns gateway transport details and the newest cursor. It counts
// toward the bot REST budget.
func (g *Gateway) Info(ctx context.Context) (*GatewayInfo, error) {
	var out GatewayInfo
	if err := g.client.do(ctx, http.MethodGet, "/gateway", nil, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Poll waits for events after the cursor, up to the poll timeout. It does not
// count toward the bot REST budget. Always continue from the returned Cursor.
func (g *Gateway) Poll(ctx context.Context, after int64) (*EventBatch, error) {
	query := url.Values{}
	query.Set("after", strconv.FormatInt(after, 10))
	var out EventBatch
	if err := g.client.doUnlimited(ctx, http.MethodGet, "/gateway/events", query, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Run polls events until the context ends or a handler returns an error. It
// starts after the newest cursor from Info. After a network error, a server
// error or a 429 it reconnects with exponential backoff and jitter. A
// GATEWAY_REPLAY_LIMIT error moves to APIError.Cursor and continues. Other 4xx
// errors stop the loop and are returned; set RetryUnauthorized to retry a 401
// after a fixed delay.
func (g *Gateway) Run(ctx context.Context, handler EventHandler) error {
	if handler == nil {
		return errors.New("mooted: gateway handler is nil")
	}
	info, err := g.Info(ctx)
	if err != nil {
		return err
	}
	return g.run(ctx, info.Cursor, handler)
}

// RunFrom is like Run but starts after cursor. Use 0 to read all events kept
// from the last seven days.
func (g *Gateway) RunFrom(ctx context.Context, cursor int64, handler EventHandler) error {
	if handler == nil {
		return errors.New("mooted: gateway handler is nil")
	}
	return g.run(ctx, cursor, handler)
}

func (g *Gateway) run(ctx context.Context, cursor int64, handler EventHandler) error {
	minBackoff := g.minBackoff
	if minBackoff <= 0 {
		minBackoff = time.Second
	}
	maxBackoff := g.maxBackoff
	if maxBackoff <= 0 {
		maxBackoff = 30 * time.Second
	}
	if maxBackoff < minBackoff {
		maxBackoff = minBackoff
	}
	backoff := minBackoff

	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		batch, err := g.Poll(ctx, cursor)
		if err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return ctxErr
			}
			var apiErr *APIError
			if errors.As(err, &apiErr) {
				if apiErr.Code == ErrorCodeGatewayReplayLimit {
					if apiErr.Cursor == nil {
						return err
					}
					cursor = *apiErr.Cursor
					backoff = minBackoff
					continue
				}
				if apiErr.StatusCode == http.StatusUnauthorized && g.RetryUnauthorized > 0 {
					if err := sleepContext(ctx, g.RetryUnauthorized); err != nil {
						return err
					}
					continue
				}
				if apiErr.StatusCode >= 400 && apiErr.StatusCode < 500 && apiErr.StatusCode != http.StatusTooManyRequests {
					return err
				}
			}
			if err := sleepContext(ctx, backoffDelay(backoff)); err != nil {
				return err
			}
			backoff *= 2
			if backoff > maxBackoff {
				backoff = maxBackoff
			}
			continue
		}
		backoff = minBackoff

		for _, event := range batch.Events {
			if err := handler(ctx, event); err != nil {
				return err
			}
		}
		cursor = batch.Cursor
		if g.OnCursor != nil {
			g.OnCursor(cursor)
		}
	}
}

// backoffDelay returns a delay between half of base and base.
func backoffDelay(base time.Duration) time.Duration {
	if base <= 0 {
		return 0
	}
	half := base / 2
	if half <= 0 {
		return base
	}
	return half + time.Duration(rand.Int64N(int64(half)+1))
}
