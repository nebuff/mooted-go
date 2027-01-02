package mooted

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Bool is a JSON boolean that also accepts 0 and 1, because Mooted sends bot
// flags as both booleans and integers.
type Bool bool

// UnmarshalJSON accepts true, false, 0, 1 and their quoted forms.
func (b *Bool) UnmarshalJSON(data []byte) error {
	switch strings.TrimSpace(string(data)) {
	case "true", "1", `"true"`, `"1"`:
		*b = true
		return nil
	case "false", "0", `"false"`, `"0"`, "null", "":
		*b = false
		return nil
	default:
		return fmt.Errorf("mooted: cannot decode %s as a boolean", strings.TrimSpace(string(data)))
	}
}

// MarshalJSON encodes the value as a JSON boolean.
func (b Bool) MarshalJSON() ([]byte, error) {
	if b {
		return []byte("true"), nil
	}
	return []byte("false"), nil
}

// User is a Mooted user or bot account.
type User struct {
	ID          int64  `json:"id"`
	PublicID    string `json:"publicId,omitempty"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	AvatarURL   string `json:"avatarUrl"`
	BannerURL   string `json:"bannerUrl,omitempty"`
	Bot         Bool   `json:"bot"`
	// CreatedAt is set for real accounts when the API sends it.
	CreatedAt string `json:"createdAt,omitempty"`
}

// Name returns the display name when it is set, or the username otherwise.
func (u User) Name() string {
	if u.DisplayName != "" {
		return u.DisplayName
	}
	return u.Username
}

// Mention returns a mention that notifies this user, such as "<@123>". It uses
// the internal user ID, or PublicID when ID is zero. It returns an empty string
// when neither is set.
func (u User) Mention() string {
	if u.ID > 0 {
		return "<@" + strconv.FormatInt(u.ID, 10) + ">"
	}
	if u.PublicID != "" {
		return "<@" + u.PublicID + ">"
	}
	return ""
}

// IsBot reports whether the account is a bot.
func (u User) IsBot() bool { return bool(u.Bot) }

// Member is a community member. It includes the user fields and the member's
// community-specific fields.
type Member struct {
	User
	Nickname     string   `json:"nickname"`
	JoinedAt     string   `json:"joinedAt"`
	TimeoutUntil string   `json:"timeoutUntil,omitempty"`
	RoleIDs      []int64  `json:"roleIds"`
	Owner        bool     `json:"owner,omitempty"`
	Permissions  []string `json:"permissions,omitempty"`
	Bio          string   `json:"bio,omitempty"`
}

// HasPermission reports whether the member has the named community-level
// permission, such as PermissionViewChannel or PermissionSendMessages. Owners
// and members with PermissionAdministrator have every permission. It does not
// check channel overwrites.
func (m Member) HasPermission(permission string) bool {
	if permission == "" {
		return false
	}
	if m.Owner {
		return true
	}
	for _, held := range m.Permissions {
		if held == "administrator" || held == permission {
			return true
		}
	}
	return false
}

// MembersPage is one page from ListMembers.
type MembersPage struct {
	Members []Member `json:"members"`
	// Next is the after value for the next page, or nil on the last page.
	Next *int64 `json:"next"`
}

// ListMembersOptions selects members to list. IDs returns just those members.
type ListMembersOptions struct {
	Limit int
	After int64
	// IDs holds user IDs or public IDs. When it is set, Limit and After are ignored.
	IDs []string
}

// ListMembers lists community members in user ID order. It needs the Server
// Members intent.
func (c *Client) ListMembers(ctx context.Context, communityID int64, opts *ListMembersOptions) (*MembersPage, error) {
	query := url.Values{}
	if opts != nil {
		if len(opts.IDs) > 0 {
			query.Set("ids", strings.Join(opts.IDs, ","))
		} else {
			if opts.Limit > 0 {
				query.Set("limit", strconv.Itoa(opts.Limit))
			}
			if opts.After > 0 {
				query.Set("after", strconv.FormatInt(opts.After, 10))
			}
		}
	}
	var out MembersPage
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/members"
	if err := c.do(ctx, http.MethodGet, path, query, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SearchMembers finds members by username, display name or nickname. A limit
// of 0 uses the API default of 25. It needs the Server Members intent.
func (c *Client) SearchMembers(ctx context.Context, communityID int64, queryText string, limit int) ([]Member, error) {
	query := url.Values{}
	query.Set("query", queryText)
	if limit > 0 {
		query.Set("limit", strconv.Itoa(limit))
	}
	var out struct {
		Members []Member `json:"members"`
	}
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/members/search"
	if err := c.do(ctx, http.MethodGet, path, query, nil, nil, &out); err != nil {
		return nil, err
	}
	return out.Members, nil
}

// GetMember returns one community member. userID can be an internal user ID or
// a public ID.
func (c *Client) GetMember(ctx context.Context, communityID int64, userID string) (*Member, error) {
	var out Member
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/members/" + url.PathEscape(userID)
	if err := c.do(ctx, http.MethodGet, path, nil, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetUser returns a user who shares a community with the bot. userID can be an
// internal user ID or a public ID.
func (c *Client) GetUser(ctx context.Context, userID string) (*User, error) {
	var out User
	path := "/users/" + url.PathEscape(userID)
	if err := c.do(ctx, http.MethodGet, path, nil, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Presence is one member's status and activity.
type Presence struct {
	UserID   int64  `json:"userId"`
	Status   string `json:"status"`
	Activity string `json:"activity"`
	Online   bool   `json:"online"`
}

// PresencesPage is one page from ListPresences.
type PresencesPage struct {
	Presences []Presence `json:"presences"`
	Next      *int64     `json:"next"`
}

// ListPresences lists member presences. It needs the Presence intent.
func (c *Client) ListPresences(ctx context.Context, communityID int64, opts *PageOptions) (*PresencesPage, error) {
	query := url.Values{}
	addPageQuery(query, opts)
	var out PresencesPage
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/presences"
	if err := c.do(ctx, http.MethodGet, path, query, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// KickMember removes a member from a community. An empty reason is omitted.
func (c *Client) KickMember(ctx context.Context, communityID, userID int64, reason string) error {
	var body any
	if reason != "" {
		body = struct {
			Reason string `json:"reason"`
		}{Reason: reason}
	}
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/members/" + strconv.FormatInt(userID, 10)
	return c.do(ctx, http.MethodDelete, path, nil, body, nil, nil)
}

// BanOptions are the optional fields for BanMember.
type BanOptions struct {
	Reason               string `json:"reason,omitempty"`
	DeleteMessageSeconds int    `json:"deleteMessageSeconds,omitempty"`
}

// BanMember bans a member. A nil opts sends no body.
func (c *Client) BanMember(ctx context.Context, communityID, userID int64, opts *BanOptions) error {
	var body any
	if opts != nil {
		body = opts
	}
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/bans/" + strconv.FormatInt(userID, 10)
	return c.do(ctx, http.MethodPut, path, nil, body, nil, nil)
}

// EditMemberOptions changes a member's nickname or timeout. Use Null[T]() to
// reset the nickname or lift the timeout. TimeoutUntil is sent as RFC 3339, for
// example 2026-11-08T13:00:00Z; the API also accepts the millisecond form.
type EditMemberOptions struct {
	Nickname     Optional[string]    `json:"nickname,omitzero"`
	TimeoutUntil Optional[time.Time] `json:"timeoutUntil,omitzero"`
	Reason       Optional[string]    `json:"reason,omitzero"`
}

// EditMember changes another member's nickname or timeout and returns the
// updated member.
func (c *Client) EditMember(ctx context.Context, communityID, userID int64, opts EditMemberOptions) (*Member, error) {
	var out Member
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/members/" + strconv.FormatInt(userID, 10)
	if err := c.do(ctx, http.MethodPatch, path, nil, opts, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Ban is a community ban entry.
type Ban struct {
	UserID      int64  `json:"userId"`
	User        User   `json:"user"`
	Reason      string `json:"reason"`
	ModeratorID int64  `json:"moderatorId"`
	CreatedAt   string `json:"createdAt"`
}

// BansPage is one page from ListBans.
type BansPage struct {
	Bans []Ban  `json:"bans"`
	Next *int64 `json:"next"`
}

// ListBans lists community bans in user ID order.
func (c *Client) ListBans(ctx context.Context, communityID int64, opts *PageOptions) (*BansPage, error) {
	query := url.Values{}
	addPageQuery(query, opts)
	var out BansPage
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/bans"
	if err := c.do(ctx, http.MethodGet, path, query, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetBan returns one ban.
func (c *Client) GetBan(ctx context.Context, communityID, userID int64) (*Ban, error) {
	var out Ban
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/bans/" + strconv.FormatInt(userID, 10)
	if err := c.do(ctx, http.MethodGet, path, nil, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UnbanMember lifts a ban.
func (c *Client) UnbanMember(ctx context.Context, communityID, userID int64) error {
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/bans/" + strconv.FormatInt(userID, 10)
	return c.do(ctx, http.MethodDelete, path, nil, nil, nil, nil)
}
