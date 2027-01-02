# Communities

## List and get communities

`InstalledCommunity` is one item from `ListCommunities`:

- `CommunityID`, `Name`, `IconURL`
- `Permissions []string`, `CreatedAt`

`Community` is the detailed object from `GetCommunity`:

- `ID`, `Name`, `IconURL`, `OwnerID`, `MemberCount`
- `EveryoneRoleID`, `CreatedAt`

```go
func (c *Client) ListCommunities(ctx context.Context) ([]InstalledCommunity, error)
func (c *Client) GetCommunity(ctx context.Context, communityID int64) (*Community, error)
```

```go
communities, err := client.ListCommunities(ctx)
if err != nil {
	return err
}
for _, community := range communities {
	fmt.Println(community.CommunityID, community.Name)
}

community, err := client.GetCommunity(ctx, communityID)
```

`EveryoneRoleID` is the role ID to use for `@everyone` permission overwrites.
`Permissions` shows the community level permissions the bot holds right now.

## Rename a community

```go
func (c *Client) RenameCommunity(ctx context.Context, communityID int64, name string) (*Community, error)
```

Renaming needs `PermissionManageCommunity`.

```go
community, err := client.RenameCommunity(ctx, communityID, "New name")
```

## The bot's own profile in a community

```go
func (c *Client) GetBotMember(ctx context.Context, communityID int64) (*Member, error)
func (c *Client) EditBotProfile(ctx context.Context, communityID int64, opts EditBotProfileOptions) (*Member, error)
```

`GetBotMember` returns the bot's own membership and current permissions in the
community.

`EditBotProfileOptions` has four `Optional[string]` fields: `Nickname`,
`Avatar`, `Banner` and `Bio`. Use `Null[string]()` to reset a field. Images are
`data:image/...;base64` URIs. A request can be up to 11 MB.

Changing or resetting the nickname needs `PermissionChangeNickname`. The
`@everyone` role holds that permission unless the community removed it.

```go
member, err := client.EditBotProfile(ctx, communityID, mooted.EditBotProfileOptions{
	Nickname: mooted.Some("Deploy bot"),
	Bio:      mooted.Null[string](),
})
if err != nil {
	return err
}
fmt.Println(member.Nickname)
```

## Leave a community

```go
func (c *Client) LeaveCommunity(ctx context.Context, communityID int64) error
```

`LeaveCommunity` uninstalls the bot from the community.

```go
err := client.LeaveCommunity(ctx, communityID)
```

When someone gives the bot a new role or edits one of its roles, the bot gets a
`COMMUNITY_CREATE` event with its new permissions. See [Gateway](gateway.md).

## Invites

`Invite` has these fields: `Code`, `CommunityID`, `ChannelID`, `CreatorID`,
`Uses`, `MaxUses`, `ExpiresAt` and `CreatedAt`. An empty `ExpiresAt` means the
invite never expires. Share an invite as `https://mooted.app/invite/CODE`.

```go
func (c *Client) CreateInvite(ctx context.Context, communityID int64, opts CreateInviteOptions) (*Invite, error)
func (c *Client) ListInvites(ctx context.Context, communityID int64) ([]Invite, error)
func (c *Client) DeleteInvite(ctx context.Context, communityID int64, code string) error
```

`CreateInviteOptions` has `ChannelID`, `MaxUses` (zero means unlimited) and
`ExpiresIn *int` in seconds. A nil `ExpiresIn` uses the API default of 86400.
Use `mooted.Ptr(0)` for an invite that never expires.

`CreateInvite` returns zero values for `CreatorID`, `Uses` and `CreatedAt`,
because the create response does not include them.

```go
invite, err := client.CreateInvite(ctx, communityID, mooted.CreateInviteOptions{
	ChannelID: channelID,
	MaxUses:   10,
	ExpiresIn: mooted.Ptr(0),
})
if err != nil {
	return err
}
fmt.Println("https://mooted.app/invite/" + invite.Code)
```

`ListInvites` lists working invites, newest first. With only
`PermissionCreateInvites`, a bot sees only the invites it made itself. Deleting
another person's invite needs `PermissionManageCommunity`. Creating invites
also needs `PermissionCreateInvites` and `PermissionViewChannel` on the channel.

## Emojis

`CustomEmoji` has `ID`, `Name`, `ImageURL`, `CreatorID`, `CreatedAt` and
`Mention`. `Mention` is the code to put in a message, such as
`":42_party_cat:"`. The `Emoji` type in [Messages](messages.md) is for emojis
on buttons, options and modals.

```go
func (c *Client) ListEmojis(ctx context.Context, communityID int64) ([]CustomEmoji, error)
func (c *Client) AddEmoji(ctx context.Context, communityID int64, opts AddEmojiOptions) (*CustomEmoji, error)
func (c *Client) RenameEmoji(ctx context.Context, communityID, emojiID int64, name string) (*CustomEmoji, error)
func (c *Client) DeleteEmoji(ctx context.Context, communityID, emojiID int64) error
```

`AddEmojiOptions` has `Name` and `Image`. `Name` is 2 to 32 lowercase letters,
numbers or underscores. `Image` is a PNG, JPEG, WebP or GIF data URI up to
1 MB.

```go
emoji, err := client.AddEmoji(ctx, communityID, mooted.AddEmojiOptions{
	Name:  "party_cat",
	Image: imageDataURI,
})
if err != nil {
	return err
}

emoji, err = client.RenameEmoji(ctx, communityID, emoji.ID, "party_parrot")
```

Adding, renaming and deleting emojis needs `PermissionManageExpressions`.

## Stickers

`Sticker` has `ID`, `Name`, `ImageURL`, `CreatorID` and `CreatedAt`.

```go
func (c *Client) ListStickers(ctx context.Context, communityID int64) ([]Sticker, error)
```

```go
stickers, err := client.ListStickers(ctx, communityID)
```

The API has no documented endpoint to create or upload stickers. The client
can only list them.

## Audit log

`AuditLogEntry` has `ID`, `ActorID`, `Action`, `Target`, `Details` and
`CreatedAt`. `Target` is a string because its meaning depends on `Action`.

```go
func (c *Client) ListAuditLog(ctx context.Context, communityID int64, opts *BeforeOptions) ([]AuditLogEntry, error)
```

`ListAuditLog` returns entries newest first. Pass the smallest ID received as
`Before` to get the next page. It needs `PermissionViewAuditLog`.

```go
entries, err := client.ListAuditLog(ctx, communityID, &mooted.BeforeOptions{
	Limit:  50,
	Before: lastSeenID,
})
```
