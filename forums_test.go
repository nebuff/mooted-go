package mooted

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

const forumAuthorJSON = `{"id":321,"publicId":"104857600321","username":"orbit#0001","displayName":"Orbit","avatarUrl":"https://mooted.app/community-uploads/orbit.png","bot":1}`

const forumPostJSON = `{
	"id": 55,
	"channelId": 103,
	"communityId": 42,
	"title": "Sound stops after a call",
	"content": "Steps to reproduce…",
	"attachments": [],
	"tags": ["Bug"],
	"pinned": false,
	"locked": false,
	"replyCount": 1,
	"createdAt": "2026-12-27 12:00:00",
	"lastActivityAt": "2026-12-27 12:05:00",
	"author": ` + forumAuthorJSON + `
}`

const forumReplyJSON = `{
	"id": 61,
	"postId": 55,
	"content": "Thanks, we are looking into it.",
	"attachments": [],
	"replyToId": null,
	"pinned": false,
	"createdAt": "2026-12-27 12:05:00",
	"author": ` + forumAuthorJSON + `
}`

func TestForumPostEndpoints(t *testing.T) {
	postWithReplies := strings.TrimSuffix(forumPostJSON, "}") + `,"replies":[` + forumReplyJSON + `]}`
	const editedPostJSON = `{
		"id": 55,
		"channelId": 103,
		"communityId": 42,
		"title": "Edited title",
		"content": "Edited content",
		"attachments": [],
		"tags": [],
		"pinned": true,
		"locked": true,
		"replyCount": 1,
		"createdAt": "2026-12-27 12:00:00",
		"lastActivityAt": "2026-12-27 12:05:00",
		"author": ` + forumAuthorJSON + `
	}`
	const replyWithParentJSON = `{
		"id": 61,
		"postId": 55,
		"content": "Thanks, we are looking into it.",
		"attachments": [],
		"replyToId": 60,
		"pinned": false,
		"createdAt": "2026-12-27 12:05:00",
		"author": ` + forumAuthorJSON + `
	}`

	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		switch req.Method + " " + req.Path {
		case "GET /channels/103/posts":
			writeJSON(w, http.StatusOK, `{"posts":[`+forumPostJSON+`]}`)
		case "POST /channels/103/posts":
			writeJSON(w, http.StatusCreated, forumPostJSON)
		case "GET /channels/103/posts/55":
			writeJSON(w, http.StatusOK, postWithReplies)
		case "PATCH /channels/103/posts/55":
			writeJSON(w, http.StatusOK, editedPostJSON)
		case "POST /channels/103/posts/55/replies":
			writeJSON(w, http.StatusCreated, replyWithParentJSON)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	})
	ctx := context.Background()

	posts, err := c.ListForumPosts(ctx, 103, &BeforeOptions{Limit: 25, Before: 100})
	if err != nil {
		t.Fatalf("ListForumPosts: %v", err)
	}
	if len(posts) != 1 {
		t.Fatalf("posts = %d, want 1", len(posts))
	}
	post := posts[0]
	if post.ID != 55 || post.ChannelID != 103 || post.CommunityID != 42 || post.Title != "Sound stops after a call" || post.Content != "Steps to reproduce…" {
		t.Errorf("post = %+v", post)
	}
	if post.Attachments == nil || len(post.Attachments) != 0 || len(post.Tags) != 1 || post.Tags[0] != "Bug" || post.Pinned || post.Locked || post.ReplyCount != 1 {
		t.Errorf("post extras = %+v", post)
	}
	if post.CreatedAt != "2026-12-27 12:00:00" || post.LastActivityAt != "2026-12-27 12:05:00" || post.Author.ID != 321 || !bool(post.Author.Bot) {
		t.Errorf("post metadata = %+v", post)
	}

	created, err := c.CreateForumPost(ctx, 103, CreateForumPostOptions{
		Title:   "Sound stops after a call",
		Content: "Steps to reproduce…",
		Tags:    []string{"Bug"},
	})
	if err != nil {
		t.Fatalf("CreateForumPost: %v", err)
	}
	if created.ID != 55 || created.Title != "Sound stops after a call" || created.Content != "Steps to reproduce…" || len(created.Tags) != 1 {
		t.Errorf("created post = %+v", created)
	}

	full, err := c.GetForumPost(ctx, 103, 55, &BeforeOptions{Limit: 50})
	if err != nil {
		t.Fatalf("GetForumPost: %v", err)
	}
	if full.ID != 55 || len(full.Replies) != 1 {
		t.Fatalf("full post = %+v", full)
	}
	reply := full.Replies[0]
	if reply.ID != 61 || reply.PostID != 55 || reply.Content != "Thanks, we are looking into it." || reply.ReplyToID != nil || reply.Pinned || reply.CreatedAt != "2026-12-27 12:05:00" || reply.Author.ID != 321 || reply.Attachments == nil {
		t.Errorf("reply = %+v", reply)
	}

	edited, err := c.EditForumPost(ctx, 103, 55, EditForumPostOptions{
		Title:   Some("Edited title"),
		Content: Some("Edited content"),
		Tags:    Some([]string{}),
		Pinned:  Some(true),
		Locked:  Some(true),
	})
	if err != nil {
		t.Fatalf("EditForumPost: %v", err)
	}
	if edited.Title != "Edited title" || edited.Content != "Edited content" || !edited.Pinned || !edited.Locked || len(edited.Tags) != 0 {
		t.Errorf("edited post = %+v", edited)
	}

	parentID := int64(60)
	replied, err := c.ReplyToForumPost(ctx, 103, 55, ForumReplyOptions{
		Content:   "Thanks, we are looking into it.",
		ReplyToID: &parentID,
	})
	if err != nil {
		t.Fatalf("ReplyToForumPost: %v", err)
	}
	if replied.ID != 61 || replied.PostID != 55 || replied.Content != "Thanks, we are looking into it." || replied.ReplyToID == nil || *replied.ReplyToID != 60 {
		t.Errorf("replied = %+v", replied)
	}

	if err := c.DeleteForumReply(ctx, 103, 55, 61); err != nil {
		t.Fatalf("DeleteForumReply: %v", err)
	}
	if err := c.DeleteForumPost(ctx, 103, 55); err != nil {
		t.Fatalf("DeleteForumPost: %v", err)
	}

	reqs := ts.Requests()
	if len(reqs) != 7 {
		t.Fatalf("requests = %d, want 7", len(reqs))
	}
	want := []string{
		"GET /channels/103/posts",
		"POST /channels/103/posts",
		"GET /channels/103/posts/55",
		"PATCH /channels/103/posts/55",
		"POST /channels/103/posts/55/replies",
		"DELETE /channels/103/posts/55/replies/61",
		"DELETE /channels/103/posts/55",
	}
	for i, req := range reqs {
		if got := req.Method + " " + req.Path; got != want[i] {
			t.Errorf("request %d = %s, want %s", i, got, want[i])
		}
		assertBotAuth(t, req)
	}
	if got := reqs[0].Query.Get("limit"); got != "25" {
		t.Errorf("list posts limit = %q, want 25", got)
	}
	if got := reqs[0].Query.Get("before"); got != "100" {
		t.Errorf("list posts before = %q, want 100", got)
	}
	if got := reqs[2].Query.Get("limit"); got != "50" {
		t.Errorf("get post limit = %q, want 50", got)
	}
	assertJSONEqual(t, "create post body", reqs[1].Body, `{
		"title": "Sound stops after a call",
		"content": "Steps to reproduce…",
		"tags": ["Bug"]
	}`)
	assertJSONEqual(t, "edit post body", reqs[3].Body, `{
		"title": "Edited title",
		"content": "Edited content",
		"tags": [],
		"pinned": true,
		"locked": true
	}`)
	assertJSONEqual(t, "reply body", reqs[4].Body, `{
		"content": "Thanks, we are looking into it.",
		"replyToId": 60
	}`)
}

func TestEditForumPostOptionsJSON(t *testing.T) {
	raw, err := json.Marshal(EditForumPostOptions{})
	if err != nil {
		t.Fatal(err)
	}
	assertJSONEqual(t, "zero edit forum post", raw, `{}`)

	raw, err = json.Marshal(EditForumPostOptions{Pinned: Some(false), Locked: Some(false)})
	if err != nil {
		t.Fatal(err)
	}
	assertJSONEqual(t, "false edit forum post", raw, `{"pinned":false,"locked":false}`)
}
