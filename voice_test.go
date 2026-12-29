package mooted

import (
	"context"
	"net/http"
	"testing"
)

func TestVoiceEndpoints(t *testing.T) {
	const voiceJSON = `{"voiceStates":[{"userId":123,"channelId":102,"muted":false,"deafened":true,"cameraOn":false,"sharingScreen":true}]}`
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		if req.Method == http.MethodGet {
			writeJSON(w, http.StatusOK, voiceJSON)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	ctx := context.Background()

	states, err := c.ListVoiceStates(ctx, 42)
	if err != nil {
		t.Fatalf("ListVoiceStates: %v", err)
	}
	if len(states) != 1 {
		t.Fatalf("voice states = %d, want 1", len(states))
	}
	state := states[0]
	if state.UserID != 123 || state.ChannelID != 102 || state.Muted || !state.Deafened || state.CameraOn || !state.SharingScreen {
		t.Errorf("voice state = %+v", state)
	}

	if err := c.MoveVoiceMember(ctx, 42, 123, 102); err != nil {
		t.Fatalf("MoveVoiceMember: %v", err)
	}
	if err := c.DisconnectVoiceMember(ctx, 42, 123); err != nil {
		t.Fatalf("DisconnectVoiceMember: %v", err)
	}

	reqs := ts.Requests()
	if len(reqs) != 3 {
		t.Fatalf("requests = %d, want 3", len(reqs))
	}
	if reqs[0].Method != http.MethodGet || reqs[0].Path != "/communities/42/voice-states" {
		t.Errorf("list request = %s %s", reqs[0].Method, reqs[0].Path)
	}
	for _, req := range reqs[1:] {
		if req.Method != http.MethodPatch || req.Path != "/communities/42/voice-states/123" {
			t.Errorf("voice update request = %s %s", req.Method, req.Path)
		}
	}
	for _, req := range reqs {
		assertBotAuth(t, req)
	}
	assertJSONEqual(t, "move voice body", reqs[1].Body, `{"channelId":102}`)
	assertJSONEqual(t, "disconnect voice body", reqs[2].Body, `{"channelId":null}`)
}
