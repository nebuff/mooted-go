package mooted

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"
)

func TestWebhookManagement(t *testing.T) {
	const createdJSON = `{
		"id": 12,
		"communityId": 42,
		"channelId": 100,
		"name": "Release notes",
		"avatarUrl": "",
		"creatorId": 321,
		"createdAt": "2026-12-24 12:00:00",
		"token": "WEBHOOK_TOKEN",
		"url": "https://mooted.app/api/webhooks/WEBHOOK_TOKEN"
	}`
	const editedJSON = `{
		"id": 12,
		"communityId": 42,
		"channelId": 100,
		"name": "Releases",
		"avatarUrl": "",
		"creatorId": 321,
		"createdAt": "2026-12-24 12:00:00",
		"token": "WEBHOOK_TOKEN",
		"url": "https://mooted.app/api/webhooks/WEBHOOK_TOKEN"
	}`
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		switch req.Method + " " + req.Path {
		case "POST /channels/100/webhooks":
			writeJSON(w, http.StatusCreated, createdJSON)
		case "GET /channels/100/webhooks":
			writeJSON(w, http.StatusOK, `{"webhooks":[`+createdJSON+`]}`)
		case "PATCH /webhooks/12":
			writeJSON(w, http.StatusOK, editedJSON)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	})
	ctx := context.Background()

	webhook, err := c.CreateWebhook(ctx, 100, "Release notes")
	if err != nil {
		t.Fatalf("CreateWebhook: %v", err)
	}
	if webhook.ID != 12 || webhook.CommunityID != 42 || webhook.ChannelID != 100 || webhook.Name != "Release notes" {
		t.Errorf("webhook = %+v", webhook)
	}
	if webhook.CreatorID != 321 || webhook.Token != "WEBHOOK_TOKEN" || webhook.URL != "https://mooted.app/api/webhooks/WEBHOOK_TOKEN" {
		t.Errorf("webhook token/url = %+v", webhook)
	}

	webhooks, err := c.ListWebhooks(ctx, 100)
	if err != nil {
		t.Fatalf("ListWebhooks: %v", err)
	}
	if len(webhooks) != 1 || webhooks[0].ID != 12 || webhooks[0].Name != "Release notes" {
		t.Errorf("webhooks = %+v", webhooks)
	}

	edited, err := c.EditWebhook(ctx, 12, WebhookEditOptions{Name: Some("Releases")})
	if err != nil {
		t.Fatalf("EditWebhook: %v", err)
	}
	if edited.ID != 12 || edited.Name != "Releases" {
		t.Errorf("edited webhook = %+v", edited)
	}

	if err := c.DeleteWebhook(ctx, 12); err != nil {
		t.Fatalf("DeleteWebhook: %v", err)
	}

	reqs := ts.Requests()
	if len(reqs) != 4 {
		t.Fatalf("requests = %d, want 4", len(reqs))
	}
	want := []string{
		"POST /channels/100/webhooks",
		"GET /channels/100/webhooks",
		"PATCH /webhooks/12",
		"DELETE /webhooks/12",
	}
	for i, req := range reqs {
		if got := req.Method + " " + req.Path; got != want[i] {
			t.Errorf("request %d = %s, want %s", i, got, want[i])
		}
		assertBotAuth(t, req)
	}
	assertJSONEqual(t, "create webhook body", reqs[0].Body, `{"name":"Release notes"}`)
	assertJSONEqual(t, "edit webhook body", reqs[2].Body, `{"name":"Releases"}`)
}

func TestNewWebhookValidation(t *testing.T) {
	bad := []string{
		"",
		"not a url",
		"ftp://mooted.app/api/webhooks/WEBHOOK_TOKEN",
		"https://mooted.app",
		"https://mooted.app/",
	}
	for _, rawURL := range bad {
		if _, err := NewWebhook(rawURL); err == nil {
			t.Errorf("NewWebhook(%q) should fail", rawURL)
		}
	}
	hc := &http.Client{Timeout: 2 * time.Second}
	w, err := NewWebhook("https://mooted.app/api/webhooks/WEBHOOK_TOKEN/", WithHTTPClient(hc), WithUserAgent("hook-agent/1"))
	if err != nil {
		t.Fatalf("NewWebhook valid: %v", err)
	}
	if w.url != "https://mooted.app/api/webhooks/WEBHOOK_TOKEN" {
		t.Errorf("webhook URL = %q", w.url)
	}
	if w.httpClient != hc || w.userAgent != "hook-agent/1" {
		t.Errorf("webhook options not applied: %+v", w)
	}
}

func TestWebhookClientEndpoints(t *testing.T) {
	const infoJSON = `{"webhook":{"id":12,"communityId":42,"channelId":100,"name":"Release notes","avatarUrl":"/community-uploads/42-1700000000000-a1b2c3.webp","channelName":"announcements","interactive":false}}`
	const messageJSON = `{"id":200,"channelId":100,"content":"Deploy finished ✅","embeds":[],"components":[],"attachments":[],"pinned":false,"createdAt":"2026-11-08 12:00:00","updatedAt":null,"replyToId":null,"author":{"id":340,"publicId":"104857600340","username":"Deploys","displayName":"Deploys","avatarUrl":"https://mooted.app/community-uploads/hook.webp","bot":1},"mentions":[],"mentionRoleIds":[],"communityId":42,"webhookId":12}`
	const editedMessageJSON = `{"id":200,"channelId":100,"content":"Deploy finished and checked ✅","embeds":[],"components":[],"attachments":[],"pinned":false,"createdAt":"2026-11-08 12:00:00","updatedAt":null,"replyToId":null,"author":{"id":340,"publicId":"104857600340","username":"Deploys","displayName":"Deploys","avatarUrl":"https://mooted.app/community-uploads/hook.webp","bot":1},"mentions":[],"mentionRoleIds":[],"communityId":42,"webhookId":12}`

	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		switch n {
		case 1:
			writeJSON(w, http.StatusOK, infoJSON)
		case 2:
			writeJSON(w, http.StatusOK, messageJSON)
		case 3:
			writeJSON(w, http.StatusOK, messageJSON)
		case 4:
			writeJSON(w, http.StatusOK, editedMessageJSON)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	})
	_ = c
	w, err := NewWebhook(ts.URL+"/api/webhooks/WEBHOOK_TOKEN", WithUserAgent("hook-agent/1"))
	if err != nil {
		t.Fatalf("NewWebhook: %v", err)
	}
	ctx := context.Background()

	info, err := w.Get(ctx)
	if err != nil {
		t.Fatalf("Webhook.Get: %v", err)
	}
	if info.ID != 12 || info.CommunityID != 42 || info.ChannelID != 100 || info.Name != "Release notes" {
		t.Errorf("webhook info = %+v", info)
	}
	if info.ChannelName != "announcements" || info.Interactive || info.AvatarURL != "/community-uploads/42-1700000000000-a1b2c3.webp" {
		t.Errorf("webhook info details = %+v", info)
	}

	sent, err := w.Send(ctx, WebhookMessageOptions{
		Content:  "Deploy finished ✅",
		Username: "Deploys",
		Embeds: []Embed{{
			Title:       "Release notes",
			Description: "The latest update is live.",
			Color:       Ptr(5793266),
		}},
		Components: []Component{{
			Type: ComponentActionRow,
			Components: []Component{
				{
					Type:  ComponentButton,
					Style: ButtonStylePrimary,
					Label: "What changed?",
					OnPress: &ButtonPress{
						Message:   &WebhookPressMessage{Content: "Faster search and a new inbox."},
						Reply:     true,
						Ephemeral: true,
					},
				},
				{
					Type:  ComponentButton,
					Style: ButtonStyleLink,
					Label: "View release",
					URL:   "https://example.com/release",
				},
			},
		}},
	})
	if err != nil {
		t.Fatalf("Webhook.Send: %v", err)
	}
	if sent == nil || sent.ID != 200 || sent.ChannelID != 100 || sent.CommunityID != 42 || sent.WebhookID != 12 {
		t.Errorf("sent message = %+v", sent)
	}
	if sent.Author.Username != "Deploys" || !bool(sent.Author.Bot) {
		t.Errorf("sent message author = %+v", sent.Author)
	}

	got, err := w.GetMessage(ctx, 200)
	if err != nil {
		t.Fatalf("Webhook.GetMessage: %v", err)
	}
	if got.ID != 200 || got.Content != "Deploy finished ✅" || got.WebhookID != 12 {
		t.Errorf("got message = %+v", got)
	}

	edited, err := w.EditMessage(ctx, 200, EditMessageOptions{
		Content:    Some("Deploy finished and checked ✅"),
		Components: Some([]Component{}),
	})
	if err != nil {
		t.Fatalf("Webhook.EditMessage: %v", err)
	}
	if edited.ID != 200 || edited.Content != "Deploy finished and checked ✅" {
		t.Errorf("edited message = %+v", edited)
	}

	if err := w.DeleteMessage(ctx, 200); err != nil {
		t.Fatalf("Webhook.DeleteMessage: %v", err)
	}

	reqs := ts.Requests()
	if len(reqs) != 5 {
		t.Fatalf("requests = %d, want 5", len(reqs))
	}
	want := []string{
		"GET /api/webhooks/WEBHOOK_TOKEN",
		"POST /api/webhooks/WEBHOOK_TOKEN",
		"GET /api/webhooks/WEBHOOK_TOKEN/messages/200",
		"PATCH /api/webhooks/WEBHOOK_TOKEN/messages/200",
		"DELETE /api/webhooks/WEBHOOK_TOKEN/messages/200",
	}
	for i, req := range reqs {
		if got := req.Method + " " + req.Path; got != want[i] {
			t.Errorf("request %d = %s %s, want %s", i, req.Method, req.Path, want[i])
		}
		if auth := req.Header.Get("Authorization"); auth != "" {
			t.Errorf("request %d has Authorization %q, webhook calls must not send a bot token", i, auth)
		}
		if ua := req.Header.Get("User-Agent"); ua != "hook-agent/1" {
			t.Errorf("request %d User-Agent = %q", i, ua)
		}
	}
	if reqs[0].Query.Get("wait") != "" {
		t.Errorf("GET query = %v", reqs[0].Query)
	}
	if reqs[1].Query.Get("wait") != "true" {
		t.Errorf("send query = %v, want wait=true", reqs[1].Query)
	}
	assertJSONEqual(t, "webhook send body", reqs[1].Body, `{
		"content": "Deploy finished ✅",
		"username": "Deploys",
		"embeds": [{"title": "Release notes", "description": "The latest update is live.", "color": 5793266}],
		"components": [{
			"type": 1,
			"components": [
				{"type": 2, "style": 1, "label": "What changed?", "on_press": {"message": {"content": "Faster search and a new inbox."}, "reply": true, "ephemeral": true}},
				{"type": 2, "style": 5, "label": "View release", "url": "https://example.com/release"}
			]
		}]
	}`)
	assertJSONEqual(t, "webhook edit body", reqs[3].Body, `{"content":"Deploy finished and checked ✅","components":[]}`)
}

func TestWebhookClientRetryAndError(t *testing.T) {
	const messageJSON = `{"id":200,"channelId":100,"content":"Deploy finished ✅","embeds":[],"components":[],"attachments":[],"pinned":false,"createdAt":"2026-11-08 12:00:00","updatedAt":null,"replyToId":null,"author":{"id":340,"publicId":"104857600340","username":"Deploys","displayName":"Deploys","avatarUrl":"https://mooted.app/community-uploads/hook.webp","bot":1},"mentions":[],"mentionRoleIds":[],"communityId":42,"webhookId":12}`

	t.Run("retry 429", func(t *testing.T) {
		ts, _ := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
			if n == 1 {
				w.Header().Set("Retry-After", "0.05")
				writeJSON(w, http.StatusTooManyRequests, `{"error":"Too many messages."}`)
				return
			}
			writeJSON(w, http.StatusOK, messageJSON)
		})
		w, err := NewWebhook(ts.URL + "/api/webhooks/WEBHOOK_TOKEN")
		if err != nil {
			t.Fatalf("NewWebhook: %v", err)
		}
		start := time.Now()
		msg, err := w.Send(context.Background(), WebhookMessageOptions{Content: "Deploy finished ✅"})
		if err != nil {
			t.Fatalf("Send: %v", err)
		}
		if msg == nil || msg.ID != 200 {
			t.Errorf("message = %+v", msg)
		}
		if elapsed := time.Since(start); elapsed < 40*time.Millisecond {
			t.Errorf("retry waited %v, want about 50ms", elapsed)
		}
		if got := len(ts.Requests()); got != 2 {
			t.Errorf("requests = %d, want 2", got)
		}
	})

	t.Run("not found", func(t *testing.T) {
		ts, _ := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
			writeJSON(w, http.StatusNotFound, `{"error":"The webhook token is unknown or the webhook was deleted."}`)
		})
		w, err := NewWebhook(ts.URL + "/api/webhooks/WEBHOOK_TOKEN")
		if err != nil {
			t.Fatalf("NewWebhook: %v", err)
		}
		_, err = w.Get(context.Background())
		var apiErr *APIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("error = %v, want *APIError", err)
		}
		if apiErr.StatusCode != http.StatusNotFound || apiErr.Message != "The webhook token is unknown or the webhook was deleted." {
			t.Errorf("APIError = %+v", apiErr)
		}
		if got := len(ts.Requests()); got != 1 {
			t.Errorf("requests = %d, want 1 (404 must not be retried)", got)
		}
	})
}
