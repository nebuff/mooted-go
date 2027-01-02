package mooted

// Permission names used by the Mooted API. Use them with Member.HasPermission
// and in role or channel permission overwrites.
const (
	// PermissionAdministrator grants every permission and bypasses channel
	// restrictions, but not the role hierarchy or owner protection.
	PermissionAdministrator = "administrator"
	// PermissionManageCommunity renames a community and manages its invites.
	PermissionManageCommunity = "manageCommunity"
	// PermissionViewAuditLog reads the audit log.
	PermissionViewAuditLog = "viewAuditLog"
	// PermissionCreateInvites creates, lists and deletes the bot's own invites.
	PermissionCreateInvites = "createInvites"
	// PermissionViewChannel views channels and their contents.
	PermissionViewChannel = "viewChannel"
	// PermissionManageChannels creates, edits and deletes channels and
	// categories, and manages their permission overwrites.
	PermissionManageChannels = "manageChannels"
	// PermissionManageRoles creates, edits and deletes roles, and assigns roles
	// to members.
	PermissionManageRoles = "manageRoles"
	// PermissionManageWebhooks creates, edits, lists and deletes webhooks.
	PermissionManageWebhooks = "manageWebhooks"
	// PermissionManageExpressions adds, renames and deletes emojis and stickers.
	PermissionManageExpressions = "manageExpressions"
	// PermissionKickMembers kicks members.
	PermissionKickMembers = "kickMembers"
	// PermissionBanMembers bans and unbans members, and lists bans.
	PermissionBanMembers = "banMembers"
	// PermissionModerateMembers times out members.
	PermissionModerateMembers = "moderateMembers"
	// PermissionManageNicknames edits member nicknames.
	PermissionManageNicknames = "manageNicknames"
	// PermissionChangeNickname changes the bot's own nickname. @everyone holds
	// it unless a community removed it.
	PermissionChangeNickname = "changeNickname"
	// PermissionUseExternalEmoji uses custom emojis from another community.
	PermissionUseExternalEmoji = "useExternalEmoji"
	// PermissionMentionEveryone mentions @everyone and @here.
	PermissionMentionEveryone = "mentionEveryone"
	// PermissionReadHistory reads message history.
	PermissionReadHistory = "readHistory"
	// PermissionSendMessages sends and edits messages.
	PermissionSendMessages = "sendMessages"
	// PermissionAddReactions adds reactions to messages.
	PermissionAddReactions = "addReactions"
	// PermissionManageMessages deletes messages and removes other people's
	// reactions.
	PermissionManageMessages = "manageMessages"
	// PermissionPinMessages pins and unpins messages.
	PermissionPinMessages = "pinMessages"
	// PermissionCreatePolls creates polls.
	PermissionCreatePolls = "createPolls"
	// PermissionCreateForumPosts creates forum posts.
	PermissionCreateForumPosts = "createForumPosts"
	// PermissionSendForumMessages replies to forum posts.
	PermissionSendForumMessages = "sendForumMessages"
	// PermissionManageForumPosts edits, tags, pins, locks and deletes forum
	// posts, and deletes forum replies.
	PermissionManageForumPosts = "manageForumPosts"
	// PermissionCreateEvents creates community events.
	PermissionCreateEvents = "createEvents"
	// PermissionManageEvents creates, edits, starts, ends and deletes community
	// events.
	PermissionManageEvents = "manageEvents"
	// PermissionMoveMembers moves or disconnects members in voice.
	PermissionMoveMembers = "moveMembers"
)
