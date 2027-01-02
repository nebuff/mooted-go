package mooted

import "testing"

func TestPermissionConstants(t *testing.T) {
	cases := []struct {
		name string
		got  string
		want string
	}{
		{"administrator", PermissionAdministrator, "administrator"},
		{"manageCommunity", PermissionManageCommunity, "manageCommunity"},
		{"viewAuditLog", PermissionViewAuditLog, "viewAuditLog"},
		{"createInvites", PermissionCreateInvites, "createInvites"},
		{"viewChannel", PermissionViewChannel, "viewChannel"},
		{"manageChannels", PermissionManageChannels, "manageChannels"},
		{"manageRoles", PermissionManageRoles, "manageRoles"},
		{"manageWebhooks", PermissionManageWebhooks, "manageWebhooks"},
		{"manageExpressions", PermissionManageExpressions, "manageExpressions"},
		{"kickMembers", PermissionKickMembers, "kickMembers"},
		{"banMembers", PermissionBanMembers, "banMembers"},
		{"moderateMembers", PermissionModerateMembers, "moderateMembers"},
		{"manageNicknames", PermissionManageNicknames, "manageNicknames"},
		{"changeNickname", PermissionChangeNickname, "changeNickname"},
		{"useExternalEmoji", PermissionUseExternalEmoji, "useExternalEmoji"},
		{"mentionEveryone", PermissionMentionEveryone, "mentionEveryone"},
		{"readHistory", PermissionReadHistory, "readHistory"},
		{"sendMessages", PermissionSendMessages, "sendMessages"},
		{"addReactions", PermissionAddReactions, "addReactions"},
		{"manageMessages", PermissionManageMessages, "manageMessages"},
		{"pinMessages", PermissionPinMessages, "pinMessages"},
		{"createPolls", PermissionCreatePolls, "createPolls"},
		{"createForumPosts", PermissionCreateForumPosts, "createForumPosts"},
		{"sendForumMessages", PermissionSendForumMessages, "sendForumMessages"},
		{"manageForumPosts", PermissionManageForumPosts, "manageForumPosts"},
		{"createEvents", PermissionCreateEvents, "createEvents"},
		{"manageEvents", PermissionManageEvents, "manageEvents"},
		{"moveMembers", PermissionMoveMembers, "moveMembers"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got != tc.want {
				t.Errorf("constant = %q, want %q", tc.got, tc.want)
			}
		})
	}
}

func TestHasPermissionWithConstants(t *testing.T) {
	member := Member{Permissions: []string{PermissionViewChannel, PermissionSendMessages}}
	if !member.HasPermission(PermissionViewChannel) {
		t.Errorf("HasPermission(%s) = false, want true", PermissionViewChannel)
	}
	if !member.HasPermission(PermissionSendMessages) {
		t.Errorf("HasPermission(%s) = false, want true", PermissionSendMessages)
	}
	if member.HasPermission(PermissionManageMessages) {
		t.Errorf("HasPermission(%s) = true, want false", PermissionManageMessages)
	}

	admin := Member{Permissions: []string{PermissionAdministrator}}
	if !admin.HasPermission(PermissionManageCommunity) {
		t.Errorf("administrator HasPermission(%s) = false, want true", PermissionManageCommunity)
	}

	owner := Member{Owner: true}
	if !owner.HasPermission(PermissionMoveMembers) {
		t.Errorf("owner HasPermission(%s) = false, want true", PermissionMoveMembers)
	}
}
