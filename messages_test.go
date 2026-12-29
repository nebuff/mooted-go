package mooted

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

const registrationMessageJSON = `{
  "id": 205,
  "channelId": 100,
  "content": "Registration is open!",
  "embeds": [],
  "components": [
    {
      "type": 1,
      "components": [
        {
          "type": 2,
          "style": 1,
          "label": "Register",
          "custom_id": "reg:abc123",
          "emoji": {
            "name": "✅"
          }
        },
        {
          "type": 2,
          "style": 5,
          "label": "Open dropmap",
          "url": "https://mooted.dropmark.xyz/42/abc/dropmap"
        }
      ]
    }
  ],
  "attachments": [],
  "pinned": false,
  "createdAt": "2026-11-08 12:00:00",
  "updatedAt": null,
  "replyToId": null,
  "author": {
    "id": 321,
    "publicId": "104857600321",
    "username": "orbit#0001",
    "displayName": "Orbit",
    "avatarUrl": "https://mooted.app/community-uploads/orbit.png",
    "bot": 1
  },
  "mentions": [],
  "mentionRoleIds": []
}`

const historyMessageJSON = `{
  "id": 200,
  "channelId": 100,
  "content": "Hello from Mooted!",
  "embeds": [],
  "components": [],
  "attachments": [],
  "pinned": false,
  "createdAt": "2026-11-08 12:00:00",
  "updatedAt": null,
  "replyToId": null,
  "author": {
    "id": 321,
    "publicId": "104857600321",
    "username": "orbit#0001",
    "displayName": "Orbit",
    "avatarUrl": "https://mooted.app/community-uploads/orbit.png",
    "bot": 1
  },
  "mentions": [],
  "mentionRoleIds": []
}`

func TestListMessages(t *testing.T) {
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		writeJSON(w, http.StatusOK, `{"messages":[`+historyMessageJSON+`]}`)
	})
	messages, err := c.ListMessages(context.Background(), 100, &ListMessagesOptions{Limit: 50, Before: 205})
	if err != nil {
		t.Fatalf("ListMessages: %v", err)
	}
	if len(messages) != 1 {
		t.Fatalf("messages = %d, want 1", len(messages))
	}
	msg := messages[0]
	if msg.ID != 200 || msg.ChannelID != 100 || msg.Content != "Hello from Mooted!" || msg.Pinned {
		t.Errorf("message = %+v", msg)
	}
	if msg.Author.ID != 321 || !bool(msg.Author.Bot) || msg.ReplyToID != nil || msg.UpdatedAt != "" {
		t.Errorf("message author or optional fields = %+v", msg)
	}
	if len(msg.Embeds) != 0 || len(msg.Components) != 0 || len(msg.Mentions) != 0 || len(msg.MentionRoleIDs) != 0 {
		t.Errorf("message arrays = %+v", msg)
	}

	reqs := ts.Requests()
	if len(reqs) != 1 {
		t.Fatalf("requests = %d, want 1", len(reqs))
	}
	req := reqs[0]
	if req.Method != http.MethodGet || req.Path != "/channels/100/messages" {
		t.Errorf("request = %s %s", req.Method, req.Path)
	}
	if req.Query.Get("limit") != "50" || req.Query.Get("before") != "205" {
		t.Errorf("query = %v", req.Query)
	}
	assertBotAuth(t, req)
}

func TestSendMessage(t *testing.T) {
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		writeJSON(w, http.StatusCreated, registrationMessageJSON)
	})
	msg, err := c.SendMessage(context.Background(), 100, MessageOptions{
		Content: "Registration is open!",
		Components: []Component{
			{
				Type: ComponentActionRow,
				Components: []Component{
					{
						Type:     ComponentButton,
						Style:    ButtonStylePrimary,
						Label:    "Register",
						CustomID: "reg:abc123",
						Emoji:    &Emoji{Name: "✅"},
					},
					{
						Type:  ComponentButton,
						Style: ButtonStyleLink,
						Label: "Open dropmap",
						URL:   "https://mooted.dropmark.xyz/42/abc/dropmap",
					},
				},
			},
		},
		AllowedMentions: &AllowedMentions{Parse: []string{}},
		IdempotencyKey:  "3f2b6c1e-9d4a-4e0b-8c51-0d7a2e6b9f10",
	})
	if err != nil {
		t.Fatalf("SendMessage: %v", err)
	}
	if msg.ID != 205 || msg.Content != "Registration is open!" {
		t.Errorf("message = %+v", msg)
	}
	if len(msg.Components) != 1 || len(msg.Components[0].Components) != 2 {
		t.Fatalf("components = %+v", msg.Components)
	}
	first := msg.Components[0].Components[0]
	if first.CustomID != "reg:abc123" || first.Emoji == nil || first.Emoji.Name != "✅" {
		t.Errorf("first button = %+v", first)
	}
	second := msg.Components[0].Components[1]
	if second.Style != ButtonStyleLink || second.URL != "https://mooted.dropmark.xyz/42/abc/dropmap" {
		t.Errorf("second button = %+v", second)
	}

	reqs := ts.Requests()
	if len(reqs) != 1 {
		t.Fatalf("requests = %d, want 1", len(reqs))
	}
	req := reqs[0]
	if req.Method != http.MethodPost || req.Path != "/channels/100/messages" {
		t.Errorf("request = %s %s", req.Method, req.Path)
	}
	assertBotAuth(t, req)
	if got := req.Header.Get("Idempotency-Key"); got != "3f2b6c1e-9d4a-4e0b-8c51-0d7a2e6b9f10" {
		t.Errorf("Idempotency-Key = %q", got)
	}
	if got := req.Header.Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q", got)
	}
	assertJSONEqual(t, "send body", req.Body, `{
		"content": "Registration is open!",
		"components": [{
			"type": 1,
			"components": [
				{"type": 2, "style": 1, "label": "Register", "custom_id": "reg:abc123", "emoji": {"name": "✅"}},
				{"type": 2, "style": 5, "label": "Open dropmap", "url": "https://mooted.dropmark.xyz/42/abc/dropmap"}
			]
		}],
		"allowed_mentions": {"parse": []}
	}`)
}

func TestEditAndDeleteMessage(t *testing.T) {
	updatedJSON := `{
		"id": 200,
		"channelId": 100,
		"content": "Updated message",
		"embeds": [],
		"components": [],
		"attachments": [],
		"pinned": false,
		"createdAt": "2026-11-08 12:00:00",
		"updatedAt": "2026-11-08 12:05:00",
		"replyToId": null,
		"author": {"id": 321, "publicId": "104857600321", "username": "orbit#0001", "displayName": "Orbit", "avatarUrl": "https://mooted.app/community-uploads/orbit.png", "bot": 1},
		"mentions": [],
		"mentionRoleIds": []
	}`
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		if n == 1 {
			writeJSON(w, http.StatusOK, updatedJSON)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	msg, err := c.EditMessage(context.Background(), 100, 200, EditMessageOptions{
		Content:    Some("Updated message"),
		Components: Some([]Component{}),
	})
	if err != nil {
		t.Fatalf("EditMessage: %v", err)
	}
	if msg.ID != 200 || msg.Content != "Updated message" || msg.UpdatedAt != "2026-11-08 12:05:00" {
		t.Errorf("updated message = %+v", msg)
	}
	if err := c.DeleteMessage(context.Background(), 100, 200); err != nil {
		t.Fatalf("DeleteMessage: %v", err)
	}
	reqs := ts.Requests()
	if len(reqs) != 2 {
		t.Fatalf("requests = %d, want 2", len(reqs))
	}
	if reqs[0].Method != http.MethodPatch || reqs[0].Path != "/channels/100/messages/200" {
		t.Errorf("edit request = %s %s", reqs[0].Method, reqs[0].Path)
	}
	assertJSONEqual(t, "edit body", reqs[0].Body, `{"content":"Updated message","components":[]}`)
	if reqs[1].Method != http.MethodDelete || reqs[1].Path != "/channels/100/messages/200" {
		t.Errorf("delete request = %s %s", reqs[1].Method, reqs[1].Path)
	}
}

func TestReactions(t *testing.T) {
	const usersJSON = `{"users":[{"id":123,"publicId":"104857600123","username":"sam#1024","displayName":"Sam","avatarUrl":"https://mooted.app/community-uploads/sam.png","bannerUrl":"https://mooted.app/community-uploads/sam-banner.png","bot":0}],"next":null}`
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		switch {
		case req.Method == http.MethodGet:
			writeJSON(w, http.StatusOK, usersJSON)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	})
	ctx := context.Background()
	if err := c.AddReaction(ctx, 100, 200, "👍"); err != nil {
		t.Fatalf("AddReaction: %v", err)
	}
	if err := c.RemoveOwnReaction(ctx, 100, 200, "👍"); err != nil {
		t.Fatalf("RemoveOwnReaction: %v", err)
	}
	if err := c.RemoveUserReaction(ctx, 100, 200, 123, "👍"); err != nil {
		t.Fatalf("RemoveUserReaction: %v", err)
	}
	users, err := c.ListReactions(ctx, 100, 200, "👍", &PageOptions{Limit: 50})
	if err != nil {
		t.Fatalf("ListReactions: %v", err)
	}
	if len(users.Users) != 1 || users.Users[0].ID != 123 || users.Users[0].Username != "sam#1024" || users.Next != nil {
		t.Errorf("reaction users = %+v", users)
	}

	reqs := ts.Requests()
	if len(reqs) != 4 {
		t.Fatalf("requests = %d, want 4", len(reqs))
	}
	wantPaths := []string{
		"/channels/100/messages/200/reactions/%F0%9F%91%8D",
		"/channels/100/messages/200/reactions/%F0%9F%91%8D",
		"/channels/100/messages/200/reactions/%F0%9F%91%8D/123",
		"/channels/100/messages/200/reactions/%F0%9F%91%8D",
	}
	wantMethods := []string{http.MethodPut, http.MethodDelete, http.MethodDelete, http.MethodGet}
	for i, req := range reqs {
		if req.EscapedPath != wantPaths[i] {
			t.Errorf("request %d escaped path = %q, want %q", i, req.EscapedPath, wantPaths[i])
		}
		if req.Method != wantMethods[i] {
			t.Errorf("request %d method = %s, want %s", i, req.Method, wantMethods[i])
		}
		assertBotAuth(t, req)
	}
	if reqs[3].Query.Get("limit") != "50" || reqs[3].Query.Get("after") != "" {
		t.Errorf("reaction list query = %v", reqs[3].Query)
	}
}

func TestBulkDeleteTypingAndPins(t *testing.T) {
	const pinnedJSON = `{"messages":[{
		"id": 200,
		"channelId": 100,
		"content": "Hello from Mooted!",
		"embeds": [],
		"components": [],
		"attachments": [],
		"pinned": true,
		"createdAt": "2026-11-08 12:00:00",
		"updatedAt": null,
		"replyToId": null,
		"author": {"id": 321, "publicId": "104857600321", "username": "orbit#0001", "displayName": "Orbit", "avatarUrl": "https://mooted.app/community-uploads/orbit.png", "bot": 1},
		"mentions": [],
		"mentionRoleIds": []
	}]}`
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		switch {
		case req.Method == http.MethodPost && req.Path == "/channels/100/messages/bulk-delete":
			writeJSON(w, http.StatusOK, `{"deleted":[200,201,202]}`)
		case req.Method == http.MethodGet && req.Path == "/channels/100/pins":
			writeJSON(w, http.StatusOK, pinnedJSON)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	})
	ctx := context.Background()
	deleted, err := c.BulkDeleteMessages(ctx, 100, []int64{200, 201, 202}, "Purge spam")
	if err != nil {
		t.Fatalf("BulkDeleteMessages: %v", err)
	}
	if len(deleted) != 3 || deleted[0] != 200 || deleted[2] != 202 {
		t.Errorf("deleted = %v", deleted)
	}
	if err := c.TriggerTyping(ctx, 100); err != nil {
		t.Fatalf("TriggerTyping: %v", err)
	}
	pinned, err := c.ListPinnedMessages(ctx, 100)
	if err != nil {
		t.Fatalf("ListPinnedMessages: %v", err)
	}
	if len(pinned) != 1 || !pinned[0].Pinned || pinned[0].ID != 200 {
		t.Errorf("pinned = %+v", pinned)
	}
	if err := c.PinMessage(ctx, 100, 200); err != nil {
		t.Fatalf("PinMessage: %v", err)
	}
	if err := c.UnpinMessage(ctx, 100, 200); err != nil {
		t.Fatalf("UnpinMessage: %v", err)
	}

	reqs := ts.Requests()
	if len(reqs) != 5 {
		t.Fatalf("requests = %d, want 5", len(reqs))
	}
	assertJSONEqual(t, "bulk delete body", reqs[0].Body, `{"messages":[200,201,202],"reason":"Purge spam"}`)
	want := []string{
		"POST /channels/100/messages/bulk-delete",
		"POST /channels/100/typing",
		"GET /channels/100/pins",
		"PUT /channels/100/pins/200",
		"DELETE /channels/100/pins/200",
	}
	for i, req := range reqs {
		if got := req.Method + " " + req.Path; got != want[i] {
			t.Errorf("request %d = %s, want %s", i, got, want[i])
		}
	}
}

func TestDirectMessages(t *testing.T) {
	const dmJSON = `{
		"id": 9001,
		"channelId": 77,
		"content": "Your team is registered for Cup #1.",
		"embeds": [],
		"components": [{"type": 1, "components": [{"type": 2, "style": 4, "label": "Unregister", "custom_id": "unreg:abc123"}]}],
		"attachments": [],
		"pinned": false,
		"createdAt": "2026-11-08 12:00:00",
		"updatedAt": null,
		"replyToId": null,
		"author": {"id": 321, "publicId": "104857600321", "username": "orbit#0001", "displayName": "Orbit", "avatarUrl": "https://mooted.app/community-uploads/orbit.png", "bot": 1},
		"mentions": [],
		"mentionRoleIds": [],
		"dm": true,
		"pending": false
	}`
	const dmEditedJSON = `{
		"id": 9001,
		"channelId": 77,
		"content": "Your team is unregistered.",
		"embeds": [],
		"components": [],
		"attachments": [],
		"pinned": false,
		"createdAt": "2026-11-08 12:00:00",
		"updatedAt": null,
		"replyToId": null,
		"author": {"id": 321, "publicId": "104857600321", "username": "orbit#0001", "displayName": "Orbit", "avatarUrl": "https://mooted.app/community-uploads/orbit.png", "bot": 1},
		"mentions": [],
		"mentionRoleIds": [],
		"dm": true
	}`
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		switch n {
		case 1:
			writeJSON(w, http.StatusCreated, dmJSON)
		case 2:
			writeJSON(w, http.StatusOK, dmEditedJSON)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	})
	ctx := context.Background()
	sent, err := c.SendDM(ctx, "123", MessageContent{
		Content: "Your team is registered for Cup #1.",
		Components: []Component{{
			Type: ComponentActionRow,
			Components: []Component{{
				Type:     ComponentButton,
				Style:    ButtonStyleDanger,
				Label:    "Unregister",
				CustomID: "unreg:abc123",
			}},
		}},
	})
	if err != nil {
		t.Fatalf("SendDM: %v", err)
	}
	if sent.ID != 9001 || !sent.DM || sent.Pending || sent.ChannelID != 77 {
		t.Errorf("sent DM = %+v", sent)
	}
	edited, err := c.EditDM(ctx, "123", 9001, EditMessageOptions{
		Content:    Some("Your team is unregistered."),
		Components: Some([]Component{}),
	})
	if err != nil {
		t.Fatalf("EditDM: %v", err)
	}
	if edited.Content != "Your team is unregistered." || len(edited.Components) != 0 || !edited.DM {
		t.Errorf("edited DM = %+v", edited)
	}
	if err := c.DeleteDM(ctx, "123", 9001); err != nil {
		t.Fatalf("DeleteDM: %v", err)
	}

	reqs := ts.Requests()
	if len(reqs) != 3 {
		t.Fatalf("requests = %d, want 3", len(reqs))
	}
	want := []string{"POST /users/123/messages", "PATCH /users/123/messages/9001", "DELETE /users/123/messages/9001"}
	for i, req := range reqs {
		if got := req.Method + " " + req.Path; got != want[i] {
			t.Errorf("request %d = %s, want %s", i, got, want[i])
		}
	}
	assertJSONEqual(t, "DM send body", reqs[0].Body, `{
		"content": "Your team is registered for Cup #1.",
		"components": [{"type": 1, "components": [{"type": 2, "style": 4, "label": "Unregister", "custom_id": "unreg:abc123"}]}]
	}`)
	assertJSONEqual(t, "DM edit body", reqs[1].Body, `{"content":"Your team is unregistered.","components":[]}`)
}

func TestEmojiAndAllowedMentionsJSON(t *testing.T) {
	var objectEmoji, stringEmoji Emoji
	if err := json.Unmarshal([]byte(`{"name":"✅"}`), &objectEmoji); err != nil {
		t.Fatalf("object emoji: %v", err)
	}
	if err := json.Unmarshal([]byte(`"✅"`), &stringEmoji); err != nil {
		t.Fatalf("string emoji: %v", err)
	}
	if objectEmoji.Name != "✅" || stringEmoji.Name != "✅" {
		t.Errorf("emojis = %+v, %+v", objectEmoji, stringEmoji)
	}
	raw, err := json.Marshal(Emoji{Name: "✅"})
	if err != nil {
		t.Fatal(err)
	}
	assertJSONEqual(t, "emoji marshal", raw, `{"name":"✅"}`)

	emptyParse, err := json.Marshal(AllowedMentions{Parse: []string{}})
	if err != nil {
		t.Fatal(err)
	}
	assertJSONEqual(t, "empty parse", emptyParse, `{"parse":[]}`)

	usersOnly, err := json.Marshal(AllowedMentions{Users: []int64{123}})
	if err != nil {
		t.Fatal(err)
	}
	assertJSONEqual(t, "users only", usersOnly, `{"users":[123]}`)

}

func TestNoMentions(t *testing.T) {
	mentions := NoMentions()
	if mentions == nil {
		t.Fatal("NoMentions() returned nil")
	}
	raw, err := json.Marshal(mentions)
	if err != nil {
		t.Fatal(err)
	}
	assertJSONEqual(t, "no mentions", raw, `{"parse":[]}`)

	raw, err = json.Marshal(MessageOptions{Content: "quiet", AllowedMentions: NoMentions()})
	if err != nil {
		t.Fatal(err)
	}
	assertJSONEqual(t, "message with no mentions", raw, `{"content":"quiet","allowed_mentions":{"parse":[]}}`)
}
