# Permissions

The `mooted` package exports one constant for each Mooted permission name.
Use them instead of raw strings with `Member.HasPermission`, role
`Permissions` maps and channel or category permission overwrites.

The names below cover the 25 permissions in the Permissions page of the API
docs and three more names that the API docs mention in endpoint notes:
`changeNickname`, `useExternalEmoji` and `mentionEveryone`.

## Constants

| Constant | API name | What it allows |
| --- | --- | --- |
| `PermissionAdministrator` | `administrator` | Everything. Bypasses channel restrictions but not the role hierarchy or owner protection. |
| `PermissionManageCommunity` | `manageCommunity` | Rename a community, list invites and delete an invite. |
| `PermissionViewAuditLog` | `viewAuditLog` | Read the audit log. |
| `PermissionCreateInvites` | `createInvites` | Create an invite, list the bot's own invites and delete its own invites. |
| `PermissionViewChannel` | `viewChannel` | See a channel and use most channel endpoints. |
| `PermissionManageChannels` | `manageChannels` | Create, edit and delete channels and categories, and manage their permission overwrites. |
| `PermissionManageRoles` | `manageRoles` | Create, edit and delete roles, give a role to a member and take a role from a member. |
| `PermissionManageWebhooks` | `manageWebhooks` | Create, list, edit and delete webhooks. |
| `PermissionManageExpressions` | `manageExpressions` | Add, rename and delete emojis and stickers. |
| `PermissionKickMembers` | `kickMembers` | Kick a member. |
| `PermissionBanMembers` | `banMembers` | Ban a member, list bans, get a ban and remove a ban. |
| `PermissionModerateMembers` | `moderateMembers` | Set or clear a member timeout. |
| `PermissionManageNicknames` | `manageNicknames` | Edit another member's nickname. |
| `PermissionChangeNickname` | `changeNickname` | Change or reset the bot's own nickname. `@everyone` holds it unless the community removed it. |
| `PermissionReadHistory` | `readHistory` | Read message history, get a message, list reactions, list pinned messages, read forum posts, get poll results and end a poll. |
| `PermissionSendMessages` | `sendMessages` | Send and edit messages, show typing, create a poll, respond to an interaction, manage the interaction response and follow ups, and create a webhook. |
| `PermissionAddReactions` | `addReactions` | Add a reaction to a message. |
| `PermissionUseExternalEmoji` | `useExternalEmoji` | Use custom emojis from another community in reactions. |
| `PermissionMentionEveryone` | `mentionEveryone` | Mention `@everyone` and `@here`. |
| `PermissionManageMessages` | `manageMessages` | Delete a message, remove another person's reaction, delete many messages and end a poll. |
| `PermissionPinMessages` | `pinMessages` | Pin and unpin messages. |
| `PermissionCreatePolls` | `createPolls` | Create a poll. |
| `PermissionCreateForumPosts` | `createForumPosts` | Create a forum post. |
| `PermissionSendForumMessages` | `sendForumMessages` | Reply to a forum post. |
| `PermissionManageForumPosts` | `manageForumPosts` | Edit, tag, pin, lock and delete forum posts, and delete forum replies. |
| `PermissionCreateEvents` | `createEvents` | Create a community event. |
| `PermissionManageEvents` | `manageEvents` | Create, edit, start, end and delete community events. |
| `PermissionMoveMembers` | `moveMembers` | Move or disconnect a member in voice. |

## HasPermission

```go
func (m Member) HasPermission(permission string) bool
```

`Member.HasPermission` checks a community level permission. An empty string
returns false. Owners return true. A member with `PermissionAdministrator`
returns true for every permission. It does not check channel overwrites.

```go
if member.HasPermission(mooted.PermissionManageMessages) {
	// The member has the permission in this community.
}
```

The `Member.Permissions` slice holds API strings. The constants match those
strings, so they work in both places:

```go
member := mooted.Member{
	Permissions: []string{
		mooted.PermissionViewChannel,
		mooted.PermissionSendMessages,
	},
}
allowed := member.HasPermission(mooted.PermissionViewChannel)
```

## Roles and overwrites

A role's `Permissions` is `map[string]bool` keyed by permission name:

```go
opts := mooted.CreateRoleOptions{
	Name: "Helper",
	Permissions: map[string]bool{
		mooted.PermissionViewChannel:    true,
		mooted.PermissionManageMessages: true,
	},
}
```

A channel or category `Overwrite` has `Allow` and `Deny` slices of permission
names:

```go
overwrite := mooted.Overwrite{
	ID:    everyoneRoleID,
	Type:  mooted.OverwriteTypeRole,
	Allow: []string{mooted.PermissionViewChannel},
	Deny:  []string{mooted.PermissionSendMessages},
}
```

The API rejects unknown permission names.

## How permissions are resolved

A bot's permissions work like a member's. They come from `@everyone` and the
bot's current roles. Channel and category overwrites can add or remove
permissions. The owner and anyone with `PermissionAdministrator` bypass channel
restrictions. The role hierarchy and owner protection still apply.

Community managers can only grant permissions they hold themselves. A bot can
only allow or deny permissions it holds itself in an overwrite.

A request that lacks a permission gets HTTP 403 with
`ErrorCodeMissingPermissions`. See [Errors](errors.md).
