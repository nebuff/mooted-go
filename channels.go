package mooted

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// Channel kinds.
const (
	ChannelKindText  = "text"
	ChannelKindVoice = "voice"
	ChannelKindForum = "forum"
)

// Permission overwrite target types.
const (
	OverwriteTypeRole   = "role"
	OverwriteTypeMember = "member"
)

// Overwrite is a role or member permission overwrite. Allow and Deny hold
// Mooted permission names such as "viewChannel" or "sendMessages".
type Overwrite struct {
	ID    int64    `json:"id"`
	Type  string   `json:"type"`
	Allow []string `json:"allow,omitempty"`
	Deny  []string `json:"deny,omitempty"`
}

// Channel is a text, voice or forum channel.
type Channel struct {
	ID                   int64       `json:"id"`
	CommunityID          int64       `json:"communityId"`
	Name                 string      `json:"name"`
	Kind                 string      `json:"kind"`
	Topic                string      `json:"topic"`
	CategoryID           *int64      `json:"categoryId"`
	Position             int         `json:"position"`
	Slowmode             int         `json:"slowmode"`
	Private              bool        `json:"private"`
	PermissionOverwrites []Overwrite `json:"permissionOverwrites"`
}

// Category is a channel category.
type Category struct {
	ID                   int64       `json:"id"`
	Name                 string      `json:"name"`
	Position             int         `json:"position"`
	ParentID             *int64      `json:"parentId"`
	PermissionOverwrites []Overwrite `json:"permissionOverwrites"`
}

// CreateChannelOptions creates a text, voice or forum channel. Kind defaults
// to text. Position is a pointer so 0 (the top) differs from "append".
type CreateChannelOptions struct {
	Name                 string      `json:"name"`
	Kind                 string      `json:"kind,omitempty"`
	Topic                string      `json:"topic,omitempty"`
	CategoryID           *int64      `json:"categoryId,omitempty"`
	Position             *int        `json:"position,omitempty"`
	Private              bool        `json:"private,omitempty"`
	AllowedUsers         []int64     `json:"allowedUsers,omitempty"`
	AllowedRoles         []int64     `json:"allowedRoles,omitempty"`
	PermissionOverwrites []Overwrite `json:"permissionOverwrites,omitempty"`
}

// EditChannelOptions changes a channel. Unset fields are omitted. Use
// Null[int64]() for CategoryID to remove the channel from its category.
type EditChannelOptions struct {
	Name                 Optional[string]      `json:"name,omitzero"`
	Topic                Optional[string]      `json:"topic,omitzero"`
	CategoryID           Optional[int64]       `json:"categoryId,omitzero"`
	Slowmode             Optional[int]         `json:"slowmode,omitzero"`
	Position             Optional[int]         `json:"position,omitzero"`
	Private              Optional[bool]        `json:"private,omitzero"`
	AllowedUsers         Optional[[]int64]     `json:"allowedUsers,omitzero"`
	AllowedRoles         Optional[[]int64]     `json:"allowedRoles,omitzero"`
	PermissionOverwrites Optional[[]Overwrite] `json:"permissionOverwrites,omitzero"`
}

// CreateCategoryOptions creates a channel category.
type CreateCategoryOptions struct {
	Name                 string      `json:"name"`
	ParentID             *int64      `json:"parentId,omitempty"`
	Position             *int        `json:"position,omitempty"`
	PermissionOverwrites []Overwrite `json:"permissionOverwrites,omitempty"`
}

// EditCategoryOptions changes a category. Unset fields are omitted. Use
// Null[int64]() for ParentID to move the category out of its parent.
type EditCategoryOptions struct {
	Name                 Optional[string]      `json:"name,omitzero"`
	ParentID             Optional[int64]       `json:"parentId,omitzero"`
	Position             Optional[int]         `json:"position,omitzero"`
	PermissionOverwrites Optional[[]Overwrite] `json:"permissionOverwrites,omitzero"`
}

// ListChannels lists the channels the bot can see in a community.
func (c *Client) ListChannels(ctx context.Context, communityID int64) ([]Channel, error) {
	var out struct {
		Channels []Channel `json:"channels"`
	}
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/channels"
	if err := c.do(ctx, http.MethodGet, path, nil, nil, nil, &out); err != nil {
		return nil, err
	}
	return out.Channels, nil
}

// GetChannel returns one channel.
func (c *Client) GetChannel(ctx context.Context, channelID int64) (*Channel, error) {
	var out Channel
	path := "/channels/" + strconv.FormatInt(channelID, 10)
	if err := c.do(ctx, http.MethodGet, path, nil, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateChannel creates a channel. Set Private with AllowedUsers and
// AllowedRoles to create a private channel such as a ticket channel.
func (c *Client) CreateChannel(ctx context.Context, communityID int64, opts CreateChannelOptions) (*Channel, error) {
	var out Channel
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/channels"
	if err := c.do(ctx, http.MethodPost, path, nil, opts, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// EditChannel changes a channel.
func (c *Client) EditChannel(ctx context.Context, channelID int64, opts EditChannelOptions) (*Channel, error) {
	var out Channel
	path := "/channels/" + strconv.FormatInt(channelID, 10)
	if err := c.do(ctx, http.MethodPatch, path, nil, opts, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteChannel deletes a channel and its messages.
func (c *Client) DeleteChannel(ctx context.Context, channelID int64) error {
	path := "/channels/" + strconv.FormatInt(channelID, 10)
	return c.do(ctx, http.MethodDelete, path, nil, nil, nil, nil)
}

func permissionBody(allow, deny []string) any {
	if allow == nil {
		allow = []string{}
	}
	if deny == nil {
		deny = []string{}
	}
	return struct {
		Allow []string `json:"allow"`
		Deny  []string `json:"deny"`
	}{Allow: allow, Deny: deny}
}

// SetChannelPermission creates or replaces one role or member overwrite on a
// channel. targetType is "role" or "member".
func (c *Client) SetChannelPermission(ctx context.Context, channelID int64, targetType string, targetID int64, allow, deny []string) error {
	path := "/channels/" + strconv.FormatInt(channelID, 10) +
		"/permissions/" + url.PathEscape(targetType) + "/" + strconv.FormatInt(targetID, 10)
	return c.do(ctx, http.MethodPut, path, nil, permissionBody(allow, deny), nil, nil)
}

// DeleteChannelPermission removes one role or member overwrite from a channel.
func (c *Client) DeleteChannelPermission(ctx context.Context, channelID int64, targetType string, targetID int64) error {
	path := "/channels/" + strconv.FormatInt(channelID, 10) +
		"/permissions/" + url.PathEscape(targetType) + "/" + strconv.FormatInt(targetID, 10)
	return c.do(ctx, http.MethodDelete, path, nil, nil, nil, nil)
}

// ListCategories lists the channel categories in a community.
func (c *Client) ListCategories(ctx context.Context, communityID int64) ([]Category, error) {
	var out struct {
		Categories []Category `json:"categories"`
	}
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/categories"
	if err := c.do(ctx, http.MethodGet, path, nil, nil, nil, &out); err != nil {
		return nil, err
	}
	return out.Categories, nil
}

// CreateCategory creates a channel category.
func (c *Client) CreateCategory(ctx context.Context, communityID int64, opts CreateCategoryOptions) (*Category, error) {
	var out Category
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/categories"
	if err := c.do(ctx, http.MethodPost, path, nil, opts, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// EditCategory renames, moves or changes the overwrites of a category.
func (c *Client) EditCategory(ctx context.Context, communityID, categoryID int64, opts EditCategoryOptions) error {
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/categories/" + strconv.FormatInt(categoryID, 10)
	return c.do(ctx, http.MethodPatch, path, nil, opts, nil, nil)
}

// DeleteCategory deletes a category. Its channels stay and move out of it.
func (c *Client) DeleteCategory(ctx context.Context, communityID, categoryID int64) error {
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/categories/" + strconv.FormatInt(categoryID, 10)
	return c.do(ctx, http.MethodDelete, path, nil, nil, nil, nil)
}

// SetCategoryPermission creates or replaces one role or member overwrite on a
// category.
func (c *Client) SetCategoryPermission(ctx context.Context, communityID, categoryID int64, targetType string, targetID int64, allow, deny []string) error {
	path := "/communities/" + strconv.FormatInt(communityID, 10) +
		"/categories/" + strconv.FormatInt(categoryID, 10) +
		"/permissions/" + url.PathEscape(targetType) + "/" + strconv.FormatInt(targetID, 10)
	return c.do(ctx, http.MethodPut, path, nil, permissionBody(allow, deny), nil, nil)
}

// DeleteCategoryPermission removes one role or member overwrite from a category.
func (c *Client) DeleteCategoryPermission(ctx context.Context, communityID, categoryID int64, targetType string, targetID int64) error {
	path := "/communities/" + strconv.FormatInt(communityID, 10) +
		"/categories/" + strconv.FormatInt(categoryID, 10) +
		"/permissions/" + url.PathEscape(targetType) + "/" + strconv.FormatInt(targetID, 10)
	return c.do(ctx, http.MethodDelete, path, nil, nil, nil, nil)
}
