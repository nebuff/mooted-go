package mooted

import (
	"context"
	"strconv"
	"testing"
	"time"
)

const liveTestPNG = "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAusB9Y9Z1X0AAAAASUVORK5CYII="

func TestLiveInvites(t *testing.T) {
	c, communityID := liveWriteClient(t)
	ctx := testContext(t)

	channels, err := c.ListChannels(ctx, communityID)
	if err != nil {
		t.Fatalf("ListChannels: %v", err)
	}
	var textChannelID int64
	for _, channel := range channels {
		if channel.Kind == ChannelKindText && !channel.Private {
			textChannelID = channel.ID
			break
		}
	}
	if textChannelID == 0 {
		t.Fatal("test community has no public text channel")
	}

	invite, err := c.CreateInvite(ctx, communityID, CreateInviteOptions{
		ChannelID: textChannelID,
		MaxUses:   3,
		ExpiresIn: Ptr(3600),
	})
	if err != nil {
		t.Fatalf("CreateInvite: %v", err)
	}
	inviteDeleted := false
	t.Cleanup(func() {
		if inviteDeleted {
			return
		}
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := c.DeleteInvite(cleanupCtx, communityID, invite.Code); err != nil && !isNotFound(err) {
			t.Errorf("cleanup DeleteInvite: %v", err)
		}
	})
	if invite.Code == "" || invite.CommunityID != communityID || invite.ChannelID != textChannelID || invite.MaxUses != 3 || invite.ExpiresAt == "" {
		t.Errorf("invite fields: code=%v community=%d channel=%d maxUses=%d expiresAt=%q", invite.Code != "", invite.CommunityID, invite.ChannelID, invite.MaxUses, invite.ExpiresAt)
	}

	forever, err := c.CreateInvite(ctx, communityID, CreateInviteOptions{
		ChannelID: textChannelID,
		ExpiresIn: Ptr(0),
	})
	if err != nil {
		t.Fatalf("CreateInvite never-expiring: %v", err)
	}
	foreverDeleted := false
	t.Cleanup(func() {
		if foreverDeleted {
			return
		}
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := c.DeleteInvite(cleanupCtx, communityID, forever.Code); err != nil && !isNotFound(err) {
			t.Errorf("cleanup DeleteInvite forever: %v", err)
		}
	})
	if forever.Code == "" || forever.ExpiresAt != "" {
		t.Errorf("never-expiring invite: code=%v expiresAt=%q, want non-empty code and empty expiresAt", forever.Code != "", forever.ExpiresAt)
	}

	invites, err := c.ListInvites(ctx, communityID)
	if err != nil {
		t.Fatalf("ListInvites: %v", err)
	}
	found := false
	foundForever := false
	for _, item := range invites {
		if item.Code == invite.Code {
			found = true
			if item.ChannelID != textChannelID || item.CreatorID <= 0 || item.MaxUses != 3 || item.Uses != 0 || item.CreatedAt == "" || item.ExpiresAt == "" {
				t.Errorf("listed invite fields: channel=%d creator=%d maxUses=%d uses=%d hasCreatedAt=%v hasExpiresAt=%v", item.ChannelID, item.CreatorID, item.MaxUses, item.Uses, item.CreatedAt != "", item.ExpiresAt != "")
			}
		}
		if item.Code == forever.Code {
			foundForever = true
			if item.ExpiresAt != "" {
				t.Errorf("listed never-expiring invite expiresAt = %q, want empty", item.ExpiresAt)
			}
		}
	}
	if !found || !foundForever {
		t.Errorf("created invites missing from ListInvites: temporary=%v forever=%v", found, foundForever)
	}

	if err := c.DeleteInvite(ctx, communityID, invite.Code); err != nil {
		t.Fatalf("DeleteInvite: %v", err)
	}
	inviteDeleted = true
	if err := c.DeleteInvite(ctx, communityID, forever.Code); err != nil {
		t.Fatalf("DeleteInvite forever: %v", err)
	}
	foreverDeleted = true
	if err := c.DeleteInvite(ctx, communityID, invite.Code); !isNotFound(err) {
		t.Errorf("DeleteInvite after delete = %v, want 404", err)
	}

	invites, err = c.ListInvites(ctx, communityID)
	if err != nil {
		t.Fatalf("ListInvites after delete: %v", err)
	}
	for _, item := range invites {
		if item.Code == invite.Code || item.Code == forever.Code {
			t.Errorf("deleted invite still in ListInvites")
		}
	}
}

func TestLiveAuditLog(t *testing.T) {
	c, communityID := liveWriteClient(t)
	ctx := testContext(t)

	channel := createLiveChannel(t, c, communityID, CreateChannelOptions{Name: "go-client-audit"})
	if err := c.DeleteChannel(ctx, channel.ID); err != nil {
		t.Fatalf("DeleteChannel: %v", err)
	}
	channel.deleted = true

	entries, err := c.ListAuditLog(ctx, communityID, &BeforeOptions{Limit: 5})
	if err != nil {
		t.Fatalf("ListAuditLog: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("ListAuditLog returned no entries")
	}
	target := strconv.FormatInt(channel.ID, 10)
	foundCreate := false
	foundDelete := false
	for _, entry := range entries {
		if entry.ID <= 0 || entry.ActorID <= 0 || entry.Action == "" || entry.CreatedAt == "" {
			t.Errorf("audit entry missing fields: %+v", entry)
		}
		if entry.Action == "CHANNEL_CREATE" && entry.Target == target {
			foundCreate = true
		}
		if entry.Action == "CHANNEL_DELETE" && entry.Target == target {
			foundDelete = true
		}
	}
	if !foundCreate || !foundDelete {
		t.Errorf("audit log missing channel create/delete entries: create=%v delete=%v", foundCreate, foundDelete)
	}

	firstPage, err := c.ListAuditLog(ctx, communityID, &BeforeOptions{Limit: 1})
	if err != nil {
		t.Fatalf("ListAuditLog first page: %v", err)
	}
	if len(firstPage) != 1 {
		t.Fatalf("audit log first page = %d entries, want 1", len(firstPage))
	}
	older, err := c.ListAuditLog(ctx, communityID, &BeforeOptions{Limit: 1, Before: firstPage[0].ID})
	if err != nil {
		t.Fatalf("ListAuditLog older page: %v", err)
	}
	if len(older) != 1 || older[0].ID >= firstPage[0].ID {
		t.Errorf("audit log older page = %+v, want 1 entry with ID below %d", older, firstPage[0].ID)
	}
}

func TestLiveEmojisAndStickers(t *testing.T) {
	c, communityID := liveWriteClient(t)
	ctx := testContext(t)

	name := "go_live_" + strconv.FormatInt(time.Now().UnixNano()%100000, 10)
	emoji, err := c.AddEmoji(ctx, communityID, AddEmojiOptions{Name: name, Image: liveTestPNG})
	if err != nil {
		t.Fatalf("AddEmoji: %v", err)
	}
	emojiDeleted := false
	t.Cleanup(func() {
		if emojiDeleted {
			return
		}
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := c.DeleteEmoji(cleanupCtx, communityID, emoji.ID); err != nil && !isNotFound(err) {
			t.Errorf("cleanup DeleteEmoji(%d): %v", emoji.ID, err)
		}
	})
	if emoji.ID <= 0 || emoji.Name != name || emoji.ImageURL == "" || emoji.CreatorID <= 0 || emoji.CreatedAt == "" || emoji.Mention == "" {
		t.Errorf("added emoji missing fields: id=%d name=%q hasImage=%v creator=%d hasCreatedAt=%v hasMention=%v", emoji.ID, emoji.Name, emoji.ImageURL != "", emoji.CreatorID, emoji.CreatedAt != "", emoji.Mention != "")
	}

	renamedName := name + "_2"
	renamed, err := c.RenameEmoji(ctx, communityID, emoji.ID, renamedName)
	if err != nil {
		t.Fatalf("RenameEmoji: %v", err)
	}
	if renamed.ID != emoji.ID || renamed.Name != renamedName || renamed.ImageURL != emoji.ImageURL || renamed.Mention == "" {
		t.Errorf("renamed emoji fields differ")
	}

	emojis, err := c.ListEmojis(ctx, communityID)
	if err != nil {
		t.Fatalf("ListEmojis: %v", err)
	}
	found := false
	for _, item := range emojis {
		if item.ID == emoji.ID {
			found = true
			if item.Name != renamedName || item.ImageURL != emoji.ImageURL || item.CreatorID != emoji.CreatorID {
				t.Errorf("listed emoji = %+v", item)
			}
		}
	}
	if !found {
		t.Errorf("emoji %d not in ListEmojis", emoji.ID)
	}

	if err := c.DeleteEmoji(ctx, communityID, emoji.ID); err != nil {
		t.Fatalf("DeleteEmoji: %v", err)
	}
	emojiDeleted = true
	emojis, err = c.ListEmojis(ctx, communityID)
	if err != nil {
		t.Fatalf("ListEmojis after delete: %v", err)
	}
	for _, item := range emojis {
		if item.ID == emoji.ID {
			t.Errorf("emoji %d still in ListEmojis after delete", emoji.ID)
		}
	}

	stickers, err := c.ListStickers(ctx, communityID)
	if err != nil {
		t.Fatalf("ListStickers: %v", err)
	}
	for _, sticker := range stickers {
		if sticker.ID <= 0 || sticker.Name == "" || sticker.ImageURL == "" || sticker.CreatorID <= 0 || sticker.CreatedAt == "" {
			t.Errorf("sticker missing fields: %+v", sticker)
		}
	}
}

func TestLiveForums(t *testing.T) {
	c, communityID := liveWriteClient(t)
	ctx := testContext(t)

	forum := createLiveChannel(t, c, communityID, CreateChannelOptions{Name: "go-client-forum", Kind: ChannelKindForum})
	if forum.Kind != ChannelKindForum {
		t.Fatalf("forum kind = %q, want %q", forum.Kind, ChannelKindForum)
	}

	post, err := c.CreateForumPost(ctx, forum.ID, CreateForumPostOptions{
		Title:   "Go live forum post",
		Content: "Created by the mooted-go live test.",
	})
	if err != nil {
		t.Fatalf("CreateForumPost: %v", err)
	}
	postDeleted := false
	t.Cleanup(func() {
		if postDeleted {
			return
		}
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := c.DeleteForumPost(cleanupCtx, forum.ID, post.ID); err != nil && !isNotFound(err) && !isForbidden(err) {
			t.Errorf("cleanup DeleteForumPost(%d): %v", post.ID, err)
		}
	})
	if post.ID <= 0 || post.ChannelID != forum.ID || post.CommunityID != communityID || post.Title != "Go live forum post" || post.Content != "Created by the mooted-go live test." || post.Pinned || post.Locked || post.ReplyCount != 0 || post.Author.ID <= 0 || post.CreatedAt == "" || post.LastActivityAt == "" {
		t.Errorf("created post = %+v", post)
	}

	firstReply, err := c.ReplyToForumPost(ctx, forum.ID, post.ID, ForumReplyOptions{Content: "First live forum reply"})
	if err != nil {
		t.Fatalf("ReplyToForumPost first: %v", err)
	}
	firstReplyDeleted := false
	t.Cleanup(func() {
		if firstReplyDeleted {
			return
		}
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := c.DeleteForumReply(cleanupCtx, forum.ID, post.ID, firstReply.ID); err != nil && !isNotFound(err) && !isForbidden(err) {
			t.Errorf("cleanup DeleteForumReply(%d): %v", firstReply.ID, err)
		}
	})
	if firstReply.ID <= 0 || firstReply.PostID != post.ID || firstReply.Content != "First live forum reply" || firstReply.ReplyToID != nil || firstReply.Author.ID <= 0 || firstReply.CreatedAt == "" {
		t.Errorf("first reply = %+v", firstReply)
	}

	secondReply, err := c.ReplyToForumPost(ctx, forum.ID, post.ID, ForumReplyOptions{
		Content:   "Second live forum reply",
		ReplyToID: Ptr(firstReply.ID),
	})
	if err != nil {
		t.Fatalf("ReplyToForumPost second: %v", err)
	}
	secondReplyDeleted := false
	t.Cleanup(func() {
		if secondReplyDeleted {
			return
		}
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := c.DeleteForumReply(cleanupCtx, forum.ID, post.ID, secondReply.ID); err != nil && !isNotFound(err) && !isForbidden(err) {
			t.Errorf("cleanup DeleteForumReply(%d): %v", secondReply.ID, err)
		}
	})
	if secondReply.ID <= 0 || secondReply.PostID != post.ID || secondReply.ReplyToID == nil || *secondReply.ReplyToID != firstReply.ID {
		t.Errorf("second reply = %+v", secondReply)
	}

	secondPost, err := c.CreateForumPost(ctx, forum.ID, CreateForumPostOptions{
		Title:   "Second live forum post",
		Content: "Second live post body.",
	})
	if err != nil {
		t.Fatalf("CreateForumPost second: %v", err)
	}
	secondPostDeleted := false
	t.Cleanup(func() {
		if secondPostDeleted {
			return
		}
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := c.DeleteForumPost(cleanupCtx, forum.ID, secondPost.ID); err != nil && !isNotFound(err) && !isForbidden(err) {
			t.Errorf("cleanup DeleteForumPost(%d): %v", secondPost.ID, err)
		}
	})

	full, err := c.GetForumPost(ctx, forum.ID, post.ID, &BeforeOptions{Limit: 10})
	if err != nil {
		t.Fatalf("GetForumPost: %v", err)
	}
	if full.ID != post.ID || len(full.Replies) != 2 {
		t.Fatalf("post replies = %d, want 2", len(full.Replies))
	}
	replyIDs := map[int64]bool{}
	for _, reply := range full.Replies {
		replyIDs[reply.ID] = true
		if reply.ID == secondReply.ID && (reply.ReplyToID == nil || *reply.ReplyToID != firstReply.ID) {
			t.Errorf("second reply replyToId = %v, want %d", reply.ReplyToID, firstReply.ID)
		}
	}
	if !replyIDs[firstReply.ID] || !replyIDs[secondReply.ID] {
		t.Errorf("replies missing from GetForumPost: first=%v second=%v", replyIDs[firstReply.ID], replyIDs[secondReply.ID])
	}

	pageOne, err := c.GetForumPost(ctx, forum.ID, post.ID, &BeforeOptions{Limit: 1})
	if err != nil {
		t.Fatalf("GetForumPost page one: %v", err)
	}
	if len(pageOne.Replies) != 1 {
		t.Fatalf("page one replies = %d, want 1", len(pageOne.Replies))
	}
	pageTwo, err := c.GetForumPost(ctx, forum.ID, post.ID, &BeforeOptions{Limit: 1, Before: pageOne.Replies[0].ID})
	if err != nil {
		t.Fatalf("GetForumPost page two: %v", err)
	}
	if len(pageTwo.Replies) != 1 || pageTwo.Replies[0].ID >= pageOne.Replies[0].ID {
		t.Errorf("page two replies = %+v, want 1 reply older than %d", pageTwo.Replies, pageOne.Replies[0].ID)
	}

	posts, err := c.ListForumPosts(ctx, forum.ID, &BeforeOptions{Limit: 10})
	if err != nil {
		t.Fatalf("ListForumPosts: %v", err)
	}
	foundPost := false
	foundSecondPost := false
	for _, item := range posts {
		if item.ID == post.ID {
			foundPost = true
		}
		if item.ID == secondPost.ID {
			foundSecondPost = true
		}
	}
	if !foundPost || !foundSecondPost {
		t.Errorf("ListForumPosts missing posts: first=%v second=%v", foundPost, foundSecondPost)
	}

	edited, err := c.EditForumPost(ctx, forum.ID, post.ID, EditForumPostOptions{
		Title:   Some("Go live forum post edited"),
		Content: Some("Edited live post body."),
		Tags:    Some([]string{}),
		Pinned:  Some(true),
		Locked:  Some(true),
	})
	if err != nil {
		t.Fatalf("EditForumPost: %v", err)
	}
	if edited.Title != "Go live forum post edited" || edited.Content != "Edited live post body." || !edited.Pinned || !edited.Locked || len(edited.Tags) != 0 {
		t.Errorf("edited post = %+v", edited)
	}

	if err := c.DeleteForumReply(ctx, forum.ID, post.ID, secondReply.ID); err != nil {
		t.Fatalf("DeleteForumReply second: %v", err)
	}
	secondReplyDeleted = true
	if err := c.DeleteForumReply(ctx, forum.ID, post.ID, firstReply.ID); err != nil {
		t.Fatalf("DeleteForumReply first: %v", err)
	}
	firstReplyDeleted = true

	afterReplies, err := c.GetForumPost(ctx, forum.ID, post.ID, &BeforeOptions{Limit: 10})
	if err != nil {
		t.Fatalf("GetForumPost after reply delete: %v", err)
	}
	if len(afterReplies.Replies) != 0 {
		t.Errorf("replies after delete = %d, want 0", len(afterReplies.Replies))
	}

	if err := c.DeleteForumPost(ctx, forum.ID, post.ID); err != nil {
		t.Fatalf("DeleteForumPost: %v", err)
	}
	postDeleted = true
	if _, err := c.GetForumPost(ctx, forum.ID, post.ID, nil); !isNotFound(err) && !isForbidden(err) {
		t.Errorf("GetForumPost after delete = %v, want 403 or 404", err)
	}
	if err := c.DeleteForumPost(ctx, forum.ID, secondPost.ID); err != nil {
		t.Fatalf("DeleteForumPost second: %v", err)
	}
	secondPostDeleted = true

	posts, err = c.ListForumPosts(ctx, forum.ID, nil)
	if err != nil {
		t.Fatalf("ListForumPosts after delete: %v", err)
	}
	for _, item := range posts {
		if item.ID == post.ID || item.ID == secondPost.ID {
			t.Errorf("deleted post %d still in ListForumPosts", item.ID)
		}
	}
}

func TestLivePolls(t *testing.T) {
	c, communityID := liveWriteClient(t)
	ctx := testContext(t)

	channel := createLiveChannel(t, c, communityID, CreateChannelOptions{Name: "go-client-polls"})
	poll, err := c.CreatePoll(ctx, channel.ID, CreatePollOptions{
		Question:      "Which map next for the live test?",
		Answers:       []PollAnswer{{Text: "Harbour", Emoji: "⚓"}, {Text: "Canyon"}},
		DurationHours: 24,
	})
	if err != nil {
		t.Fatalf("CreatePoll: %v", err)
	}
	messageDeleted := false
	t.Cleanup(func() {
		if messageDeleted {
			return
		}
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := c.DeleteMessage(cleanupCtx, channel.ID, poll.MessageID); err != nil && !isNotFound(err) && !isForbidden(err) {
			t.Errorf("cleanup DeleteMessage poll: %v", err)
		}
	})
	if poll.MessageID <= 0 || poll.ChannelID != channel.ID || poll.Question != "Which map next for the live test?" || poll.AllowMultiple || poll.Anonymous || poll.TotalVoters != 0 || poll.ExpiresAt == "" || poll.Ended {
		t.Errorf("created poll = %+v", poll)
	}
	if len(poll.Answers) != 2 {
		t.Fatalf("poll answers = %d, want 2", len(poll.Answers))
	}
	if poll.Answers[0].ID != 0 || poll.Answers[0].Text != "Harbour" || poll.Answers[0].Emoji != "⚓" || poll.Answers[0].Votes != 0 || len(poll.Answers[0].VoterIDs) != 0 {
		t.Errorf("poll answer 0 = %+v", poll.Answers[0])
	}
	if poll.Answers[1].ID != 1 || poll.Answers[1].Text != "Canyon" || poll.Answers[1].Emoji != "" {
		t.Errorf("poll answer 1 = %+v", poll.Answers[1])
	}

	got, err := c.GetPoll(ctx, channel.ID, poll.MessageID)
	if err != nil {
		t.Fatalf("GetPoll: %v", err)
	}
	if got.MessageID != poll.MessageID || got.ChannelID != channel.ID || got.Question != poll.Question || len(got.Answers) != 2 || got.Ended {
		t.Errorf("got poll = %+v", got)
	}

	ended, err := c.EndPoll(ctx, channel.ID, poll.MessageID)
	if err != nil {
		t.Fatalf("EndPoll: %v", err)
	}
	if !ended.Ended || ended.MessageID != poll.MessageID || len(ended.Answers) != 2 {
		t.Errorf("ended poll = %+v", ended)
	}

	if err := c.DeleteMessage(ctx, channel.ID, poll.MessageID); err != nil {
		t.Fatalf("DeleteMessage poll: %v", err)
	}
	messageDeleted = true
	if _, err := c.GetPoll(ctx, channel.ID, poll.MessageID); !isNotFound(err) && !isForbidden(err) {
		t.Errorf("GetPoll after message delete = %v, want 403 or 404", err)
	}
}

func TestLiveCommunityEvents(t *testing.T) {
	c, communityID := liveWriteClient(t)
	ctx := testContext(t)

	channels, err := c.ListChannels(ctx, communityID)
	if err != nil {
		t.Fatalf("ListChannels: %v", err)
	}
	var voiceChannelID int64
	for _, channel := range channels {
		if channel.Kind == ChannelKindVoice {
			voiceChannelID = channel.ID
			break
		}
	}
	if voiceChannelID == 0 {
		voice := createLiveChannel(t, c, communityID, CreateChannelOptions{Name: "go-client-events-voice", Kind: ChannelKindVoice})
		voiceChannelID = voice.ID
	}

	start := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Second).Format("2006-01-02T15:04:05.000Z")
	end := time.Now().UTC().Add(50 * time.Hour).Truncate(time.Second).Format("2006-01-02T15:04:05.000Z")

	external, err := c.CreateCommunityEvent(ctx, communityID, CreateCommunityEventOptions{
		Name:           "Go Live External Event",
		Description:    "Live test external event",
		LocationType:   CommunityEventLocationExternal,
		Location:       "https://example.com/go-live-event",
		ScheduledStart: start,
	})
	if err != nil {
		t.Fatalf("CreateCommunityEvent external: %v", err)
	}
	externalDeleted := false
	t.Cleanup(func() {
		if externalDeleted {
			return
		}
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := c.DeleteCommunityEvent(cleanupCtx, communityID, external.ID); err != nil && !isNotFound(err) {
			t.Errorf("cleanup DeleteCommunityEvent(%d): %v", external.ID, err)
		}
	})
	if external.ID <= 0 || external.CommunityID != communityID || external.Name != "Go Live External Event" || external.Description != "Live test external event" || external.LocationType != CommunityEventLocationExternal || external.ChannelID != nil || external.Location != "https://example.com/go-live-event" || external.ScheduledStart != start || external.ScheduledEnd != nil || external.Frequency != CommunityEventFrequencyNone || external.Status != CommunityEventStatusScheduled || external.CreatorID <= 0 || external.CreatedAt == "" || external.UpdatedAt == "" {
		t.Errorf("external event = %+v", external)
	}

	voice, err := c.CreateCommunityEvent(ctx, communityID, CreateCommunityEventOptions{
		Name:           "Go Live Voice Event",
		ChannelID:      Ptr(voiceChannelID),
		ScheduledStart: start,
		ScheduledEnd:   Ptr(end),
		Frequency:      CommunityEventFrequencyWeekly,
	})
	if err != nil {
		t.Fatalf("CreateCommunityEvent voice: %v", err)
	}
	voiceDeleted := false
	t.Cleanup(func() {
		if voiceDeleted {
			return
		}
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := c.DeleteCommunityEvent(cleanupCtx, communityID, voice.ID); err != nil && !isNotFound(err) {
			t.Errorf("cleanup DeleteCommunityEvent(%d): %v", voice.ID, err)
		}
	})
	if voice.ID <= 0 || voice.LocationType != CommunityEventLocationVoice || voice.ChannelID == nil || *voice.ChannelID != voiceChannelID || voice.ScheduledEnd == nil || *voice.ScheduledEnd != end || voice.Frequency != CommunityEventFrequencyWeekly || voice.Status != CommunityEventStatusScheduled {
		t.Errorf("voice event = %+v", voice)
	}

	got, err := c.GetCommunityEvent(ctx, communityID, voice.ID)
	if err != nil {
		t.Fatalf("GetCommunityEvent: %v", err)
	}
	if got.ID != voice.ID || got.Name != "Go Live Voice Event" || got.ChannelID == nil || *got.ChannelID != voiceChannelID {
		t.Errorf("got event = %+v", got)
	}

	events, err := c.ListCommunityEvents(ctx, communityID)
	if err != nil {
		t.Fatalf("ListCommunityEvents: %v", err)
	}
	foundExternal := false
	foundVoice := false
	for _, event := range events {
		if event.ID == external.ID {
			foundExternal = true
		}
		if event.ID == voice.ID {
			foundVoice = true
		}
	}
	if !foundExternal || !foundVoice {
		t.Errorf("ListCommunityEvents missing events: external=%v voice=%v", foundExternal, foundVoice)
	}

	edited, err := c.EditCommunityEvent(ctx, communityID, external.ID, EditCommunityEventOptions{
		Name:         Some("Go Live External Event Edited"),
		Description:  Some("Edited external event."),
		Status:       Some(CommunityEventStatusActive),
		ScheduledEnd: Null[string](),
	})
	if err != nil {
		t.Fatalf("EditCommunityEvent: %v", err)
	}
	if edited.Name != "Go Live External Event Edited" || edited.Description != "Edited external event." || edited.Status != CommunityEventStatusActive || edited.Location != "https://example.com/go-live-event" || edited.LocationType != CommunityEventLocationExternal || edited.ChannelID != nil || edited.ScheduledEnd != nil {
		t.Errorf("edited event = %+v", edited)
	}

	if err := c.DeleteCommunityEvent(ctx, communityID, external.ID); err != nil {
		t.Fatalf("DeleteCommunityEvent external: %v", err)
	}
	externalDeleted = true
	if err := c.DeleteCommunityEvent(ctx, communityID, voice.ID); err != nil {
		t.Fatalf("DeleteCommunityEvent voice: %v", err)
	}
	voiceDeleted = true
	if _, err := c.GetCommunityEvent(ctx, communityID, external.ID); !isNotFound(err) {
		t.Errorf("GetCommunityEvent after delete = %v, want 404", err)
	}
	events, err = c.ListCommunityEvents(ctx, communityID)
	if err != nil {
		t.Fatalf("ListCommunityEvents after delete: %v", err)
	}
	for _, event := range events {
		if event.ID == external.ID || event.ID == voice.ID {
			t.Errorf("deleted event %d still in ListCommunityEvents", event.ID)
		}
	}
}

func TestLiveVoice(t *testing.T) {
	c, communityID := liveWriteClient(t)
	ctx := testContext(t)

	channels, err := c.ListChannels(ctx, communityID)
	if err != nil {
		t.Fatalf("ListChannels: %v", err)
	}
	var voiceChannelID int64
	for _, channel := range channels {
		if channel.Kind == ChannelKindVoice {
			voiceChannelID = channel.ID
			break
		}
	}
	if voiceChannelID == 0 {
		t.Fatal("test community has no voice channel")
	}

	states, err := c.ListVoiceStates(ctx, communityID)
	if err != nil {
		t.Fatalf("ListVoiceStates: %v", err)
	}
	accountInVoice := false
	for _, state := range states {
		if state.UserID <= 0 || state.ChannelID <= 0 {
			t.Errorf("voice state = %+v", state)
		}
		if state.UserID == 58 {
			accountInVoice = true
		}
	}
	if accountInVoice {
		return
	}

	if err := c.MoveVoiceMember(ctx, communityID, 58, voiceChannelID); !isNotFound(err) && !isForbidden(err) {
		t.Errorf("MoveVoiceMember for absent member = %v, want 403 or 404", err)
	}
	if err := c.DisconnectVoiceMember(ctx, communityID, 58); !isNotFound(err) && !isForbidden(err) {
		t.Errorf("DisconnectVoiceMember for absent member = %v, want 403 or 404", err)
	}
}
