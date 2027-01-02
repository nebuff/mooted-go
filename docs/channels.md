# Channels

## Types and constants

Channel kind constants: `ChannelKindText`, `ChannelKindVoice` and
`ChannelKindForum`.

Overwrite target type constants: `OverwriteTypeRole` and `OverwriteTypeMember`.

`Channel` has these fields:

- `ID`, `CommunityID`, `Name`, `Kind`, `Topic`
- `CategoryID *int64`, `Position`, `Slowmode`, `Private`
- `PermissionOverwrites []Overwrite`

`Category` has `ID`, `Name`, `Position`, `ParentID *int64` and
`PermissionOverwrites []Overwrite`.

`Overwrite` has `ID`, `Type`, `Allow []string` and `Deny []string`. `Allow`
and `Deny` hold Mooted permission names. Use the constants in
[Permissions](permissions.md).

## List, get and create channels

```go
func (c *Client) ListChannels(ctx context.Context, communityID int64) ([]Channel, error)
func (c *Client) GetChannel(ctx context.Context, channelID int64) (*Channel, error)
func (c *Client) CreateChannel(ctx context.Context, communityID int64, opts CreateChannelOptions) (*Channel, error)
```

`CreateChannelOptions` has `Name`, `Kind`, `Topic`, `CategoryID *int64`,
`Position *int`, `Private`, `AllowedUsers []int64`, `AllowedRoles []int64` and
`PermissionOverwrites []Overwrite`. `Kind` defaults to text. `Position` is a
pointer so that `0` (the top) is different from an omitted value.

```go
channel, err := client.CreateChannel(ctx, communityID, mooted.CreateChannelOptions{
	Name:       "releases",
	Kind:       mooted.ChannelKindText,
	Topic:      "Release notes",
	CategoryID: mooted.Ptr(categoryID),
	Position:   mooted.Ptr(0),
})
if err != nil {
	return err
}
```

Creating a channel needs `PermissionManageChannels`.

## Edit and delete channels

```go
func (c *Client) EditChannel(ctx context.Context, channelID int64, opts EditChannelOptions) (*Channel, error)
func (c *Client) DeleteChannel(ctx context.Context, channelID int64) error
```

`EditChannelOptions` has `Optional` fields for `Name`, `Topic`, `CategoryID`,
`Slowmode`, `Position`, `Private`, `AllowedUsers`, `AllowedRoles` and
`PermissionOverwrites`. Unset fields are omitted. Use `Null[int64]()` for
`CategoryID` to remove the channel from its category.

```go
channel, err := client.EditChannel(ctx, channelID, mooted.EditChannelOptions{
	Topic:      mooted.Some("Updated topic"),
	CategoryID: mooted.Null[int64](),
})
```

`DeleteChannel` deletes the channel and its messages.

## Permission overwrites

Channel overwrites:

```go
func (c *Client) SetChannelPermission(ctx context.Context, channelID int64, targetType string, targetID int64, allow, deny []string) error
func (c *Client) DeleteChannelPermission(ctx context.Context, channelID int64, targetType string, targetID int64) error
```

Category overwrites:

```go
func (c *Client) SetCategoryPermission(ctx context.Context, communityID, categoryID int64, targetType string, targetID int64, allow, deny []string) error
func (c *Client) DeleteCategoryPermission(ctx context.Context, communityID, categoryID int64, targetType string, targetID int64) error
```

`targetType` is `OverwriteTypeRole` or `OverwriteTypeMember`. For `@everyone`,
use the community `EveryoneRoleID` as the target ID. `SetChannelPermission`
replaces the whole overwrite for that target.

```go
err := client.SetChannelPermission(ctx, channelID, mooted.OverwriteTypeMember, 654,
	[]string{mooted.PermissionViewChannel},
	[]string{mooted.PermissionSendMessages},
)
if err != nil {
	return err
}

err = client.DeleteChannelPermission(ctx, channelID, mooted.OverwriteTypeMember, 654)
```

A bot can only allow or deny permissions it holds itself. Role overwrites need
a role below the bot's highest role, or `@everyone`. Member overwrites need no
role hierarchy. Setting overwrites needs `PermissionManageChannels`.

## Categories

```go
func (c *Client) ListCategories(ctx context.Context, communityID int64) ([]Category, error)
func (c *Client) CreateCategory(ctx context.Context, communityID int64, opts CreateCategoryOptions) (*Category, error)
func (c *Client) EditCategory(ctx context.Context, communityID, categoryID int64, opts EditCategoryOptions) error
func (c *Client) DeleteCategory(ctx context.Context, communityID, categoryID int64) error
```

`CreateCategoryOptions` has `Name`, `ParentID *int64`, `Position *int` and
`PermissionOverwrites []Overwrite`.

`EditCategoryOptions` has `Optional` fields for `Name`, `ParentID`, `Position`
and `PermissionOverwrites`. `EditCategory` returns only an error. Use
`Null[int64]()` for `ParentID` to move the category out of its parent.

```go
category, err := client.CreateCategory(ctx, communityID, mooted.CreateCategoryOptions{
	Name: "Support",
})
if err != nil {
	return err
}

err = client.EditCategory(ctx, communityID, category.ID, mooted.EditCategoryOptions{
	Name: mooted.Some("Help"),
})
if err != nil {
	return err
}

err = client.DeleteCategory(ctx, communityID, category.ID)
```

`DeleteCategory` deletes the category. Its channels stay and move out of it.

## Private channels

Set `Private: true` and add `AllowedUsers` or `AllowedRoles` to create a private
channel such as a ticket channel:

```go
channel, err := client.CreateChannel(ctx, communityID, mooted.CreateChannelOptions{
	Name:         "ticket-42",
	Kind:         mooted.ChannelKindText,
	Private:      true,
	AllowedUsers: []int64{654},
})
```

To make an existing channel private:

```go
channel, err := client.EditChannel(ctx, channelID, mooted.EditChannelOptions{
	Private:      mooted.Some(true),
	AllowedUsers: mooted.Some([]int64{654}),
})
```

To make it public again, send `Private: mooted.Some(false)`. To remove one
person from a private channel, call `DeleteChannelPermission` with
`OverwriteTypeMember`. `Private` cannot be combined with
`PermissionOverwrites` in one request.
