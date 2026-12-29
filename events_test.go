package mooted

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

const communityEventJSON = `{
	"id": 15,
	"communityId": 42,
	"name": "Game night",
	"description": "Bring snacks.",
	"locationType": "voice",
	"channelId": 102,
	"location": "",
	"scheduledStart": "2027-01-08T19:00:00.000Z",
	"scheduledEnd": "2027-01-08T21:00:00.000Z",
	"frequency": "weekly",
	"status": "scheduled",
	"creatorId": 321,
	"interestedCount": 0,
	"createdAt": "2026-12-27 12:00:00",
	"updatedAt": "2026-12-27 12:00:00"
}`

func TestCommunityEventEndpoints(t *testing.T) {
	const activeEventJSON = `{
		"id": 15,
		"communityId": 42,
		"name": "Game night 2",
		"description": "Bring snacks.",
		"locationType": "voice",
		"channelId": 102,
		"location": "",
		"scheduledStart": "2027-01-08T19:00:00.000Z",
		"scheduledEnd": null,
		"frequency": "weekly",
		"status": "active",
		"creatorId": 321,
		"interestedCount": 0,
		"createdAt": "2026-12-27 12:00:00",
		"updatedAt": "2026-12-27 12:00:00"
	}`
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		switch req.Method + " " + req.Path {
		case "GET /communities/42/events":
			writeJSON(w, http.StatusOK, `{"events":[`+communityEventJSON+`]}`)
		case "POST /communities/42/events":
			writeJSON(w, http.StatusCreated, communityEventJSON)
		case "GET /communities/42/events/15":
			writeJSON(w, http.StatusOK, communityEventJSON)
		case "PATCH /communities/42/events/15":
			writeJSON(w, http.StatusOK, activeEventJSON)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	})
	ctx := context.Background()

	events, err := c.ListCommunityEvents(ctx, 42)
	if err != nil {
		t.Fatalf("ListCommunityEvents: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("events = %d, want 1", len(events))
	}
	event := events[0]
	if event.ID != 15 || event.CommunityID != 42 || event.Name != "Game night" || event.Description != "Bring snacks." {
		t.Errorf("event = %+v", event)
	}
	if event.LocationType != CommunityEventLocationVoice || event.ChannelID == nil || *event.ChannelID != 102 || event.Location != "" {
		t.Errorf("event location = %+v", event)
	}
	if event.ScheduledStart != "2027-01-08T19:00:00.000Z" || event.ScheduledEnd == nil || *event.ScheduledEnd != "2027-01-08T21:00:00.000Z" {
		t.Errorf("event times = %+v", event)
	}
	if event.Frequency != CommunityEventFrequencyWeekly || event.Status != CommunityEventStatusScheduled || event.CreatorID != 321 || event.InterestedCount != 0 || event.CreatedAt != "2026-12-27 12:00:00" || event.UpdatedAt != "2026-12-27 12:00:00" {
		t.Errorf("event metadata = %+v", event)
	}

	created, err := c.CreateCommunityEvent(ctx, 42, CreateCommunityEventOptions{
		Name:           "Game night",
		Description:    "Bring snacks.",
		ChannelID:      Ptr(int64(102)),
		ScheduledStart: "2027-01-08T19:00:00.000Z",
		ScheduledEnd:   Ptr("2027-01-08T21:00:00.000Z"),
		Frequency:      CommunityEventFrequencyWeekly,
	})
	if err != nil {
		t.Fatalf("CreateCommunityEvent: %v", err)
	}
	if created.ID != 15 || created.Name != "Game night" || created.ChannelID == nil || *created.ChannelID != 102 {
		t.Errorf("created event = %+v", created)
	}

	got, err := c.GetCommunityEvent(ctx, 42, 15)
	if err != nil {
		t.Fatalf("GetCommunityEvent: %v", err)
	}
	if got.ID != 15 || got.Name != "Game night" {
		t.Errorf("got event = %+v", got)
	}

	edited, err := c.EditCommunityEvent(ctx, 42, 15, EditCommunityEventOptions{
		Name:         Some("Game night 2"),
		ScheduledEnd: Null[string](),
		Status:       Some(CommunityEventStatusActive),
	})
	if err != nil {
		t.Fatalf("EditCommunityEvent: %v", err)
	}
	if edited.ID != 15 || edited.Name != "Game night 2" || edited.Status != CommunityEventStatusActive || edited.ScheduledEnd != nil {
		t.Errorf("edited event = %+v", edited)
	}

	if err := c.DeleteCommunityEvent(ctx, 42, 15); err != nil {
		t.Fatalf("DeleteCommunityEvent: %v", err)
	}

	reqs := ts.Requests()
	if len(reqs) != 5 {
		t.Fatalf("requests = %d, want 5", len(reqs))
	}
	want := []string{
		"GET /communities/42/events",
		"POST /communities/42/events",
		"GET /communities/42/events/15",
		"PATCH /communities/42/events/15",
		"DELETE /communities/42/events/15",
	}
	for i, req := range reqs {
		if got := req.Method + " " + req.Path; got != want[i] {
			t.Errorf("request %d = %s, want %s", i, got, want[i])
		}
		assertBotAuth(t, req)
	}
	assertJSONEqual(t, "create event body", reqs[1].Body, `{
		"name": "Game night",
		"description": "Bring snacks.",
		"channelId": 102,
		"scheduledStart": "2027-01-08T19:00:00.000Z",
		"scheduledEnd": "2027-01-08T21:00:00.000Z",
		"frequency": "weekly"
	}`)
	assertJSONEqual(t, "edit event body", reqs[3].Body, `{
		"name": "Game night 2",
		"scheduledEnd": null,
		"status": "active"
	}`)
}

func TestCommunityEventOptionsJSON(t *testing.T) {
	raw, err := json.Marshal(CreateCommunityEventOptions{
		Name:           "External meetup",
		Description:    "Meet us",
		LocationType:   CommunityEventLocationExternal,
		Location:       "https://example.com/meet",
		ScheduledStart: "2027-01-08T19:00:00.000Z",
	})
	if err != nil {
		t.Fatal(err)
	}
	assertJSONEqual(t, "external event options", raw, `{
		"name": "External meetup",
		"description": "Meet us",
		"locationType": "external",
		"location": "https://example.com/meet",
		"scheduledStart": "2027-01-08T19:00:00.000Z"
	}`)

	raw, err = json.Marshal(EditCommunityEventOptions{})
	if err != nil {
		t.Fatal(err)
	}
	assertJSONEqual(t, "zero edit event options", raw, `{}`)

	var external CommunityEvent
	if err := json.Unmarshal([]byte(`{"id":16,"communityId":42,"name":"External","locationType":"external","channelId":null,"location":"https://example.com","scheduledStart":"2027-01-08T19:00:00.000Z","scheduledEnd":null,"frequency":"none","status":"scheduled"}`), &external); err != nil {
		t.Fatalf("unmarshal external event: %v", err)
	}
	if external.ChannelID != nil || external.ScheduledEnd != nil || external.LocationType != CommunityEventLocationExternal || external.Location != "https://example.com" {
		t.Errorf("external event = %+v", external)
	}
}
