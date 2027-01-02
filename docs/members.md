# Members

## Users and members

`User` has `ID`, `PublicID`, `Username`, `DisplayName`, `AvatarURL`,
`BannerURL`, `Bot Bool` and `CreatedAt`.

`User` methods:

- `Name()` returns `DisplayName`, or `Username` when it is empty.
- `Mention()` returns `<@id>` for a user, or `<@publicId>` when `ID` is zero.
  It returns an empty string when neither is set.
- `IsBot()` reports whether the account is a bot.

`Member` embeds `User` and adds `Nickname`, `JoinedAt`, `TimeoutUntil`,
`RoleIDs []int64`, `Owner`, `Permissions []string` and `Bio`.

`Member.HasPermission(permission string) bool` checks a community level
permission. Owners and members with `PermissionAdministrator` have every
permission. It does not check channel overwrites.

```go
if member.HasPermission(mooted.PermissionSendMessages) {
	// The member can send messages in the community.
}
```

Permission constants are listed in [Permissions](permissions.md).

## List and search members

```go
func (c *Client) ListMembers(ctx context.Context, communityID int64, opts *ListMembersOptions) (*MembersPage, error)
func (c *Client) SearchMembers(ctx context.Context, communityID int64, queryText string, limit int) ([]Member, error)
```

`ListMembersOptions` has `Limit`, `After` and `IDs []string`. When `IDs` is set,
`Limit` and `After` are ignored. IDs are user IDs or public IDs.

`MembersPage` has `Members []Member` and `Next *int64`. `Next` is the `After`
value for the next page, or nil on the last page.

```go
page, err := client.ListMembers(ctx, communityID, &mooted.ListMembersOptions{
	Limit: 100,
})
if err != nil {
	return err
}

found, err := client.SearchMembers(ctx, communityID, "neru", 25)
```

Listing and searching members needs the Server Members intent. Without the
intent, the API returns `ErrorCodeMissingIntent`. For large bots without
verification, it can return `ErrorCodeVerificationRequired`.

## Get a member or user

```go
func (c *Client) GetMember(ctx context.Context, communityID int64, userID string) (*Member, error)
func (c *Client) GetUser(ctx context.Context, userID string) (*User, error)
```

`userID` can be an internal user ID or a public ID, as a string. `GetUser`
returns a user who shares a community with the bot. Single lookups need no
Server Members intent.

```go
member, err := client.GetMember(ctx, communityID, "123")
user, err := client.GetUser(ctx, "123")
```

## Presences

`Presence` has `UserID`, `Status`, `Activity`, `Online`.

```go
func (c *Client) ListPresences(ctx context.Context, communityID int64, opts *PageOptions) (*PresencesPage, error)
```

`PresencesPage` has `Presences []Presence` and `Next *int64`. This call needs
the Presence intent. Invisible members always appear offline.

```go
presences, err := client.ListPresences(ctx, communityID, &mooted.PageOptions{
	Limit: 100,
})
```

## Kick, ban and unban

```go
func (c *Client) KickMember(ctx context.Context, communityID, userID int64, reason string) error
func (c *Client) BanMember(ctx context.Context, communityID, userID int64, opts *BanOptions) error
func (c *Client) ListBans(ctx context.Context, communityID int64, opts *PageOptions) (*BansPage, error)
func (c *Client) GetBan(ctx context.Context, communityID, userID int64) (*Ban, error)
func (c *Client) UnbanMember(ctx context.Context, communityID, userID int64) error
```

Kicking needs `PermissionKickMembers`. Banning, listing bans, getting a ban and
removing a ban need `PermissionBanMembers`.

`BanOptions` has `Reason` and `DeleteMessageSeconds`. A nil `opts` sends no
body. An empty reason on `KickMember` is omitted.

`Ban` has `UserID`, `User`, `Reason`, `ModeratorID` and `CreatedAt`.
`BansPage` has `Bans []Ban` and `Next *int64`.

```go
err := client.KickMember(ctx, communityID, userID, "Spam")
if err != nil {
	return err
}

err = client.BanMember(ctx, communityID, userID, &mooted.BanOptions{
	Reason:               "Repeated spam",
	DeleteMessageSeconds: 3600,
})
```

A bot can only kick or ban members ranked below its highest role. It can never
act on the community owner.

## Nicknames and timeouts

```go
func (c *Client) EditMember(ctx context.Context, communityID, userID int64, opts EditMemberOptions) (*Member, error)
```

`EditMemberOptions` has `Optional` fields for `Nickname`, `TimeoutUntil` and
`Reason`. `TimeoutUntil` is `Optional[time.Time]` and is sent as RFC 3339, for
example `2026-11-08T13:00:00Z`.

Use `Null[string]()` to reset the nickname and `Null[time.Time]()` to lift a
timeout. The API also accepts the millisecond form for a timeout.

```go
member, err := client.EditMember(ctx, communityID, userID, mooted.EditMemberOptions{
	Nickname:     mooted.Some("New nickname"),
	TimeoutUntil: mooted.Null[time.Time](),
	Reason:       mooted.Some("Requested by moderator"),
})
```

Changing a nickname needs `PermissionManageNicknames` for another member, or
`PermissionChangeNickname` for the bot's own nickname. Setting or lifting a
timeout needs `PermissionModerateMembers`. A bot cannot time out the owner,
another administrator, or a member ranked at or above it.
