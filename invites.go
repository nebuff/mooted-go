package mooted

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// Invite is a community invite code. CreateInvite returns zero values for
// CreatorID, Uses and CreatedAt because the create response does not include
// them.
type Invite struct {
	Code        string `json:"code"`
	CommunityID int64  `json:"communityId"`
	ChannelID   int64  `json:"channelId"`
	CreatorID   int64  `json:"creatorId"`
	Uses        int    `json:"uses"`
	MaxUses     int    `json:"maxUses"`
	// ExpiresAt is an ISO 8601 time, or an empty string when the invite never expires.
	ExpiresAt string `json:"expiresAt"`
	CreatedAt string `json:"createdAt"`
}

// CreateInviteOptions creates an invite for one channel.
type CreateInviteOptions struct {
	ChannelID int64 `json:"channelId"`
	// MaxUses is how many times the invite can be used. Zero means unlimited.
	MaxUses int `json:"maxUses,omitempty"`
	// ExpiresIn is the number of seconds until the invite expires. Nil uses the
	// API default of 86400. Use Ptr(0) for an invite that never expires.
	ExpiresIn *int `json:"expiresIn,omitempty"`
}

// CreateInvite creates an invite code that opens the given channel. Share it
// as https://mooted.app/invite/CODE.
func (c *Client) CreateInvite(ctx context.Context, communityID int64, opts CreateInviteOptions) (*Invite, error) {
	var out Invite
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/invites"
	if err := c.do(ctx, http.MethodPost, path, nil, opts, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListInvites lists working invites, newest first. A bot with only Create
// invites sees the invites it made itself.
func (c *Client) ListInvites(ctx context.Context, communityID int64) ([]Invite, error) {
	var out struct {
		Invites []Invite `json:"invites"`
	}
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/invites"
	if err := c.do(ctx, http.MethodGet, path, nil, nil, nil, &out); err != nil {
		return nil, err
	}
	return out.Invites, nil
}

// DeleteInvite stops an invite from working.
func (c *Client) DeleteInvite(ctx context.Context, communityID int64, code string) error {
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/invites/" + url.PathEscape(code)
	return c.do(ctx, http.MethodDelete, path, nil, nil, nil, nil)
}
