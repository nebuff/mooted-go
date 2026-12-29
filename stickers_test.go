package mooted

import (
	"context"
	"net/http"
	"testing"
)

func TestListStickers(t *testing.T) {
	const stickersJSON = `{"stickers":[{"id":32,"name":"gg","imageUrl":"https://mooted.app/community-uploads/gg.webp","creatorId":123,"createdAt":"2026-12-27 12:00:00"}]}`
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		writeJSON(w, http.StatusOK, stickersJSON)
	})
	stickers, err := c.ListStickers(context.Background(), 42)
	if err != nil {
		t.Fatalf("ListStickers: %v", err)
	}
	if len(stickers) != 1 {
		t.Fatalf("stickers = %d, want 1", len(stickers))
	}
	sticker := stickers[0]
	if sticker.ID != 32 || sticker.Name != "gg" || sticker.ImageURL != "https://mooted.app/community-uploads/gg.webp" || sticker.CreatorID != 123 || sticker.CreatedAt != "2026-12-27 12:00:00" {
		t.Errorf("sticker = %+v", sticker)
	}
	reqs := ts.Requests()
	if len(reqs) != 1 || reqs[0].Method != http.MethodGet || reqs[0].Path != "/communities/42/stickers" {
		t.Fatalf("requests = %+v", reqs)
	}
	assertBotAuth(t, reqs[0])
}
