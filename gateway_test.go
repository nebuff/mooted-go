package mooted

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"
)

const gatewayInfoJSON = `{
	"transport": "long-poll",
	"eventsUrl": "/api/v1/gateway/events",
	"cursor": 1500,
	"pollTimeout": 25000,
	"bot": {
		"applicationId": "65f0c2a1b3d4e5f601234567",
		"userId": 321,
		"username": "orbit#0001",
		"name": "Orbit",
		"bio": "",
		"bannerUrl": "",
		"public": false,
		"messageContent": false,
		"membersIntent": false,
		"presenceIntent": false,
		"hasToken": true,
		"online": true,
		"iconUrl": ""
	}
}`

const eventBatchJSON = `{
	"events": [
		{
			"id": 1501,
			"type": "MESSAGE_CREATE",
			"data": {
				"id": 200,
				"channelId": 100,
				"communityId": 42,
				"content": "hi <@321>",
				"userId": 123,
				"createdAt": "2026-11-08 12:00:00",
				"embeds": [],
				"components": [],
				"author": {
					"id": 123,
					"publicId": "104857600123",
					"username": "sam#1024",
					"displayName": "Sam",
					"avatarUrl": "https://mooted.app/community-uploads/sam.png",
					"bannerUrl": "https://mooted.app/community-uploads/sam-banner.png",
					"bot": 0
				},
				"mentions": [
					{
						"id": 321,
						"publicId": "104857600321",
						"username": "orbit#0001",
						"displayName": "Orbit",
						"avatarUrl": "https://mooted.app/community-uploads/orbit.png",
						"bot": 1
					}
				],
				"mentionRoleIds": []
			}
		}
	],
	"cursor": 1501
}`

func TestGatewayInfo(t *testing.T) {
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		writeJSON(w, http.StatusOK, gatewayInfoJSON)
	})
	info, err := c.Gateway().Info(context.Background())
	if err != nil {
		t.Fatalf("Gateway.Info: %v", err)
	}
	if info.Transport != "long-poll" || info.EventsURL != "/api/v1/gateway/events" || info.Cursor != 1500 || info.PollTimeout != 25000 {
		t.Errorf("info = %+v", info)
	}
	if info.Bot.UserID != 321 || info.Bot.Username != "orbit#0001" || info.Bot.Name != "Orbit" || !info.Bot.HasToken || !info.Bot.Online {
		t.Errorf("info bot = %+v", info.Bot)
	}
	reqs := ts.Requests()
	if len(reqs) != 1 || reqs[0].Method != http.MethodGet || reqs[0].Path != "/gateway" {
		t.Fatalf("requests = %+v", reqs)
	}
	assertBotAuth(t, reqs[0])
}

func TestGatewayPollAndEventDecode(t *testing.T) {
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		writeJSON(w, http.StatusOK, eventBatchJSON)
	})
	batch, err := c.Gateway().Poll(context.Background(), 1500)
	if err != nil {
		t.Fatalf("Gateway.Poll: %v", err)
	}
	if batch.Cursor != 1501 || len(batch.Events) != 1 {
		t.Fatalf("batch = %+v", batch)
	}
	event := batch.Events[0]
	if event.ID != 1501 || event.Type != EventMessageCreate {
		t.Errorf("event = %+v", event)
	}
	var msg Message
	if err := event.Decode(&msg); err != nil {
		t.Fatalf("decode MESSAGE_CREATE: %v", err)
	}
	if msg.ID != 200 || msg.ChannelID != 100 || msg.CommunityID != 42 || msg.UserID != 123 {
		t.Errorf("message = %+v", msg)
	}
	if msg.Content != "hi <@321>" || msg.Author.ID != 123 || bool(msg.Author.Bot) {
		t.Errorf("message content/author = %+v", msg)
	}
	if len(msg.Mentions) != 1 || msg.Mentions[0].ID != 321 || !bool(msg.Mentions[0].Bot) {
		t.Errorf("mentions = %+v", msg.Mentions)
	}
	if msg.MentionRoleIDs == nil || len(msg.MentionRoleIDs) != 0 {
		t.Errorf("mentionRoleIds = %#v, want empty array", msg.MentionRoleIDs)
	}

	reqs := ts.Requests()
	if len(reqs) != 1 {
		t.Fatalf("requests = %d, want 1", len(reqs))
	}
	if reqs[0].Method != http.MethodGet || reqs[0].Path != "/gateway/events" || reqs[0].Query.Get("after") != "1500" {
		t.Errorf("poll request = %s %s?%s", reqs[0].Method, reqs[0].Path, reqs[0].Query.Encode())
	}
	assertBotAuth(t, reqs[0])
}

func TestTypedEventPayloads(t *testing.T) {
	channelEvent := Event{
		Type: EventChannelUpdate,
		Data: json.RawMessage(`{"id":100,"communityId":42,"name":"resolved-tickets","kind":"text","topic":"Open a ticket here","categoryId":null,"position":3,"slowmode":5,"previous":{"name":"tickets","topic":"","slowmode":0,"categoryId":5}}`),
	}
	var channel ChannelEvent
	if err := channelEvent.Decode(&channel); err != nil {
		t.Fatalf("decode CHANNEL_UPDATE: %v", err)
	}
	if channel.ID != 100 || channel.CommunityID != 42 || channel.Name != "resolved-tickets" || channel.Slowmode != 5 || channel.CategoryID != nil {
		t.Errorf("channel event = %+v", channel)
	}
	if channel.Previous == nil || channel.Previous.Name != "tickets" || channel.Previous.CategoryID == nil || *channel.Previous.CategoryID != 5 {
		t.Errorf("channel previous = %+v", channel.Previous)
	}

	roleEvent := Event{
		Type: EventRoleUpdate,
		Data: json.RawMessage(`{"id":7,"communityId":42,"name":"Senior support","color":"#447fd8","position":2,"permissions":{"viewChannel":true},"mentionable":true,"hoist":false,"previous":{"name":"Support","color":"#ffffff"}}`),
	}
	var role RoleEvent
	if err := roleEvent.Decode(&role); err != nil {
		t.Fatalf("decode ROLE_UPDATE: %v", err)
	}
	if role.ID != 7 || role.CommunityID != 42 || role.Name != "Senior support" || !role.Permissions["viewChannel"] {
		t.Errorf("role event = %+v", role)
	}
	if role.Previous == nil || role.Previous.Name != "Support" || role.Previous.Color != "#ffffff" {
		t.Errorf("role previous = %+v", role.Previous)
	}

	voiceEvent := Event{
		Type: EventVoiceStateUpdate,
		Data: json.RawMessage(`{"communityId":42,"userId":123,"channelId":null,"previousChannelId":100}`),
	}
	var voice VoiceStateUpdateEvent
	if err := voiceEvent.Decode(&voice); err != nil {
		t.Fatalf("decode VOICE_STATE_UPDATE: %v", err)
	}
	if voice.CommunityID != 42 || voice.UserID != 123 || voice.ChannelID != nil || voice.PreviousChannelID == nil || *voice.PreviousChannelID != 100 {
		t.Errorf("voice event = %+v", voice)
	}
}

func TestGatewayRunReconnectsAndDispatches(t *testing.T) {
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		switch n {
		case 1:
			writeJSON(w, http.StatusOK, gatewayInfoJSON)
		case 2:
			writeJSON(w, http.StatusServiceUnavailable, `{"error":"unavailable"}`)
		case 3:
			writeJSON(w, http.StatusOK, eventBatchJSON)
		default:
			writeJSON(w, http.StatusOK, `{"events":[],"cursor":1501}`)
		}
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	gw := c.Gateway()
	gw.minBackoff = 5 * time.Millisecond
	gw.maxBackoff = 10 * time.Millisecond
	var events []Event
	var cursors []int64
	gw.OnCursor = func(cursor int64) {
		cursors = append(cursors, cursor)
		cancel()
	}
	err := gw.Run(ctx, func(ctx context.Context, event Event) error {
		events = append(events, event)
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Run error = %v, want context.Canceled", err)
	}
	if len(events) != 1 || events[0].ID != 1501 || events[0].Type != EventMessageCreate {
		t.Errorf("handled events = %+v", events)
	}
	if len(cursors) != 1 || cursors[0] != 1501 {
		t.Errorf("cursor callbacks = %v, want [1501]", cursors)
	}

	reqs := ts.Requests()
	if len(reqs) != 3 {
		t.Fatalf("requests = %d, want 3 (info, failed poll, retried poll)", len(reqs))
	}
	if reqs[0].Path != "/gateway" {
		t.Errorf("request 0 path = %q", reqs[0].Path)
	}
	for _, req := range reqs[1:] {
		if req.Path != "/gateway/events" || req.Query.Get("after") != "1500" {
			t.Errorf("poll request = %s?%s", req.Path, req.Query.Encode())
		}
		assertBotAuth(t, req)
	}
}

func TestGatewayOnCursorWaitsForHandler(t *testing.T) {
	_, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		if n == 1 {
			writeJSON(w, http.StatusOK, gatewayInfoJSON)
			return
		}
		writeJSON(w, http.StatusOK, eventBatchJSON)
	})
	sentinel := errors.New("handler failed")
	gw := c.Gateway()
	called := false
	gw.OnCursor = func(cursor int64) {
		called = true
	}
	err := gw.Run(context.Background(), func(ctx context.Context, event Event) error {
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("Run error = %v, want sentinel", err)
	}
	if called {
		t.Error("OnCursor must not run when the handler fails")
	}
}

func TestGatewayRunFromCursorZero(t *testing.T) {
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		writeJSON(w, http.StatusOK, `{"events":[{"id":1,"type":"MESSAGE_CREATE","data":{}}],"cursor":5}`)
	})
	sentinel := errors.New("stop")
	gw := c.Gateway()
	err := gw.RunFrom(context.Background(), 0, func(ctx context.Context, event Event) error {
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("RunFrom error = %v, want sentinel", err)
	}
	reqs := ts.Requests()
	if len(reqs) != 1 {
		t.Fatalf("requests = %d, want 1", len(reqs))
	}
	if reqs[0].Path != "/gateway/events" || reqs[0].Query.Get("after") != "0" {
		t.Errorf("request = %s?%s", reqs[0].Path, reqs[0].Query.Encode())
	}
}

func TestGatewayRunReturnsPermanentError(t *testing.T) {
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		if n == 1 {
			writeJSON(w, http.StatusOK, gatewayInfoJSON)
			return
		}
		writeJSON(w, http.StatusUnauthorized, `{"error":"The Authorization header is missing, malformed, or the token was reset or revoked.","code":"INVALID_TOKEN"}`)
	})
	gw := c.Gateway()
	gw.minBackoff = 5 * time.Millisecond
	gw.maxBackoff = 10 * time.Millisecond
	called := false
	err := gw.Run(context.Background(), func(ctx context.Context, event Event) error {
		called = true
		return nil
	})
	if called {
		t.Error("handler must not run without events")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Run error = %v, want *APIError", err)
	}
	if apiErr.StatusCode != http.StatusUnauthorized || apiErr.Code != "INVALID_TOKEN" {
		t.Errorf("APIError = %+v", apiErr)
	}
	if got := len(ts.Requests()); got != 2 {
		t.Errorf("requests = %d, want 2 (no retry on 401)", got)
	}
}

func TestGatewayRunChecksContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		writeJSON(w, http.StatusOK, gatewayInfoJSON)
	})
	err := c.Gateway().Run(ctx, func(ctx context.Context, event Event) error {
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Run error = %v, want context.Canceled", err)
	}
}

func TestGatewayReplayLimitJumpsCursor(t *testing.T) {
	t.Run("with cursor", func(t *testing.T) {
		ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
			switch n {
			case 1:
				writeJSON(w, http.StatusOK, gatewayInfoJSON)
			case 2:
				writeJSON(w, http.StatusTooManyRequests, `{"error":"Too many events read again.","code":"GATEWAY_REPLAY_LIMIT","retryAfter":0.01,"cursor":1600}`)
			default:
				writeJSON(w, http.StatusOK, `{"events":[],"cursor":1700}`)
			}
		})
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		gw := c.Gateway()
		gw.minBackoff = 5 * time.Millisecond
		gw.maxBackoff = 10 * time.Millisecond
		var cursors []int64
		gw.OnCursor = func(cursor int64) {
			cursors = append(cursors, cursor)
			cancel()
		}
		err := gw.Run(ctx, func(ctx context.Context, event Event) error {
			t.Error("handler must not run for an empty batch")
			return nil
		})
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Run error = %v, want context.Canceled", err)
		}
		if len(cursors) != 1 || cursors[0] != 1700 {
			t.Errorf("cursor callbacks = %v, want [1700]", cursors)
		}
		reqs := ts.Requests()
		if len(reqs) != 3 {
			t.Fatalf("requests = %d, want 3 (info, replay error, poll from new cursor)", len(reqs))
		}
		if reqs[1].Path != "/gateway/events" || reqs[1].Query.Get("after") != "1500" {
			t.Errorf("replay request = %s?%s", reqs[1].Path, reqs[1].Query.Encode())
		}
		if reqs[2].Path != "/gateway/events" || reqs[2].Query.Get("after") != "1600" {
			t.Errorf("jumped poll request = %s?%s, want after=1600", reqs[2].Path, reqs[2].Query.Encode())
		}
	})

	t.Run("without cursor", func(t *testing.T) {
		ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
			if n == 1 {
				writeJSON(w, http.StatusOK, gatewayInfoJSON)
				return
			}
			writeJSON(w, http.StatusTooManyRequests, `{"error":"Too many events read again.","code":"GATEWAY_REPLAY_LIMIT"}`)
		})
		err := c.Gateway().Run(context.Background(), func(ctx context.Context, event Event) error {
			return nil
		})
		var apiErr *APIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("Run error = %v, want *APIError", err)
		}
		if apiErr.Code != ErrorCodeGatewayReplayLimit || apiErr.Cursor != nil {
			t.Errorf("APIError = %+v", apiErr)
		}
		if got := len(ts.Requests()); got != 2 {
			t.Errorf("requests = %d, want 2 (no retry without cursor)", got)
		}
	})
}

func TestGatewayRetriesUnauthorizedWhenConfigured(t *testing.T) {
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		switch n {
		case 1:
			writeJSON(w, http.StatusOK, gatewayInfoJSON)
		case 2:
			writeJSON(w, http.StatusUnauthorized, `{"error":"The token was reset or revoked.","code":"INVALID_TOKEN"}`)
		default:
			writeJSON(w, http.StatusOK, eventBatchJSON)
		}
	})
	sentinel := errors.New("stop")
	gw := c.Gateway()
	gw.RetryUnauthorized = 5 * time.Millisecond
	var events []Event
	err := gw.Run(context.Background(), func(ctx context.Context, event Event) error {
		events = append(events, event)
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("Run error = %v, want sentinel", err)
	}
	if len(events) != 1 || events[0].ID != 1501 {
		t.Errorf("events after 401 retry = %+v", events)
	}
	reqs := ts.Requests()
	if len(reqs) != 3 {
		t.Fatalf("requests = %d, want 3 (info, 401, retried poll)", len(reqs))
	}
	for _, req := range reqs[1:] {
		if req.Path != "/gateway/events" || req.Query.Get("after") != "1500" {
			t.Errorf("poll request = %s?%s", req.Path, req.Query.Encode())
		}
	}
}

func TestEventFieldDecode(t *testing.T) {
	deleteEvent := Event{
		Type: EventMessageDelete,
		Data: json.RawMessage(`{"id":4082,"channelId":363,"communityId":28,"content":"bye","userId":67,"createdAt":"2026-12-29 13:56:10","pinned":true,"attachments":[{"url":"https://mooted.app/x.png"}],"author":{"id":67,"publicId":"97254011693715","username":"bot#0768","displayName":"Go Bot","avatarUrl":"https://mooted.app/avatar.png","bot":1}}`),
	}
	var deleted MessageDeleteEvent
	if err := deleteEvent.Decode(&deleted); err != nil {
		t.Fatalf("decode MESSAGE_DELETE: %v", err)
	}
	if deleted.ID != 4082 || deleted.MessageID != 4082 || deleted.ChannelID != 363 || deleted.CommunityID != 28 || deleted.UserID != 67 {
		t.Errorf("delete ids = %+v", deleted)
	}
	if deleted.Author.ID != 67 || deleted.AuthorID != 67 || deleted.Author.Name() != "Go Bot" || !deleted.Author.IsBot() {
		t.Errorf("delete author = %+v (authorId %d)", deleted.Author, deleted.AuthorID)
	}
	if deleted.Content != "bye" || !deleted.Pinned || deleted.CreatedAt != "2026-12-29 13:56:10" || len(deleted.Attachments) != 1 || deleted.Attachments[0].URL != "https://mooted.app/x.png" {
		t.Errorf("delete fields = %+v", deleted)
	}

	var fallback MessageDeleteEvent
	if err := json.Unmarshal([]byte(`{"id":500,"channelId":100,"userId":123}`), &fallback); err != nil {
		t.Fatalf("decode MESSAGE_DELETE without author: %v", err)
	}
	if fallback.MessageID != 500 || fallback.AuthorID != 123 || fallback.Author.ID != 0 {
		t.Errorf("delete fallback = %+v", fallback)
	}

	memberAddEvent := Event{
		Type: EventMemberAdd,
		Data: json.RawMessage(`{"communityId":28,"userId":123,"user":{"id":123,"publicId":"104857600123","username":"sam#1024","displayName":"Sam","avatarUrl":"","bot":0},"nickname":"Sammy","roleIds":[7,9]}`),
	}
	var added MemberAddEvent
	if err := memberAddEvent.Decode(&added); err != nil {
		t.Fatalf("decode MEMBER_ADD: %v", err)
	}
	if added.CommunityID != 28 || added.UserID != 123 || added.User.ID != 123 || added.User.Name() != "Sam" || added.Nickname == nil || *added.Nickname != "Sammy" || len(added.RoleIDs) != 2 {
		t.Errorf("member add = %+v", added)
	}

	var addedPlain MemberAddEvent
	if err := json.Unmarshal([]byte(`{"communityId":28,"userId":123,"roleIds":[]}`), &addedPlain); err != nil {
		t.Fatalf("decode MEMBER_ADD without user: %v", err)
	}
	if addedPlain.User.ID != 0 || addedPlain.Nickname != nil || addedPlain.RoleIDs == nil {
		t.Errorf("member add plain = %+v", addedPlain)
	}

	memberRemoveEvent := Event{
		Type: EventMemberRemove,
		Data: json.RawMessage(`{"communityId":28,"userId":123,"user":{"id":123,"username":"sam#1024","displayName":"Sam","bot":0},"reason":"leave","roleIds":[7]}`),
	}
	var removed MemberRemoveEvent
	if err := memberRemoveEvent.Decode(&removed); err != nil {
		t.Fatalf("decode MEMBER_REMOVE: %v", err)
	}
	if removed.User.ID != 123 || removed.User.Name() != "Sam" || removed.Reason != "leave" || len(removed.RoleIDs) != 1 {
		t.Errorf("member remove = %+v", removed)
	}

	memberUpdateEvent := Event{
		Type: EventMemberUpdate,
		Data: json.RawMessage(`{"communityId":28,"userId":123,"user":{"id":123,"username":"sam#1024","displayName":"Sam","bot":0},"roleIds":[7,9],"nickname":"Sammy","timeoutUntil":"2026-12-29T15:00:00.000Z"}`),
	}
	var updated MemberUpdateEvent
	if err := memberUpdateEvent.Decode(&updated); err != nil {
		t.Fatalf("decode MEMBER_UPDATE: %v", err)
	}
	if updated.User.ID != 123 || updated.User.Name() != "Sam" || updated.Nickname == nil || *updated.Nickname != "Sammy" || updated.TimeoutUntil == nil || *updated.TimeoutUntil != "2026-12-29T15:00:00.000Z" || len(updated.RoleIDs) != 2 {
		t.Errorf("member update = %+v", updated)
	}

	messageUpdateEvent := Event{
		Type: EventMessageUpdate,
		Data: json.RawMessage(`{"id":200,"channelId":100,"content":"new text","previousContent":"old text","author":{"id":123,"username":"sam#1024","displayName":"Sam","bot":0},"mentions":[],"mentionRoleIds":[]}`),
	}
	var messageUpdated MessageUpdateEvent
	if err := messageUpdateEvent.Decode(&messageUpdated); err != nil {
		t.Fatalf("decode MESSAGE_UPDATE: %v", err)
	}
	if messageUpdated.ID != 200 || messageUpdated.ChannelID != 100 || messageUpdated.Content != "new text" || messageUpdated.PreviousContent != "old text" || messageUpdated.Author.ID != 123 {
		t.Errorf("message update = %+v", messageUpdated)
	}
}
