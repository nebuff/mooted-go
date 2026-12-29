package mooted

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"
)

func liveTestClient(t *testing.T) *Client {
	t.Helper()
	token := os.Getenv("MOOTED_BOT_TOKEN")
	base := os.Getenv("MOOTED_API_BASE")
	if token == "" || base == "" {
		t.Skip("live tests need MOOTED_BOT_TOKEN and MOOTED_API_BASE")
	}
	return New(token, WithBaseURL(base), WithUserAgent("mooted-go-live-test"))
}

func TestLiveGetCurrentBot(t *testing.T) {
	client := liveTestClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	me, err := client.GetCurrentBot(ctx)
	if err != nil {
		t.Fatalf("GetCurrentBot: %v", err)
	}
	if me.ID <= 0 || me.Username == "" || me.DisplayName == "" || !bool(me.Bot) {
		t.Fatalf("unexpected bot user: %+v", me)
	}
}

func TestLiveDiscovery(t *testing.T) {
	client := liveTestClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	discovery, err := client.Discovery(ctx)
	if err != nil {
		t.Fatalf("Discovery: %v", err)
	}
	if discovery.Name == "" || discovery.Version == "" || discovery.BaseURL == "" {
		t.Fatalf("unexpected discovery response: %+v", discovery)
	}
}

func TestLiveListCommunities(t *testing.T) {
	client := liveTestClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	communities, err := client.ListCommunities(ctx)
	if err != nil {
		t.Fatalf("ListCommunities: %v", err)
	}
	for _, community := range communities {
		if community.CommunityID <= 0 || community.Name == "" {
			t.Fatalf("unexpected community: %+v", community)
		}
	}
}

func TestLiveListCommands(t *testing.T) {
	client := liveTestClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	commands, err := client.ListCommands(ctx)
	if err != nil {
		t.Fatalf("ListCommands: %v", err)
	}
	for _, command := range commands {
		if command.Name == "" || command.Description == "" {
			t.Fatalf("unexpected command: %+v", command)
		}
	}
}

func TestLiveGatewayInfoAndPoll(t *testing.T) {
	client := liveTestClient(t)
	gw := client.Gateway()

	infoCtx, cancelInfo := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelInfo()
	info, err := gw.Info(infoCtx)
	if err != nil {
		t.Fatalf("Gateway.Info: %v", err)
	}
	if info.Transport != "long-poll" || info.EventsURL == "" || info.Bot.UserID <= 0 {
		t.Fatalf("unexpected gateway info: %+v", info)
	}

	pollCtx, cancelPoll := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancelPoll()
	batch, err := gw.Poll(pollCtx, info.Cursor)
	if err != nil {
		t.Fatalf("Gateway.Poll: %v", err)
	}
	if batch.Cursor < info.Cursor {
		t.Fatalf("cursor moved backwards: got %d, started at %d", batch.Cursor, info.Cursor)
	}
	for _, event := range batch.Events {
		if event.ID <= 0 || event.Type == "" {
			t.Fatalf("unexpected event: %+v", event)
		}
	}
}

func TestLiveInvalidToken(t *testing.T) {
	base := os.Getenv("MOOTED_API_BASE")
	if os.Getenv("MOOTED_BOT_TOKEN") == "" || base == "" {
		t.Skip("live tests need MOOTED_BOT_TOKEN and MOOTED_API_BASE")
	}
	client := New("mbot_invalid_token", WithBaseURL(base), WithUserAgent("mooted-go-live-test"))
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	_, err := client.GetCurrentBot(ctx)
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %v, want *APIError", err)
	}
	if apiErr.StatusCode != 401 || apiErr.Code != "INVALID_TOKEN" {
		t.Fatalf("APIError = %+v, want 401 INVALID_TOKEN", apiErr)
	}
}
