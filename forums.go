package mooted

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// ForumPost is one post in a forum channel.
type ForumPost struct {
	ID             int64        `json:"id"`
	ChannelID      int64        `json:"channelId"`
	CommunityID    int64        `json:"communityId"`
	Title          string       `json:"title"`
	Content        string       `json:"content"`
	Attachments    []Attachment `json:"attachments"`
	Tags           []string     `json:"tags"`
	Pinned         bool         `json:"pinned"`
	Locked         bool         `json:"locked"`
	ReplyCount     int          `json:"replyCount"`
	CreatedAt      string       `json:"createdAt"`
	LastActivityAt string       `json:"lastActivityAt"`
	Author         User         `json:"author"`
	// Replies is set only by GetForumPost.
	Replies []ForumReply `json:"replies,omitempty"`
}

// ForumReply is one reply to a forum post.
type ForumReply struct {
	ID          int64        `json:"id"`
	PostID      int64        `json:"postId"`
	Content     string       `json:"content"`
	Attachments []Attachment `json:"attachments"`
	ReplyToID   *int64       `json:"replyToId"`
	Pinned      bool         `json:"pinned"`
	CreatedAt   string       `json:"createdAt"`
	Author      User         `json:"author"`
}

// CreateForumPostOptions opens a forum post.
type CreateForumPostOptions struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	// Tags holds names of tags this forum has. Up to 5 items.
	Tags []string `json:"tags,omitempty"`
}

// EditForumPostOptions changes a forum post. Unset fields are omitted. Use
// Some([]string{}) to clear tags and Some(false) to unpin or unlock.
type EditForumPostOptions struct {
	Title   Optional[string]   `json:"title,omitzero"`
	Content Optional[string]   `json:"content,omitzero"`
	Tags    Optional[[]string] `json:"tags,omitzero"`
	Pinned  Optional[bool]     `json:"pinned,omitzero"`
	Locked  Optional[bool]     `json:"locked,omitzero"`
}

// ForumReplyOptions adds a reply to a forum post. ReplyToID answers one
// particular reply in the same post.
type ForumReplyOptions struct {
	Content   string `json:"content"`
	ReplyToID *int64 `json:"replyToId,omitempty"`
}

// ListForumPosts returns posts in a forum channel, newest first.
func (c *Client) ListForumPosts(ctx context.Context, channelID int64, opts *BeforeOptions) ([]ForumPost, error) {
	query := url.Values{}
	addBeforeQuery(query, opts)
	var out struct {
		Posts []ForumPost `json:"posts"`
	}
	path := "/channels/" + strconv.FormatInt(channelID, 10) + "/posts"
	if err := c.do(ctx, http.MethodGet, path, query, nil, nil, &out); err != nil {
		return nil, err
	}
	return out.Posts, nil
}

// GetForumPost returns one post with its replies, newest first. Use
// BeforeOptions to page older replies.
func (c *Client) GetForumPost(ctx context.Context, channelID, postID int64, opts *BeforeOptions) (*ForumPost, error) {
	query := url.Values{}
	addBeforeQuery(query, opts)
	var out ForumPost
	path := "/channels/" + strconv.FormatInt(channelID, 10) + "/posts/" + strconv.FormatInt(postID, 10)
	if err := c.do(ctx, http.MethodGet, path, query, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateForumPost opens a post in a forum channel as the bot.
func (c *Client) CreateForumPost(ctx context.Context, channelID int64, opts CreateForumPostOptions) (*ForumPost, error) {
	var out ForumPost
	path := "/channels/" + strconv.FormatInt(channelID, 10) + "/posts"
	if err := c.do(ctx, http.MethodPost, path, nil, opts, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// EditForumPost changes a post's title, text, tags, pin state or lock state.
func (c *Client) EditForumPost(ctx context.Context, channelID, postID int64, opts EditForumPostOptions) (*ForumPost, error) {
	var out ForumPost
	path := "/channels/" + strconv.FormatInt(channelID, 10) + "/posts/" + strconv.FormatInt(postID, 10)
	if err := c.do(ctx, http.MethodPatch, path, nil, opts, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteForumPost deletes a post with all its replies.
func (c *Client) DeleteForumPost(ctx context.Context, channelID, postID int64) error {
	path := "/channels/" + strconv.FormatInt(channelID, 10) + "/posts/" + strconv.FormatInt(postID, 10)
	return c.do(ctx, http.MethodDelete, path, nil, nil, nil, nil)
}

// ReplyToForumPost adds a reply to a post as the bot.
func (c *Client) ReplyToForumPost(ctx context.Context, channelID, postID int64, opts ForumReplyOptions) (*ForumReply, error) {
	var out ForumReply
	path := "/channels/" + strconv.FormatInt(channelID, 10) + "/posts/" + strconv.FormatInt(postID, 10) + "/replies"
	if err := c.do(ctx, http.MethodPost, path, nil, opts, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteForumReply deletes one reply from a post.
func (c *Client) DeleteForumReply(ctx context.Context, channelID, postID, replyID int64) error {
	path := "/channels/" + strconv.FormatInt(channelID, 10) +
		"/posts/" + strconv.FormatInt(postID, 10) +
		"/replies/" + strconv.FormatInt(replyID, 10)
	return c.do(ctx, http.MethodDelete, path, nil, nil, nil, nil)
}
