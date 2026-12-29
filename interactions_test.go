package mooted

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"testing"
	"time"
)

const interactionReplyJSON = `{"id":1000000000001,"channelId":100,"content":"You are registered!","embeds":[],"components":[],"attachments":[],"pinned":false,"createdAt":"2026-11-08 12:00:00","updatedAt":null,"replyToId":null,"author":{"id":321,"publicId":"104857600321","username":"orbit#0001","displayName":"Orbit","avatarUrl":"https://mooted.app/community-uploads/orbit.png","bot":1},"mentions":[],"mentionRoleIds":[],"ephemeral":true}`

func TestInteractionComponentDecode(t *testing.T) {
	const eventJSON = `{
		"id": 1501,
		"type": "INTERACTION_CREATE",
		"data": {
			"id": "int_9f2c",
			"type": "MESSAGE_COMPONENT",
			"communityId": 42,
			"channelId": 100,
			"userId": 123,
			"dm": false,
			"user": {"id": 123, "publicId": "104857600123", "username": "sam#1024", "displayName": "Sam", "avatarUrl": "https://mooted.app/community-uploads/sam.png", "bot": 0},
			"member": {"roleIds": [7, 9], "nickname": null, "joinedAt": "2026-11-08 12:00:00", "owner": false, "permissions": ["viewChannel", "sendMessages"]},
			"customId": "reg:abc123",
			"componentType": 2,
			"values": [],
			"message": {"id": 205, "channelId": 100, "content": "Cup #1 starts at 20:00."}
		}
	}`
	var event Event
	if err := json.Unmarshal([]byte(eventJSON), &event); err != nil {
		t.Fatalf("unmarshal event: %v", err)
	}
	if event.ID != 1501 || event.Type != EventInteractionCreate {
		t.Errorf("event = %+v", event)
	}
	var in Interaction
	if err := event.Decode(&in); err != nil {
		t.Fatalf("decode interaction: %v", err)
	}
	if in.ID != "int_9f2c" || in.Type != InteractionMessageComponent {
		t.Errorf("interaction id/type = %q/%q", in.ID, in.Type)
	}
	if in.CommunityID == nil || *in.CommunityID != 42 || in.ChannelID != 100 || in.UserID != 123 || in.DM {
		t.Errorf("interaction location = %+v", in)
	}
	if in.User.ID != 123 || in.User.Username != "sam#1024" || bool(in.User.Bot) {
		t.Errorf("interaction user = %+v", in.User)
	}
	if in.Member == nil || len(in.Member.RoleIDs) != 2 || len(in.Member.Permissions) != 2 {
		t.Errorf("interaction member = %+v", in.Member)
	}
	if in.CustomID != "reg:abc123" || in.ComponentType != 2 || len(in.Values) != 0 {
		t.Errorf("component fields = %+v", in)
	}
	if in.Message == nil || in.Message.ID != 205 || in.Message.Content != "Cup #1 starts at 20:00." {
		t.Errorf("interaction message = %+v", in.Message)
	}
}

func TestInteractionCommandModalAndAutocompleteDecode(t *testing.T) {
	const commandData = `{
		"id": "int_cmd",
		"type": "APPLICATION_COMMAND",
		"communityId": 42,
		"channelId": 100,
		"userId": 123,
		"dm": false,
		"user": {"id": 123, "publicId": "104857600123", "username": "sam#1024", "displayName": "Sam", "avatarUrl": "", "bot": 0},
		"member": {"roleIds": [7], "nickname": null, "joinedAt": "2026-11-08 12:00:00", "owner": false, "permissions": ["viewChannel"]},
		"name": "timeout",
		"arguments": "<@104857600123> 10 spamming links",
		"options": {"user": 123, "minutes": 10, "reason": "spamming links"},
		"resolved": {
			"users": {"123": {"id": 123, "publicId": "104857600123", "username": "sam#1024", "displayName": "Sam", "avatarUrl": "", "bot": 0, "member": {"roleIds": [7], "nickname": null, "joinedAt": "2026-11-08 12:00:00", "timeoutUntil": null, "owner": false, "permissions": ["viewChannel", "sendMessages"]}}},
			"roles": {},
			"channels": {}
		},
		"messageId": null
	}`
	var command Interaction
	if err := (Event{Type: EventInteractionCreate, Data: json.RawMessage(commandData)}).Decode(&command); err != nil {
		t.Fatalf("decode command interaction: %v", err)
	}
	if command.Type != InteractionApplicationCommand || command.Name != "timeout" {
		t.Errorf("command = %+v", command)
	}
	if command.Arguments != "<@104857600123> 10 spamming links" {
		t.Errorf("arguments = %q", command.Arguments)
	}
	if got, ok := command.Options["user"].(json.Number); !ok || string(got) != "123" {
		t.Errorf("options[user] = %#v, want json.Number 123", command.Options["user"])
	}
	if got, ok := command.Options["reason"].(string); !ok || got != "spamming links" {
		t.Errorf("options[reason] = %#v", command.Options["reason"])
	}
	if command.MessageID != nil {
		t.Errorf("messageId = %v, want nil", command.MessageID)
	}
	if command.Resolved == nil {
		t.Fatal("resolved is nil")
	}
	resolvedUser, ok := command.Resolved.Users["123"]
	if !ok || resolvedUser.ID != 123 || resolvedUser.Username != "sam#1024" || resolvedUser.Member == nil || len(resolvedUser.Member.RoleIDs) != 1 {
		t.Errorf("resolved user = %+v", resolvedUser)
	}
	if command.Resolved.Roles == nil || command.Resolved.Channels == nil {
		t.Errorf("resolved maps = %+v", command.Resolved)
	}

	const modalData = `{
		"id": "int_modal",
		"type": "MODAL_SUBMIT",
		"communityId": 42,
		"channelId": 100,
		"userId": 123,
		"customId": "fills:abc123",
		"fields": {"count": "3", "region": "eu", "captain": [123], "remind": true},
		"resolved": {"users": {"123": {"id": 123, "username": "sam#1024", "displayName": "Sam"}}, "roles": {}, "channels": {}}
	}`
	var modal Interaction
	if err := (Event{Type: EventInteractionCreate, Data: json.RawMessage(modalData)}).Decode(&modal); err != nil {
		t.Fatalf("decode modal interaction: %v", err)
	}
	if modal.CustomID != "fills:abc123" || modal.Fields["count"] != "3" || modal.Fields["region"] != "eu" || modal.Fields["remind"] != true {
		t.Errorf("modal fields = %+v", modal.Fields)
	}
	captain, ok := modal.Fields["captain"].([]any)
	if !ok || len(captain) != 1 {
		t.Fatalf("captain = %#v", modal.Fields["captain"])
	}
	if got, ok := captain[0].(json.Number); !ok || string(got) != "123" {
		t.Errorf("captain[0] = %#v, want json.Number 123", captain[0])
	}
	if modal.Resolved == nil || modal.Resolved.Users["123"].DisplayName != "Sam" {
		t.Errorf("modal resolved = %+v", modal.Resolved)
	}

	const autocompleteData = `{"id": "int_auto", "type": "AUTOCOMPLETE", "name": "signup", "focused": {"name": "cup", "type": "string", "value": "win"}, "options": {}, "resolved": {"users": {}, "roles": {}, "channels": {}}, "communityId": 42, "channelId": 100, "userId": 123}`
	var auto Interaction
	if err := (Event{Type: EventInteractionCreate, Data: json.RawMessage(autocompleteData)}).Decode(&auto); err != nil {
		t.Fatalf("decode autocomplete interaction: %v", err)
	}
	if auto.Focused == nil || auto.Focused.Name != "cup" || auto.Focused.Type != "string" || auto.Focused.Value != "win" {
		t.Errorf("focused = %+v", auto.Focused)
	}
}

func TestReplyToInteraction(t *testing.T) {
	reset := strconv.FormatInt(time.Now().Add(time.Hour).Unix(), 10)
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		if n == 1 {
			w.Header().Set("X-RateLimit-Limit", "120")
			w.Header().Set("X-RateLimit-Remaining", "0")
			w.Header().Set("X-RateLimit-Reset", reset)
			w.Header().Set("X-RateLimit-Scope", "interaction")
			writeJSON(w, http.StatusCreated, interactionReplyJSON)
			return
		}
		writeJSON(w, http.StatusOK, botUserJSON)
	})
	ctx := context.Background()
	msg, err := c.ReplyToInteraction(ctx, "int_9f2c", ReplyOptions{
		Content:   "You are registered!",
		Ephemeral: true,
	})
	if err != nil {
		t.Fatalf("ReplyToInteraction: %v", err)
	}
	if msg == nil || msg.ID != 1000000000001 || msg.Content != "You are registered!" || !msg.Ephemeral {
		t.Errorf("reply message = %+v", msg)
	}

	// Interaction calls are outside the REST budget. The rate headers above must
	// not pause the next normal bot call.
	callCtx, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
	defer cancel()
	if _, err := c.GetCurrentBot(callCtx); err != nil {
		t.Fatalf("GetCurrentBot after interaction response: %v", err)
	}

	reqs := ts.Requests()
	if len(reqs) != 2 {
		t.Fatalf("requests = %d, want 2", len(reqs))
	}
	if reqs[0].Method != http.MethodPost || reqs[0].Path != "/interactions/int_9f2c/response" {
		t.Errorf("interaction request = %s %s", reqs[0].Method, reqs[0].Path)
	}
	assertBotAuth(t, reqs[0])
	assertJSONEqual(t, "reply body", reqs[0].Body, `{"type":"reply","ephemeral":true,"content":"You are registered!"}`)
}

func TestRespondWithModal(t *testing.T) {
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		w.WriteHeader(http.StatusNoContent)
	})
	modal := Modal{
		CustomID: "fills:abc123",
		Title:    "Open fill requests",
		Components: []Component{
			{Type: ComponentTextDisplay, Content: "We will post this in the fills channel."},
			{
				Type:  ComponentLabel,
				Label: "How many teams?",
				Component: &Component{
					Type:        ComponentTextInput,
					CustomID:    "count",
					Style:       TextInputStyleShort,
					Placeholder: "3",
					MaxLength:   Ptr(3),
				},
			},
			{
				Type:  ComponentLabel,
				Label: "Region",
				Component: &Component{
					Type:     ComponentRadioGroup,
					CustomID: "region",
					Options: []SelectOption{
						{Label: "Europe", Value: "eu", Default: true},
						{Label: "North America", Value: "na"},
					},
				},
			},
			{
				Type:        ComponentLabel,
				Label:       "Team captain",
				Description: "We send them the details.",
				Component: &Component{
					Type:        ComponentUserSelect,
					CustomID:    "captain",
					Placeholder: "Choose someone",
				},
			},
			{
				Type:  ComponentLabel,
				Label: "Reminders",
				Component: &Component{
					Type:     ComponentCheckbox,
					CustomID: "remind",
					Default:  Ptr(true),
				},
			},
		},
	}
	if err := c.RespondWithModal(context.Background(), "int_modal", modal); err != nil {
		t.Fatalf("RespondWithModal: %v", err)
	}
	reqs := ts.Requests()
	if len(reqs) != 1 {
		t.Fatalf("requests = %d, want 1", len(reqs))
	}
	if reqs[0].Method != http.MethodPost || reqs[0].Path != "/interactions/int_modal/response" {
		t.Errorf("request = %s %s", reqs[0].Method, reqs[0].Path)
	}
	assertJSONEqual(t, "modal body", reqs[0].Body, `{
		"type": "modal",
		"custom_id": "fills:abc123",
		"title": "Open fill requests",
		"components": [
			{"type": 10, "content": "We will post this in the fills channel."},
			{"type": 18, "label": "How many teams?", "component": {"type": 4, "custom_id": "count", "style": 1, "placeholder": "3", "max_length": 3}},
			{"type": 18, "label": "Region", "component": {"type": 21, "custom_id": "region", "options": [{"label": "Europe", "value": "eu", "default": true}, {"label": "North America", "value": "na"}]}},
			{"type": 18, "label": "Team captain", "description": "We send them the details.", "component": {"type": 5, "custom_id": "captain", "placeholder": "Choose someone"}},
			{"type": 18, "label": "Reminders", "component": {"type": 23, "custom_id": "remind", "default": true}}
		]
	}`)
}

func TestRespondToInteractionNoContent(t *testing.T) {
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		w.WriteHeader(http.StatusNoContent)
	})
	msg, err := c.RespondToInteraction(context.Background(), "int_1", InteractionResponse{Type: InteractionResponseDeferUpdate})
	if err != nil {
		t.Fatalf("RespondToInteraction: %v", err)
	}
	if msg != nil {
		t.Errorf("message = %+v, want nil for 204", msg)
	}
	reqs := ts.Requests()
	if len(reqs) != 1 {
		t.Fatalf("requests = %d, want 1", len(reqs))
	}
	assertJSONEqual(t, "defer_update body", reqs[0].Body, `{"type":"defer_update"}`)
}

func TestUpdateAndDeferInteraction(t *testing.T) {
	const updateJSON = `{"id":205,"channelId":100,"content":"Lobby created: 3 open spots.","embeds":[],"components":[],"attachments":[],"pinned":false,"createdAt":"2026-11-08 12:00:00","updatedAt":null,"replyToId":null,"author":{"id":321,"publicId":"104857600321","username":"orbit#0001","displayName":"Orbit","avatarUrl":"https://mooted.app/community-uploads/orbit.png","bot":1},"mentions":[],"mentionRoleIds":[]}`
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		switch n {
		case 1:
			writeJSON(w, http.StatusOK, updateJSON)
		default:
			writeJSON(w, http.StatusCreated, interactionReplyJSON)
		}
	})
	ctx := context.Background()
	msg, err := c.UpdateInteraction(ctx, "int_1", MessageContent{Content: "Lobby created: 3 open spots."})
	if err != nil {
		t.Fatalf("UpdateInteraction: %v", err)
	}
	if msg == nil || msg.ID != 205 || msg.Content != "Lobby created: 3 open spots." {
		t.Errorf("updated message = %+v", msg)
	}
	if err := c.DeferInteraction(ctx, "int_1", true); err != nil {
		t.Fatalf("DeferInteraction: %v", err)
	}
	reqs := ts.Requests()
	if len(reqs) != 2 {
		t.Fatalf("requests = %d, want 2", len(reqs))
	}
	assertJSONEqual(t, "update body", reqs[0].Body, `{"type":"update","content":"Lobby created: 3 open spots."}`)
	assertJSONEqual(t, "defer body", reqs[1].Body, `{"type":"defer","ephemeral":true}`)
}

func TestFollowUpsAndInteractionEdits(t *testing.T) {
	const followUpJSON = `{"id":1000000000002,"channelId":100,"content":"3 fill teams found.","embeds":[],"components":[],"attachments":[],"pinned":false,"createdAt":"2026-11-08 12:00:00","updatedAt":null,"replyToId":null,"author":{"id":321,"publicId":"104857600321","username":"orbit#0001","displayName":"Orbit","avatarUrl":"https://mooted.app/community-uploads/orbit.png","bot":1},"mentions":[],"mentionRoleIds":[],"ephemeral":true}`
	const followUpEditedJSON = `{"id":1000000000002,"channelId":100,"content":"4 fill teams found.","embeds":[],"components":[],"attachments":[],"pinned":false,"createdAt":"2026-11-08 12:00:00","updatedAt":null,"replyToId":null,"author":{"id":321,"publicId":"104857600321","username":"orbit#0001","displayName":"Orbit","avatarUrl":"https://mooted.app/community-uploads/orbit.png","bot":1},"mentions":[],"mentionRoleIds":[],"ephemeral":true}`
	const responseEditedJSON = `{"id":205,"channelId":100,"content":"Lobby created: 3 open spots.","embeds":[],"components":[],"attachments":[],"pinned":false,"createdAt":"2026-11-08 12:00:00","updatedAt":null,"replyToId":null,"author":{"id":321,"publicId":"104857600321","username":"orbit#0001","displayName":"Orbit","avatarUrl":"https://mooted.app/community-uploads/orbit.png","bot":1},"mentions":[],"mentionRoleIds":[]}`
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		switch n {
		case 1:
			writeJSON(w, http.StatusCreated, followUpJSON)
		case 2:
			writeJSON(w, http.StatusOK, followUpEditedJSON)
		case 3:
			writeJSON(w, http.StatusOK, responseEditedJSON)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	})
	ctx := context.Background()

	followUp, err := c.FollowUpInteraction(ctx, "int_1", ReplyOptions{Content: "3 fill teams found.", Ephemeral: true})
	if err != nil {
		t.Fatalf("FollowUpInteraction: %v", err)
	}
	if followUp == nil || followUp.ID != 1000000000002 || followUp.Content != "3 fill teams found." || !followUp.Ephemeral {
		t.Errorf("follow-up = %+v", followUp)
	}
	editedFollowUp, err := c.EditInteractionFollowUp(ctx, "int_1", 1000000000002, EditMessageOptions{Content: Some("4 fill teams found.")})
	if err != nil {
		t.Fatalf("EditInteractionFollowUp: %v", err)
	}
	if editedFollowUp.ID != 1000000000002 || editedFollowUp.Content != "4 fill teams found." {
		t.Errorf("edited follow-up = %+v", editedFollowUp)
	}
	editedResponse, err := c.EditInteractionResponse(ctx, "int_1", EditMessageOptions{Content: Some("Lobby created: 3 open spots.")})
	if err != nil {
		t.Fatalf("EditInteractionResponse: %v", err)
	}
	if editedResponse.ID != 205 || editedResponse.Content != "Lobby created: 3 open spots." {
		t.Errorf("edited response = %+v", editedResponse)
	}
	if err := c.DeleteInteractionResponse(ctx, "int_1"); err != nil {
		t.Fatalf("DeleteInteractionResponse: %v", err)
	}
	if err := c.DeleteInteractionFollowUp(ctx, "int_1", 1000000000002); err != nil {
		t.Fatalf("DeleteInteractionFollowUp: %v", err)
	}

	reqs := ts.Requests()
	if len(reqs) != 5 {
		t.Fatalf("requests = %d, want 5", len(reqs))
	}
	want := []string{
		"POST /interactions/int_1/followups",
		"PATCH /interactions/int_1/followups/1000000000002",
		"PATCH /interactions/int_1/response",
		"DELETE /interactions/int_1/response",
		"DELETE /interactions/int_1/followups/1000000000002",
	}
	for i, req := range reqs {
		if got := req.Method + " " + req.Path; got != want[i] {
			t.Errorf("request %d = %s, want %s", i, got, want[i])
		}
		assertBotAuth(t, req)
	}
	assertJSONEqual(t, "follow-up body", reqs[0].Body, `{"content":"3 fill teams found.","ephemeral":true}`)
	assertJSONEqual(t, "edit follow-up body", reqs[1].Body, `{"content":"4 fill teams found."}`)
	assertJSONEqual(t, "edit response body", reqs[2].Body, `{"content":"Lobby created: 3 open spots."}`)
}

func TestAutocompleteAndDeferUpdate(t *testing.T) {
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		w.WriteHeader(http.StatusNoContent)
	})
	ctx := context.Background()
	choices := []Choice{
		{Name: "Winter Cup", Value: "winter-cup"},
		{Name: "Winners Final", Value: "winners-final"},
	}
	if err := c.AutocompleteInteraction(ctx, "int_auto", choices); err != nil {
		t.Fatalf("AutocompleteInteraction: %v", err)
	}
	if err := c.DeferUpdateInteraction(ctx, "int_comp"); err != nil {
		t.Fatalf("DeferUpdateInteraction: %v", err)
	}
	reqs := ts.Requests()
	if len(reqs) != 2 {
		t.Fatalf("requests = %d, want 2", len(reqs))
	}
	assertJSONEqual(t, "autocomplete body", reqs[0].Body, `{
		"type": "autocomplete",
		"choices": [{"name": "Winter Cup", "value": "winter-cup"}, {"name": "Winners Final", "value": "winners-final"}]
	}`)
	assertJSONEqual(t, "defer update body", reqs[1].Body, `{"type":"defer_update"}`)
}

func TestInteractionLimitIsNotRetried(t *testing.T) {
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		w.Header().Set("Retry-After", "0.05")
		writeJSON(w, http.StatusTooManyRequests, `{"error":"More than 25 calls for this interaction.","code":"INTERACTION_LIMIT"}`)
	})
	msg, err := c.ReplyToInteraction(context.Background(), "int_1", ReplyOptions{Content: "hello"})
	if msg != nil {
		t.Errorf("message = %+v, want nil", msg)
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %v, want *APIError", err)
	}
	if apiErr.StatusCode != http.StatusTooManyRequests || apiErr.Code != "INTERACTION_LIMIT" {
		t.Errorf("APIError = %+v", apiErr)
	}
	if apiErr.RetryAfter != 50*time.Millisecond {
		t.Errorf("RetryAfter = %v, want 50ms", apiErr.RetryAfter)
	}
	if got := len(ts.Requests()); got != 1 {
		t.Errorf("requests = %d, want 1 (INTERACTION_LIMIT must not be retried)", got)
	}
}
