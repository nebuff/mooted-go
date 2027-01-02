# Roles

## Role type

`Role` is a community role with its permission map:

- `ID`, `Name`, `Color`
- `Permissions map[string]bool`
- `Mentionable`, `Hoist`, `Position`
- `Managed`: true for a bot's installation role
- `Everyone`: true for the `@everyone` role

The keys of `Permissions` are Mooted permission names. Use the constants in
[Permissions](permissions.md).

## List roles

```go
func (c *Client) ListRoles(ctx context.Context, communityID int64) ([]Role, error)
```

`ListRoles` returns the community's roles, highest first. It needs
`PermissionViewChannel`.

```go
roles, err := client.ListRoles(ctx, communityID)
if err != nil {
	return err
}
for _, role := range roles {
	fmt.Println(role.ID, role.Name, role.Position)
}
```

## Create a role

```go
func (c *Client) CreateRole(ctx context.Context, communityID int64, opts CreateRoleOptions) (*Role, error)
```

`CreateRoleOptions` has `Name`, `Color`, `Permissions map[string]bool`,
`Mentionable` and `Hoist`. `Color` defaults to `#ffffff`. `Permissions` is
omitted when it is nil or empty.

```go
role, err := client.CreateRole(ctx, communityID, mooted.CreateRoleOptions{
	Name:  "Moderator",
	Color: "#447fd8",
	Permissions: map[string]bool{
		mooted.PermissionKickMembers:    true,
		mooted.PermissionManageMessages: true,
		mooted.PermissionViewChannel:    true,
	},
	Mentionable: true,
})
```

`CreateRole` puts the new role at the bottom of the role list. Creating roles
needs `PermissionManageRoles`.

## Edit a role

```go
func (c *Client) EditRole(ctx context.Context, communityID, roleID int64, opts EditRoleOptions) (*Role, error)
```

`EditRoleOptions` has `Optional` fields for `Name`, `Color`, `Permissions`,
`Mentionable` and `Hoist`. The zero value of each field is omitted. Use `Some`
to set a field.

```go
updated, err := client.EditRole(ctx, communityID, roleID, mooted.EditRoleOptions{
	Name:        mooted.Some("Senior moderator"),
	Mentionable: mooted.Some(false),
	Permissions: mooted.Some(map[string]bool{
		mooted.PermissionKickMembers:      true,
		mooted.PermissionBanMembers:       true,
		mooted.PermissionManageMessages:   true,
		mooted.PermissionManageNicknames:  true,
		mooted.PermissionViewChannel:      true,
	}),
})
```

Editing a role needs `PermissionManageRoles`.

## Delete a role

```go
func (c *Client) DeleteRole(ctx context.Context, communityID, roleID int64) error
```

`DeleteRole` deletes the role and removes it from everyone who had it.

```go
err := client.DeleteRole(ctx, communityID, roleID)
```

## Give and take member roles

```go
func (c *Client) AddMemberRole(ctx context.Context, communityID, userID, roleID int64) error
func (c *Client) RemoveMemberRole(ctx context.Context, communityID, userID, roleID int64) error
```

```go
err := client.AddMemberRole(ctx, communityID, userID, roleID)
if err != nil {
	return err
}

err = client.RemoveMemberRole(ctx, communityID, userID, roleID)
```

These calls need `PermissionManageRoles`.

## Role hierarchy

A bot can only manage roles below its own highest role. It can only change the
roles of members ranked below it. It can never edit `@everyone`, edit its own
installation role, or act on the community owner. It also cannot give a role a
permission it does not hold itself.
