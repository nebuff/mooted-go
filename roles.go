package mooted

import (
	"context"
	"net/http"
	"strconv"
)

// Role is a community role with its permission map.
type Role struct {
	ID          int64           `json:"id"`
	Name        string          `json:"name"`
	Color       string          `json:"color"`
	Permissions map[string]bool `json:"permissions"`
	Mentionable bool            `json:"mentionable"`
	Hoist       bool            `json:"hoist"`
	Position    int             `json:"position"`
	// Managed is true for a bot's installation role.
	Managed bool `json:"managed"`
	// Everyone is true for the @everyone role.
	Everyone bool `json:"everyone"`
}

// CreateRoleOptions creates a role. Color defaults to #ffffff.
type CreateRoleOptions struct {
	Name        string          `json:"name"`
	Color       string          `json:"color,omitempty"`
	Permissions map[string]bool `json:"permissions,omitempty"`
	Mentionable bool            `json:"mentionable,omitempty"`
	Hoist       bool            `json:"hoist,omitempty"`
}

// EditRoleOptions changes a role. The zero value of each field is omitted;
// use Some to set a field.
type EditRoleOptions struct {
	Name        Optional[string]          `json:"name,omitzero"`
	Color       Optional[string]          `json:"color,omitzero"`
	Permissions Optional[map[string]bool] `json:"permissions,omitzero"`
	Mentionable Optional[bool]            `json:"mentionable,omitzero"`
	Hoist       Optional[bool]            `json:"hoist,omitzero"`
}

// ListRoles lists the community's roles, highest first.
func (c *Client) ListRoles(ctx context.Context, communityID int64) ([]Role, error) {
	var out struct {
		Roles []Role `json:"roles"`
	}
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/roles"
	if err := c.do(ctx, http.MethodGet, path, nil, nil, nil, &out); err != nil {
		return nil, err
	}
	return out.Roles, nil
}

// CreateRole creates a role at the bottom of the role list.
func (c *Client) CreateRole(ctx context.Context, communityID int64, opts CreateRoleOptions) (*Role, error) {
	var out Role
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/roles"
	if err := c.do(ctx, http.MethodPost, path, nil, opts, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// EditRole changes a role's name, colour, permissions, mentionability or hoist.
func (c *Client) EditRole(ctx context.Context, communityID, roleID int64, opts EditRoleOptions) (*Role, error) {
	var out Role
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/roles/" + strconv.FormatInt(roleID, 10)
	if err := c.do(ctx, http.MethodPatch, path, nil, opts, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteRole deletes a role and removes it from everyone who had it.
func (c *Client) DeleteRole(ctx context.Context, communityID, roleID int64) error {
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/roles/" + strconv.FormatInt(roleID, 10)
	return c.do(ctx, http.MethodDelete, path, nil, nil, nil, nil)
}

// AddMemberRole gives a role to a community member.
func (c *Client) AddMemberRole(ctx context.Context, communityID, userID, roleID int64) error {
	path := "/communities/" + strconv.FormatInt(communityID, 10) +
		"/members/" + strconv.FormatInt(userID, 10) +
		"/roles/" + strconv.FormatInt(roleID, 10)
	return c.do(ctx, http.MethodPut, path, nil, nil, nil, nil)
}

// RemoveMemberRole takes a role from a community member.
func (c *Client) RemoveMemberRole(ctx context.Context, communityID, userID, roleID int64) error {
	path := "/communities/" + strconv.FormatInt(communityID, 10) +
		"/members/" + strconv.FormatInt(userID, 10) +
		"/roles/" + strconv.FormatInt(roleID, 10)
	return c.do(ctx, http.MethodDelete, path, nil, nil, nil, nil)
}
