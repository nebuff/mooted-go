package mooted

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"testing"
	"time"
)

const liveTestAccountUserID = "58"

func liveWriteClient(t *testing.T) (*Client, int64) {
	t.Helper()
	token := os.Getenv("MOOTED_TEST_BOT_TOKEN")
	communityText := os.Getenv("MOOTED_TEST_COMMUNITY_ID")
	base := os.Getenv("MOOTED_API_BASE")
	if token == "" || communityText == "" || base == "" {
		t.Skip("live write tests need MOOTED_TEST_BOT_TOKEN, MOOTED_TEST_COMMUNITY_ID and MOOTED_API_BASE")
	}
	communityID, err := strconv.ParseInt(communityText, 10, 64)
	if err != nil || communityID <= 0 {
		t.Fatalf("invalid MOOTED_TEST_COMMUNITY_ID")
	}
	return New(token, WithBaseURL(base), WithUserAgent("mooted-go-live-test")), communityID
}

func testContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func isNotFound(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound
}

func isForbidden(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusForbidden
}

func containsString(items []string, want string) bool {
	for _, item := range items {
		if item == want {
			return true
		}
	}
	return false
}

func containsInt64(items []int64, want int64) bool {
	for _, item := range items {
		if item == want {
			return true
		}
	}
	return false
}

type liveTestChannel struct {
	*Channel
	client  *Client
	deleted bool
}

func createLiveChannel(t *testing.T, c *Client, communityID int64, opts CreateChannelOptions) *liveTestChannel {
	t.Helper()
	ctx := testContext(t)
	channel, err := c.CreateChannel(ctx, communityID, opts)
	if err != nil {
		t.Fatalf("CreateChannel(%q): %v", opts.Name, err)
	}
	lc := &liveTestChannel{Channel: channel, client: c}
	t.Cleanup(func() {
		if lc.deleted {
			return
		}
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := c.DeleteChannel(cleanupCtx, channel.ID); err != nil && !isNotFound(err) {
			t.Errorf("cleanup DeleteChannel(%d): %v", channel.ID, err)
		}
	})
	return lc
}

func TestLiveBotAccountCommunity(t *testing.T) {
	c, communityID := liveWriteClient(t)
	ctx := testContext(t)

	me, err := c.GetCurrentBot(ctx)
	if err != nil {
		t.Fatalf("GetCurrentBot: %v", err)
	}
	if me.ID <= 0 || me.Username == "" || !bool(me.Bot) {
		t.Fatalf("unexpected bot user: %+v", me)
	}

	communities, err := c.ListCommunities(ctx)
	if err != nil {
		t.Fatalf("ListCommunities: %v", err)
	}
	found := false
	for _, community := range communities {
		if community.CommunityID == communityID {
			found = true
			if community.Name == "" || !containsString(community.Permissions, "administrator") {
				t.Errorf("installed community = %+v", community)
			}
		}
	}
	if !found {
		t.Fatalf("test bot is not installed in community %d", communityID)
	}

	community, err := c.GetCommunity(ctx, communityID)
	if err != nil {
		t.Fatalf("GetCommunity: %v", err)
	}
	if community.ID != communityID || community.Name == "" || community.OwnerID <= 0 || community.EveryoneRoleID <= 0 || community.MemberCount < 2 {
		t.Errorf("community = %+v", community)
	}

	member, err := c.GetBotMember(ctx, communityID)
	if err != nil {
		t.Fatalf("GetBotMember: %v", err)
	}
	if member.ID != me.ID || !containsString(member.Permissions, "administrator") || len(member.RoleIDs) == 0 {
		t.Errorf("bot member = %+v", member)
	}

	originalName := community.Name
	tempName := originalName + " test"
	renamed, err := c.RenameCommunity(ctx, communityID, tempName)
	if err != nil {
		t.Fatalf("RenameCommunity: %v", err)
	}
	restored := false
	t.Cleanup(func() {
		if restored {
			return
		}
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if _, err := c.RenameCommunity(cleanupCtx, communityID, originalName); err != nil {
			t.Errorf("cleanup RenameCommunity: %v", err)
		}
	})
	if renamed.Name != tempName {
		t.Errorf("renamed community name = %q, want %q", renamed.Name, tempName)
	}
	back, err := c.RenameCommunity(ctx, communityID, originalName)
	if err != nil {
		t.Fatalf("RenameCommunity restore: %v", err)
	}
	restored = true
	if back.Name != originalName {
		t.Errorf("restored community name = %q, want %q", back.Name, originalName)
	}

	profileSet := false
	t.Cleanup(func() {
		if !profileSet {
			return
		}
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_, err := c.EditBotProfile(cleanupCtx, communityID, EditBotProfileOptions{
			Nickname: Null[string](),
			Bio:      Null[string](),
		})
		if err != nil {
			t.Errorf("cleanup EditBotProfile: %v", err)
		}
	})
	profile, err := c.EditBotProfile(ctx, communityID, EditBotProfileOptions{
		Nickname: Some("Live Test Bot"),
		Bio:      Some("mooted-go live test bot"),
	})
	if err != nil {
		t.Fatalf("EditBotProfile: %v", err)
	}
	profileSet = true
	if profile.Nickname != "Live Test Bot" || profile.Bio != "mooted-go live test bot" {
		t.Errorf("bot profile = nickname %q bio %q", profile.Nickname, profile.Bio)
	}
	cleared, err := c.EditBotProfile(ctx, communityID, EditBotProfileOptions{
		Nickname: Null[string](),
		Bio:      Null[string](),
	})
	if err != nil {
		t.Fatalf("EditBotProfile reset: %v", err)
	}
	profileSet = false
	if cleared.Nickname != "" || cleared.Bio != "" {
		t.Errorf("cleared bot profile = nickname %q bio %q", cleared.Nickname, cleared.Bio)
	}

	presenceSet := false
	t.Cleanup(func() {
		if !presenceSet {
			return
		}
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := c.SetPresence(cleanupCtx, PresenceOnline, ""); err != nil {
			t.Errorf("cleanup SetPresence: %v", err)
		}
	})
	if err := c.SetPresence(ctx, PresenceIdle, "mooted-go live test"); err != nil {
		t.Fatalf("SetPresence: %v", err)
	}
	presenceSet = true
	if err := c.SetPresence(ctx, PresenceOnline, ""); err != nil {
		t.Fatalf("SetPresence reset: %v", err)
	}
	presenceSet = false
}

func TestLiveChannelsAndCategories(t *testing.T) {
	c, communityID := liveWriteClient(t)
	ctx := testContext(t)

	community, err := c.GetCommunity(ctx, communityID)
	if err != nil {
		t.Fatalf("GetCommunity: %v", err)
	}

	category, err := c.CreateCategory(ctx, communityID, CreateCategoryOptions{Name: "go-client-category"})
	if err != nil {
		t.Fatalf("CreateCategory: %v", err)
	}
	categoryDeleted := false
	t.Cleanup(func() {
		if categoryDeleted {
			return
		}
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := c.DeleteCategory(cleanupCtx, communityID, category.ID); err != nil && !isNotFound(err) {
			t.Errorf("cleanup DeleteCategory(%d): %v", category.ID, err)
		}
	})
	if category.ID <= 0 || category.Name != "go-client-category" {
		t.Errorf("category = %+v", category)
	}

	if err := c.EditCategory(ctx, communityID, category.ID, EditCategoryOptions{Name: Some("go-client-category-edited")}); err != nil {
		t.Fatalf("EditCategory: %v", err)
	}
	categories, err := c.ListCategories(ctx, communityID)
	if err != nil {
		t.Fatalf("ListCategories: %v", err)
	}
	categoryFound := false
	for _, item := range categories {
		if item.ID == category.ID {
			categoryFound = true
			if item.Name != "go-client-category-edited" {
				t.Errorf("edited category name = %q", item.Name)
			}
		}
	}
	if !categoryFound {
		t.Fatalf("category %d not in ListCategories", category.ID)
	}

	if err := c.SetCategoryPermission(ctx, communityID, category.ID, OverwriteTypeRole, community.EveryoneRoleID, nil, []string{"addReactions"}); err != nil {
		t.Fatalf("SetCategoryPermission: %v", err)
	}
	categories, err = c.ListCategories(ctx, communityID)
	if err != nil {
		t.Fatalf("ListCategories after overwrite: %v", err)
	}
	overwriteFound := false
	for _, item := range categories {
		if item.ID != category.ID {
			continue
		}
		for _, overwrite := range item.PermissionOverwrites {
			if overwrite.ID == community.EveryoneRoleID && overwrite.Type == OverwriteTypeRole && containsString(overwrite.Deny, "addReactions") {
				overwriteFound = true
			}
		}
	}
	if !overwriteFound {
		t.Errorf("category overwrite not found after SetCategoryPermission")
	}
	if err := c.DeleteCategoryPermission(ctx, communityID, category.ID, OverwriteTypeRole, community.EveryoneRoleID); err != nil {
		t.Fatalf("DeleteCategoryPermission: %v", err)
	}
	categories, err = c.ListCategories(ctx, communityID)
	if err != nil {
		t.Fatalf("ListCategories after overwrite delete: %v", err)
	}
	for _, item := range categories {
		if item.ID != category.ID {
			continue
		}
		for _, overwrite := range item.PermissionOverwrites {
			if overwrite.ID == community.EveryoneRoleID {
				t.Errorf("category overwrite still present after DeleteCategoryPermission")
			}
		}
	}

	channel := createLiveChannel(t, c, communityID, CreateChannelOptions{
		Name:       "go-client-text",
		Topic:      "created by live test",
		CategoryID: Ptr(category.ID),
		Position:   Ptr(0),
	})
	if channel.ID <= 0 || channel.Name != "go-client-text" || channel.Kind != ChannelKindText || channel.Topic != "created by live test" || channel.CategoryID == nil || *channel.CategoryID != category.ID {
		t.Errorf("created channel = %+v", channel)
	}

	got, err := c.GetChannel(ctx, channel.ID)
	if err != nil {
		t.Fatalf("GetChannel: %v", err)
	}
	if got.ID != channel.ID || got.Name != "go-client-text" {
		t.Errorf("channel = %+v", got)
	}

	channels, err := c.ListChannels(ctx, communityID)
	if err != nil {
		t.Fatalf("ListChannels: %v", err)
	}
	channelFound := false
	for _, item := range channels {
		if item.ID == channel.ID {
			channelFound = true
		}
	}
	if !channelFound {
		t.Fatalf("channel %d not in ListChannels", channel.ID)
	}

	edited, err := c.EditChannel(ctx, channel.ID, EditChannelOptions{
		Name:       Some("go-client-text-edited"),
		Topic:      Some("edited topic"),
		Slowmode:   Some(3),
		CategoryID: Null[int64](),
	})
	if err != nil {
		t.Fatalf("EditChannel: %v", err)
	}
	if edited.Name != "go-client-text-edited" || edited.Topic != "edited topic" || edited.Slowmode != 3 || edited.CategoryID != nil {
		t.Errorf("edited channel = %+v", edited)
	}

	if err := c.SetChannelPermission(ctx, channel.ID, OverwriteTypeRole, community.EveryoneRoleID, []string{"viewChannel"}, []string{"addReactions"}); err != nil {
		t.Fatalf("SetChannelPermission: %v", err)
	}
	got, err = c.GetChannel(ctx, channel.ID)
	if err != nil {
		t.Fatalf("GetChannel after overwrite: %v", err)
	}
	channelOverwriteFound := false
	for _, overwrite := range got.PermissionOverwrites {
		if overwrite.ID == community.EveryoneRoleID && overwrite.Type == OverwriteTypeRole {
			channelOverwriteFound = true
			if !containsString(overwrite.Allow, "viewChannel") || !containsString(overwrite.Deny, "addReactions") {
				t.Errorf("channel overwrite = %+v", overwrite)
			}
		}
	}
	if !channelOverwriteFound {
		t.Errorf("channel overwrite not found after SetChannelPermission")
	}
	if err := c.DeleteChannelPermission(ctx, channel.ID, OverwriteTypeRole, community.EveryoneRoleID); err != nil {
		t.Fatalf("DeleteChannelPermission: %v", err)
	}
	got, err = c.GetChannel(ctx, channel.ID)
	if err != nil {
		t.Fatalf("GetChannel after overwrite delete: %v", err)
	}
	for _, overwrite := range got.PermissionOverwrites {
		if overwrite.ID == community.EveryoneRoleID && overwrite.Type == OverwriteTypeRole {
			t.Errorf("channel overwrite still present after DeleteChannelPermission")
		}
	}

	if err := c.DeleteChannel(ctx, channel.ID); err != nil {
		t.Fatalf("DeleteChannel: %v", err)
	}
	channel.deleted = true
	if _, err := c.GetChannel(ctx, channel.ID); !isNotFound(err) && !isForbidden(err) {
		t.Errorf("GetChannel after delete = %v, want 403 or 404", err)
	}

	if err := c.DeleteCategory(ctx, communityID, category.ID); err != nil {
		t.Fatalf("DeleteCategory: %v", err)
	}
	categoryDeleted = true
	categories, err = c.ListCategories(ctx, communityID)
	if err != nil {
		t.Fatalf("ListCategories after delete: %v", err)
	}
	for _, item := range categories {
		if item.ID == category.ID {
			t.Errorf("category %d still in ListCategories after delete", category.ID)
		}
	}
}

func TestLiveMessages(t *testing.T) {
	c, communityID := liveWriteClient(t)
	ctx := testContext(t)

	me, err := c.GetCurrentBot(ctx)
	if err != nil {
		t.Fatalf("GetCurrentBot: %v", err)
	}
	channel := createLiveChannel(t, c, communityID, CreateChannelOptions{Name: "go-client-messages"})

	if err := c.TriggerTyping(ctx, channel.ID); err != nil {
		t.Fatalf("TriggerTyping: %v", err)
	}

	sent, err := c.SendMessage(ctx, channel.ID, MessageOptions{
		Content: "hello from mooted-go live test",
		Embeds: []Embed{{
			Title:       "Live test",
			Description: "Embed body",
			Color:       Ptr(5793266),
		}},
		Components: []Component{{
			Type: ComponentActionRow,
			Components: []Component{{
				Type:     ComponentButton,
				Style:    ButtonStylePrimary,
				Label:    "Press",
				CustomID: "go-live-button",
			}},
		}},
		AllowedMentions: &AllowedMentions{Parse: []string{}},
		IdempotencyKey:  fmt.Sprintf("mooted-go-live-%d", time.Now().UnixNano()),
	})
	if err != nil {
		t.Fatalf("SendMessage: %v", err)
	}
	if sent.ID <= 0 || sent.ChannelID != channel.ID || sent.Content != "hello from mooted-go live test" {
		t.Errorf("sent message = id %d channel %d content %q", sent.ID, sent.ChannelID, sent.Content)
	}
	if len(sent.Embeds) != 1 || sent.Embeds[0].Title != "Live test" || len(sent.Components) != 1 || sent.Author.ID != me.ID {
		t.Errorf("sent message extras = embeds %d components %d author %d", len(sent.Embeds), len(sent.Components), sent.Author.ID)
	}

	reply, err := c.SendMessage(ctx, channel.ID, MessageOptions{
		Content:   "reply from mooted-go live test",
		ReplyToID: Ptr(sent.ID),
	})
	if err != nil {
		t.Fatalf("SendMessage reply: %v", err)
	}
	if reply.ID <= 0 || reply.ReplyToID == nil || *reply.ReplyToID != sent.ID {
		t.Errorf("reply = id %d replyTo %v", reply.ID, reply.ReplyToID)
	}

	got, err := c.GetMessage(ctx, channel.ID, sent.ID)
	if err != nil {
		t.Fatalf("GetMessage: %v", err)
	}
	if got.ID != sent.ID || got.Content != sent.Content {
		t.Errorf("got message = id %d content %q", got.ID, got.Content)
	}

	history, err := c.ListMessages(ctx, channel.ID, &ListMessagesOptions{Limit: 10})
	if err != nil {
		t.Fatalf("ListMessages: %v", err)
	}
	if len(history) < 2 {
		t.Fatalf("history length = %d, want at least 2", len(history))
	}
	historyIDs := map[int64]bool{}
	for _, message := range history {
		historyIDs[message.ID] = true
	}
	if !historyIDs[sent.ID] || !historyIDs[reply.ID] {
		t.Errorf("history does not contain sent messages")
	}

	edited, err := c.EditMessage(ctx, channel.ID, sent.ID, EditMessageOptions{
		Content:    Some("edited from mooted-go live test"),
		Embeds:     Some([]Embed{}),
		Components: Some([]Component{}),
	})
	if err != nil {
		t.Fatalf("EditMessage: %v", err)
	}
	if edited.Content != "edited from mooted-go live test" || len(edited.Embeds) != 0 || len(edited.Components) != 0 {
		t.Errorf("edited message = content %q embeds %d components %d", edited.Content, len(edited.Embeds), len(edited.Components))
	}

	if err := c.AddReaction(ctx, channel.ID, sent.ID, "👍"); err != nil {
		t.Fatalf("AddReaction: %v", err)
	}
	reactionUsers, err := c.ListReactions(ctx, channel.ID, sent.ID, "👍", nil)
	if err != nil {
		t.Fatalf("ListReactions: %v", err)
	}
	botReacted := false
	for _, user := range reactionUsers.Users {
		if user.ID == me.ID {
			botReacted = true
		}
	}
	if !botReacted {
		t.Errorf("bot reaction not listed; users = %d", len(reactionUsers.Users))
	}
	if err := c.RemoveOwnReaction(ctx, channel.ID, sent.ID, "👍"); err != nil {
		t.Fatalf("RemoveOwnReaction: %v", err)
	}
	reactionUsers, err = c.ListReactions(ctx, channel.ID, sent.ID, "👍", nil)
	if err != nil {
		t.Fatalf("ListReactions after remove: %v", err)
	}
	for _, user := range reactionUsers.Users {
		if user.ID == me.ID {
			t.Errorf("bot reaction still listed after RemoveOwnReaction")
		}
	}
	if reactionUsers.Next != nil {
		t.Errorf("reaction users Next = %v, want nil", *reactionUsers.Next)
	}

	if err := c.PinMessage(ctx, channel.ID, sent.ID); err != nil {
		t.Fatalf("PinMessage: %v", err)
	}
	pins, err := c.ListPinnedMessages(ctx, channel.ID)
	if err != nil {
		t.Fatalf("ListPinnedMessages: %v", err)
	}
	pinned := false
	for _, message := range pins {
		if message.ID == sent.ID {
			pinned = true
		}
	}
	if !pinned {
		t.Errorf("pinned message %d not in ListPinnedMessages", sent.ID)
	}
	if err := c.UnpinMessage(ctx, channel.ID, sent.ID); err != nil {
		t.Fatalf("UnpinMessage: %v", err)
	}
	pins, err = c.ListPinnedMessages(ctx, channel.ID)
	if err != nil {
		t.Fatalf("ListPinnedMessages after unpin: %v", err)
	}
	for _, message := range pins {
		if message.ID == sent.ID {
			t.Errorf("message %d still pinned after UnpinMessage", sent.ID)
		}
	}

	bulkOne, err := c.SendMessage(ctx, channel.ID, MessageOptions{Content: "bulk one"})
	if err != nil {
		t.Fatalf("SendMessage bulk one: %v", err)
	}
	bulkTwo, err := c.SendMessage(ctx, channel.ID, MessageOptions{Content: "bulk two"})
	if err != nil {
		t.Fatalf("SendMessage bulk two: %v", err)
	}
	deleted, err := c.BulkDeleteMessages(ctx, channel.ID, []int64{bulkOne.ID, bulkTwo.ID}, "mooted-go live test cleanup")
	if err != nil {
		t.Fatalf("BulkDeleteMessages: %v", err)
	}
	if !containsInt64(deleted, bulkOne.ID) || !containsInt64(deleted, bulkTwo.ID) {
		t.Errorf("bulk deleted IDs = %v, want %d and %d", deleted, bulkOne.ID, bulkTwo.ID)
	}
	if _, err := c.GetMessage(ctx, channel.ID, bulkOne.ID); !isNotFound(err) {
		t.Errorf("GetMessage after bulk delete = %v, want 404", err)
	}

	if err := c.DeleteMessage(ctx, channel.ID, sent.ID); err != nil {
		t.Fatalf("DeleteMessage: %v", err)
	}
	if _, err := c.GetMessage(ctx, channel.ID, sent.ID); !isNotFound(err) {
		t.Errorf("GetMessage after delete = %v, want 404", err)
	}
	if err := c.DeleteMessage(ctx, channel.ID, reply.ID); err != nil {
		t.Fatalf("DeleteMessage reply: %v", err)
	}
}

func TestLiveDirectMessages(t *testing.T) {
	c, _ := liveWriteClient(t)
	ctx := testContext(t)

	dm, err := c.SendDM(ctx, liveTestAccountUserID, MessageContent{Content: "hello from mooted-go live test dm"})
	if err != nil {
		t.Fatalf("SendDM: %v", err)
	}
	dmGone := false
	t.Cleanup(func() {
		if dmGone {
			return
		}
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := c.DeleteDM(cleanupCtx, liveTestAccountUserID, dm.ID); err != nil && !isNotFound(err) {
			t.Errorf("cleanup DeleteDM: %v", err)
		}
	})
	if dm.ID <= 0 || dm.ChannelID <= 0 || dm.Content != "hello from mooted-go live test dm" {
		t.Errorf("DM = id %d channel %d content %q", dm.ID, dm.ChannelID, dm.Content)
	}
	edited, err := c.EditDM(ctx, liveTestAccountUserID, dm.ID, EditMessageOptions{Content: Some("edited mooted-go live test dm")})
	if err != nil {
		t.Fatalf("EditDM: %v", err)
	}
	if edited.ID != dm.ID || edited.Content != "edited mooted-go live test dm" {
		t.Errorf("edited DM = id %d content %q", edited.ID, edited.Content)
	}
	if err := c.DeleteDM(ctx, liveTestAccountUserID, dm.ID); err != nil {
		t.Fatalf("DeleteDM: %v", err)
	}
	dmGone = true
}

func TestLiveMembers(t *testing.T) {
	c, communityID := liveWriteClient(t)
	ctx := testContext(t)

	me, err := c.GetCurrentBot(ctx)
	if err != nil {
		t.Fatalf("GetCurrentBot: %v", err)
	}

	page, err := c.ListMembers(ctx, communityID, &ListMembersOptions{Limit: 50})
	if err != nil {
		t.Fatalf("ListMembers: %v", err)
	}
	if len(page.Members) < 2 {
		t.Fatalf("member count = %d, want at least 2", len(page.Members))
	}
	memberIDs := map[int64]bool{}
	for _, member := range page.Members {
		memberIDs[member.ID] = true
	}
	if !memberIDs[me.ID] || !memberIDs[58] {
		t.Errorf("ListMembers IDs = %v, want bot %d and test account 58", memberIDs, me.ID)
	}

	firstPage, err := c.ListMembers(ctx, communityID, &ListMembersOptions{Limit: 1})
	if err != nil {
		t.Fatalf("ListMembers limit 1: %v", err)
	}
	if len(firstPage.Members) != 1 || firstPage.Next == nil {
		t.Fatalf("first member page = members %d next %v", len(firstPage.Members), firstPage.Next)
	}
	secondPage, err := c.ListMembers(ctx, communityID, &ListMembersOptions{Limit: 1, After: *firstPage.Next})
	if err != nil {
		t.Fatalf("ListMembers second page: %v", err)
	}
	if len(secondPage.Members) != 1 || secondPage.Members[0].ID <= firstPage.Members[0].ID {
		t.Errorf("second member page = %+v", secondPage.Members)
	}

	selected, err := c.ListMembers(ctx, communityID, &ListMembersOptions{IDs: []string{strconv.FormatInt(me.ID, 10), liveTestAccountUserID}})
	if err != nil {
		t.Fatalf("ListMembers IDs filter: %v", err)
	}
	if len(selected.Members) != 2 {
		t.Errorf("ListMembers IDs count = %d, want 2", len(selected.Members))
	}

	foundMembers, err := c.SearchMembers(ctx, communityID, "neseca98", 10)
	if err != nil {
		t.Fatalf("SearchMembers: %v", err)
	}
	foundAccount := false
	for _, member := range foundMembers {
		if member.ID == 58 {
			foundAccount = true
		}
	}
	if !foundAccount {
		t.Errorf("SearchMembers did not return test account 58 (got %d members)", len(foundMembers))
	}

	member, err := c.GetMember(ctx, communityID, liveTestAccountUserID)
	if err != nil {
		t.Fatalf("GetMember: %v", err)
	}
	if member.ID != 58 || member.Username == "" {
		t.Errorf("member = id %d username %q", member.ID, member.Username)
	}

	user, err := c.GetUser(ctx, liveTestAccountUserID)
	if err != nil {
		t.Fatalf("GetUser: %v", err)
	}
	if user.ID != 58 || user.Username == "" || bool(user.Bot) {
		t.Errorf("user = id %d username %q bot %v", user.ID, user.Username, bool(user.Bot))
	}

	presences, err := c.ListPresences(ctx, communityID, nil)
	if err != nil {
		t.Fatalf("ListPresences: %v", err)
	}
	if len(presences.Presences) < 2 {
		t.Errorf("presence count = %d, want at least 2", len(presences.Presences))
	}
	for _, presence := range presences.Presences {
		if presence.UserID <= 0 || presence.Status == "" {
			t.Errorf("presence = %+v", presence)
		}
	}

	bans, err := c.ListBans(ctx, communityID, nil)
	if err != nil {
		t.Fatalf("ListBans: %v", err)
	}
	for _, ban := range bans.Bans {
		if ban.UserID <= 0 || ban.User.ID == 0 {
			t.Errorf("ban = %+v", ban)
		}
	}
	if _, err := c.GetBan(ctx, communityID, 58); !isNotFound(err) {
		t.Errorf("GetBan for unbanned owner = %v, want 404", err)
	}
}

func TestLiveRoles(t *testing.T) {
	c, communityID := liveWriteClient(t)
	ctx := testContext(t)

	role, err := c.CreateRole(ctx, communityID, CreateRoleOptions{
		Name:        "Go Live Role",
		Color:       "#447fd8",
		Permissions: map[string]bool{"viewChannel": true, "sendMessages": true},
		Mentionable: true,
	})
	if err != nil {
		t.Fatalf("CreateRole: %v", err)
	}
	roleDeleted := false
	t.Cleanup(func() {
		if roleDeleted {
			return
		}
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := c.DeleteRole(cleanupCtx, communityID, role.ID); err != nil && !isNotFound(err) {
			t.Errorf("cleanup DeleteRole(%d): %v", role.ID, err)
		}
	})
	if role.ID <= 0 || role.Name != "Go Live Role" || role.Color != "#447fd8" || !role.Mentionable || role.Managed || role.Everyone {
		t.Errorf("role = %+v", role)
	}
	if !role.Permissions["viewChannel"] || !role.Permissions["sendMessages"] {
		t.Errorf("role permissions = %+v", role.Permissions)
	}

	edited, err := c.EditRole(ctx, communityID, role.ID, EditRoleOptions{
		Name:        Some("Go Live Role Edited"),
		Color:       Some("#ff0000"),
		Mentionable: Some(false),
		Permissions: Some(map[string]bool{"viewChannel": true}),
	})
	if err != nil {
		t.Fatalf("EditRole: %v", err)
	}
	if edited.Name != "Go Live Role Edited" || edited.Color != "#ff0000" || edited.Mentionable || !edited.Permissions["viewChannel"] || edited.Permissions["sendMessages"] {
		t.Errorf("edited role = %+v", edited)
	}

	roles, err := c.ListRoles(ctx, communityID)
	if err != nil {
		t.Fatalf("ListRoles: %v", err)
	}
	roleFound := false
	for _, item := range roles {
		if item.ID == role.ID {
			roleFound = true
			if item.Name != "Go Live Role Edited" {
				t.Errorf("listed role name = %q", item.Name)
			}
		}
	}
	if !roleFound {
		t.Errorf("role %d not in ListRoles", role.ID)
	}

	if err := c.DeleteRole(ctx, communityID, role.ID); err != nil {
		t.Fatalf("DeleteRole: %v", err)
	}
	roleDeleted = true
	roles, err = c.ListRoles(ctx, communityID)
	if err != nil {
		t.Fatalf("ListRoles after delete: %v", err)
	}
	for _, item := range roles {
		if item.ID == role.ID {
			t.Errorf("role %d still in ListRoles after delete", role.ID)
		}
	}
}

func TestLiveCommands(t *testing.T) {
	c, _ := liveWriteClient(t)
	ctx := testContext(t)

	original, err := c.ListCommands(ctx)
	if err != nil {
		t.Fatalf("ListCommands: %v", err)
	}
	restored := false
	t.Cleanup(func() {
		if restored {
			return
		}
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if _, err := c.ReplaceCommands(cleanupCtx, original); err != nil {
			t.Errorf("cleanup ReplaceCommands: %v", err)
		}
	})

	wanted := []Command{{
		Name:        "go-live-test",
		Description: "Run a mooted-go live client check",
		Options: []CommandOption{
			{Name: "text", Description: "Text to echo", Type: CommandOptionString},
			{Name: "count", Description: "How many", Type: CommandOptionInteger, MinValue: Ptr(1.0), MaxValue: Ptr(5.0)},
		},
	}}
	replaced, err := c.ReplaceCommands(ctx, wanted)
	if err != nil {
		t.Fatalf("ReplaceCommands: %v", err)
	}
	commandFound := false
	for _, command := range replaced {
		if command.Name == "go-live-test" {
			commandFound = true
			if command.Description != wanted[0].Description || len(command.Options) != 2 {
				t.Errorf("replaced command = %+v", command)
			}
		}
	}
	if !commandFound {
		t.Fatalf("replaced commands do not contain go-live-test (got %d commands)", len(replaced))
	}

	listed, err := c.ListCommands(ctx)
	if err != nil {
		t.Fatalf("ListCommands after replace: %v", err)
	}
	listedFound := false
	for _, command := range listed {
		if command.Name == "go-live-test" {
			listedFound = true
		}
	}
	if !listedFound {
		t.Errorf("ListCommands does not contain go-live-test")
	}

	back, err := c.ReplaceCommands(ctx, original)
	if err != nil {
		t.Fatalf("ReplaceCommands restore: %v", err)
	}
	restored = true
	if len(back) != len(original) {
		t.Errorf("restored command count = %d, want %d", len(back), len(original))
	}
}

func TestLiveWebhooks(t *testing.T) {
	c, communityID := liveWriteClient(t)
	ctx := testContext(t)

	channel := createLiveChannel(t, c, communityID, CreateChannelOptions{Name: "go-client-webhooks"})
	hook, err := c.CreateWebhook(ctx, channel.ID, "Go Live Hook")
	if err != nil {
		t.Fatalf("CreateWebhook: %v", err)
	}
	hookDeleted := false
	t.Cleanup(func() {
		if hookDeleted {
			return
		}
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := c.DeleteWebhook(cleanupCtx, hook.ID); err != nil && !isNotFound(err) {
			t.Errorf("cleanup DeleteWebhook(%d): %v", hook.ID, err)
		}
	})
	if hook.ID <= 0 || hook.ChannelID != channel.ID || hook.CommunityID != communityID || hook.Name != "Go Live Hook" || hook.Token == "" || hook.URL == "" {
		t.Fatalf("created webhook missing fields: id=%d channel=%d community=%d name=%q hasToken=%v hasURL=%v", hook.ID, hook.ChannelID, hook.CommunityID, hook.Name, hook.Token != "", hook.URL != "")
	}

	hooks, err := c.ListWebhooks(ctx, channel.ID)
	if err != nil {
		t.Fatalf("ListWebhooks: %v", err)
	}
	hookFound := false
	for _, item := range hooks {
		if item.ID == hook.ID {
			hookFound = true
			if item.Name != "Go Live Hook" {
				t.Errorf("listed webhook name = %q", item.Name)
			}
		}
	}
	if !hookFound {
		t.Errorf("webhook %d not in ListWebhooks", hook.ID)
	}

	editedHook, err := c.EditWebhook(ctx, hook.ID, WebhookEditOptions{Name: Some("Go Live Hook 2")})
	if err != nil {
		t.Fatalf("EditWebhook: %v", err)
	}
	if editedHook.ID != hook.ID || editedHook.Name != "Go Live Hook 2" {
		t.Errorf("edited webhook id=%d name=%q", editedHook.ID, editedHook.Name)
	}

	webhookClient, err := NewWebhook(hook.URL)
	if err != nil {
		t.Fatalf("NewWebhook: %v", err)
	}
	info, err := webhookClient.Get(ctx)
	if err != nil {
		t.Fatalf("Webhook.Get: %v", err)
	}
	if info.ID != hook.ID || info.ChannelID != channel.ID || info.Name != "Go Live Hook 2" || info.ChannelName != channel.Name {
		t.Errorf("webhook info = id %d channel %d name %q channelName %q", info.ID, info.ChannelID, info.Name, info.ChannelName)
	}

	message, err := webhookClient.Send(ctx, WebhookMessageOptions{
		Content:  "hello from a webhook",
		Username: "Go Live Hook",
		Embeds: []Embed{{
			Title:       "Webhook embed",
			Description: "Sent by the live test",
		}},
	})
	if err != nil {
		t.Fatalf("Webhook.Send: %v", err)
	}
	if message == nil || message.ID <= 0 || message.ChannelID != channel.ID || message.Content != "hello from a webhook" || len(message.Embeds) != 1 {
		t.Fatalf("webhook message missing fields: %+v", message)
	}
	if message.WebhookID != hook.ID {
		t.Errorf("webhook message webhookId = %d, want %d", message.WebhookID, hook.ID)
	}

	got, err := webhookClient.GetMessage(ctx, message.ID)
	if err != nil {
		t.Fatalf("Webhook.GetMessage: %v", err)
	}
	if got.ID != message.ID || got.Content != "hello from a webhook" {
		t.Errorf("webhook message = id %d content %q", got.ID, got.Content)
	}

	editedMessage, err := webhookClient.EditMessage(ctx, message.ID, EditMessageOptions{Content: Some("edited webhook message")})
	if err != nil {
		t.Fatalf("Webhook.EditMessage: %v", err)
	}
	if editedMessage.Content != "edited webhook message" {
		t.Errorf("edited webhook message content = %q", editedMessage.Content)
	}

	if err := webhookClient.DeleteMessage(ctx, message.ID); err != nil {
		t.Fatalf("Webhook.DeleteMessage: %v", err)
	}
	if _, err := webhookClient.GetMessage(ctx, message.ID); !isNotFound(err) {
		t.Errorf("Webhook.GetMessage after delete = %v, want 404", err)
	}

	if err := c.DeleteWebhook(ctx, hook.ID); err != nil {
		t.Fatalf("DeleteWebhook: %v", err)
	}
	hookDeleted = true
	hooks, err = c.ListWebhooks(ctx, channel.ID)
	if err != nil {
		t.Fatalf("ListWebhooks after delete: %v", err)
	}
	for _, item := range hooks {
		if item.ID == hook.ID {
			t.Errorf("webhook %d still in ListWebhooks after delete", hook.ID)
		}
	}
	if _, err := webhookClient.Get(ctx); !isNotFound(err) {
		t.Errorf("Webhook.Get after delete = %v, want 404", err)
	}
}

func TestLiveGatewayEvents(t *testing.T) {
	c, communityID := liveWriteClient(t)
	ctx := testContext(t)

	gw := c.Gateway()
	info, err := gw.Info(ctx)
	if err != nil {
		t.Fatalf("Gateway.Info: %v", err)
	}
	poll := func(after int64) *EventBatch {
		t.Helper()
		batch, err := gw.Poll(ctx, after)
		if err != nil {
			t.Fatalf("Gateway.Poll: %v", err)
		}
		if batch.Cursor <= after {
			t.Errorf("gateway cursor = %d, want greater than %d", batch.Cursor, after)
		}
		return batch
	}

	channel := createLiveChannel(t, c, communityID, CreateChannelOptions{Name: "go-client-gateway"})
	originalContent := "gateway live event check"
	sent, err := c.SendMessage(ctx, channel.ID, MessageOptions{Content: originalContent})
	if err != nil {
		t.Fatalf("SendMessage: %v", err)
	}
	createBatch := poll(info.Cursor)
	if len(createBatch.Events) == 0 {
		t.Fatalf("Gateway.Poll returned no events after channel and message creation")
	}
	foundMessage := false
	for _, event := range createBatch.Events {
		if event.Type != EventMessageCreate {
			continue
		}
		var msg Message
		if err := event.Decode(&msg); err != nil {
			t.Fatalf("decode MESSAGE_CREATE event %d: %v", event.ID, err)
		}
		if msg.ID != sent.ID {
			continue
		}
		foundMessage = true
		if msg.ChannelID != channel.ID || msg.Content != originalContent {
			t.Errorf("gateway message = channel %d content %q", msg.ChannelID, msg.Content)
		}
	}
	if !foundMessage {
		t.Errorf("MESSAGE_CREATE for message %d not in %d polled events", sent.ID, len(createBatch.Events))
	}

	editedContent := "gateway live event check edited"
	if _, err := c.EditMessage(ctx, channel.ID, sent.ID, EditMessageOptions{Content: Some(editedContent)}); err != nil {
		t.Fatalf("EditMessage: %v", err)
	}
	updateBatch := poll(createBatch.Cursor)
	foundUpdate := false
	for _, event := range updateBatch.Events {
		if event.Type != EventMessageUpdate {
			continue
		}
		var msg MessageUpdateEvent
		if err := event.Decode(&msg); err != nil {
			t.Fatalf("decode MESSAGE_UPDATE event %d: %v", event.ID, err)
		}
		if msg.ID != sent.ID {
			continue
		}
		foundUpdate = true
		if msg.ChannelID != channel.ID || msg.Content != editedContent || msg.PreviousContent != originalContent {
			t.Errorf("updated gateway message = channel %d content %q previous %q", msg.ChannelID, msg.Content, msg.PreviousContent)
		}
	}
	if !foundUpdate {
		t.Errorf("MESSAGE_UPDATE for message %d not in %d polled events", sent.ID, len(updateBatch.Events))
	}

	if err := c.DeleteMessage(ctx, channel.ID, sent.ID); err != nil {
		t.Fatalf("DeleteMessage: %v", err)
	}
	deleteBatch := poll(updateBatch.Cursor)
	foundDelete := false
	var deleteEvent MessageDeleteEvent
	for _, event := range deleteBatch.Events {
		if event.Type != EventMessageDelete {
			continue
		}
		var msg MessageDeleteEvent
		if err := event.Decode(&msg); err != nil {
			t.Fatalf("decode MESSAGE_DELETE event %d: %v", event.ID, err)
		}
		if msg.ID != sent.ID && msg.MessageID != sent.ID {
			continue
		}
		foundDelete = true
		deleteEvent = msg
	}
	if !foundDelete {
		t.Errorf("MESSAGE_DELETE for message %d not in %d polled events", sent.ID, len(deleteBatch.Events))
	} else {
		if deleteEvent.MessageID != sent.ID || deleteEvent.ID != sent.ID || deleteEvent.ChannelID != channel.ID || deleteEvent.CommunityID != communityID {
			t.Errorf("MESSAGE_DELETE ids = %+v", deleteEvent)
		}
		if deleteEvent.Author.ID <= 0 || deleteEvent.AuthorID != deleteEvent.Author.ID || deleteEvent.Author.Name() == "" {
			t.Errorf("MESSAGE_DELETE author = %+v (authorId %d)", deleteEvent.Author, deleteEvent.AuthorID)
		}
		if deleteEvent.Content != editedContent || deleteEvent.CreatedAt == "" {
			t.Errorf("MESSAGE_DELETE fields = %+v", deleteEvent)
		}
	}
}
