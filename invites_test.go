package mooted

import (
	"context"
	"net/http"
	"testing"
)

func TestInviteEndpoints(t *testing.T) {
	const createJSON = `{"code":"k3J9xQ2mP0aZ8bVc","communityId":42,"channelId":100,"maxUses":10,"expiresAt":"2026-11-09T12:00:00.000Z"}`
	const listJSON = `{"invites":[
		{"code":"k3J9xQ2mP0aZ8bVc","communityId":42,"channelId":100,"creatorId":321,"uses":3,"maxUses":10,"expiresAt":"2026-11-09T12:00:00.000Z","createdAt":"2026-11-08 12:00:00"},
		{"code":"never-expires","communityId":42,"channelId":100,"creatorId":321,"uses":0,"maxUses":0,"expiresAt":"","createdAt":"2026-11-08 12:00:00"}
	]}`
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		switch req.Method + " " + req.Path {
		case "POST /communities/42/invites":
			writeJSON(w, http.StatusCreated, createJSON)
		case "GET /communities/42/invites":
			writeJSON(w, http.StatusOK, listJSON)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	})
	ctx := context.Background()

	invite, err := c.CreateInvite(ctx, 42, CreateInviteOptions{ChannelID: 100, MaxUses: 10, ExpiresIn: Ptr(86400)})
	if err != nil {
		t.Fatalf("CreateInvite: %v", err)
	}
	if invite.Code != "k3J9xQ2mP0aZ8bVc" || invite.CommunityID != 42 || invite.ChannelID != 100 || invite.MaxUses != 10 || invite.ExpiresAt != "2026-11-09T12:00:00.000Z" {
		t.Errorf("invite = %+v", invite)
	}

	never, err := c.CreateInvite(ctx, 42, CreateInviteOptions{ChannelID: 100, ExpiresIn: Ptr(0)})
	if err != nil {
		t.Fatalf("CreateInvite never: %v", err)
	}
	if never.Code == "" {
		t.Errorf("never-expiring invite code is empty")
	}

	invites, err := c.ListInvites(ctx, 42)
	if err != nil {
		t.Fatalf("ListInvites: %v", err)
	}
	if len(invites) != 2 {
		t.Fatalf("invites = %d, want 2", len(invites))
	}
	if invites[0].Code != "k3J9xQ2mP0aZ8bVc" || invites[0].CreatorID != 321 || invites[0].Uses != 3 || invites[0].MaxUses != 10 || invites[0].CreatedAt != "2026-11-08 12:00:00" {
		t.Errorf("first invite = %+v", invites[0])
	}
	if invites[1].ExpiresAt != "" || invites[1].MaxUses != 0 {
		t.Errorf("never-expiring invite = %+v", invites[1])
	}

	if err := c.DeleteInvite(ctx, 42, "k3J9xQ2mP0aZ8bVc"); err != nil {
		t.Fatalf("DeleteInvite: %v", err)
	}

	reqs := ts.Requests()
	if len(reqs) != 4 {
		t.Fatalf("requests = %d, want 4", len(reqs))
	}
	want := []string{
		"POST /communities/42/invites",
		"POST /communities/42/invites",
		"GET /communities/42/invites",
		"DELETE /communities/42/invites/k3J9xQ2mP0aZ8bVc",
	}
	for i, req := range reqs {
		if got := req.Method + " " + req.Path; got != want[i] {
			t.Errorf("request %d = %s, want %s", i, got, want[i])
		}
		assertBotAuth(t, req)
	}
	assertJSONEqual(t, "create invite body", reqs[0].Body, `{"channelId":100,"maxUses":10,"expiresIn":86400}`)
	assertJSONEqual(t, "never-expiring invite body", reqs[1].Body, `{"channelId":100,"expiresIn":0}`)
}
