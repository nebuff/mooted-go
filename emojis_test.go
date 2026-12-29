package mooted

import (
	"context"
	"net/http"
	"testing"
)

func TestEmojiEndpoints(t *testing.T) {
	const emojiJSON = `{"id":31,"name":"party_cat","imageUrl":"https://mooted.app/community-uploads/party-cat.gif","creatorId":321,"createdAt":"2026-12-27 12:00:00","mention":":42_party_cat:"}`
	const renamedJSON = `{"id":31,"name":"happy_cat","imageUrl":"https://mooted.app/community-uploads/party-cat.gif","creatorId":321,"createdAt":"2026-12-27 12:00:00","mention":":42_happy_cat:"}`
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		switch req.Method + " " + req.Path {
		case "GET /communities/42/emojis":
			writeJSON(w, http.StatusOK, `{"emojis":[`+emojiJSON+`]}`)
		case "POST /communities/42/emojis":
			writeJSON(w, http.StatusCreated, emojiJSON)
		case "PATCH /communities/42/emojis/31":
			writeJSON(w, http.StatusOK, renamedJSON)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	})
	ctx := context.Background()

	emojis, err := c.ListEmojis(ctx, 42)
	if err != nil {
		t.Fatalf("ListEmojis: %v", err)
	}
	if len(emojis) != 1 {
		t.Fatalf("emojis = %d, want 1", len(emojis))
	}
	emoji := emojis[0]
	if emoji.ID != 31 || emoji.Name != "party_cat" || emoji.ImageURL != "https://mooted.app/community-uploads/party-cat.gif" || emoji.CreatorID != 321 || emoji.CreatedAt != "2026-12-27 12:00:00" || emoji.Mention != ":42_party_cat:" {
		t.Errorf("emoji = %+v", emoji)
	}

	added, err := c.AddEmoji(ctx, 42, AddEmojiOptions{Name: "party_cat", Image: "data:image/png;base64,AAAA"})
	if err != nil {
		t.Fatalf("AddEmoji: %v", err)
	}
	if added.ID != 31 || added.Name != "party_cat" || added.Mention != ":42_party_cat:" {
		t.Errorf("added emoji = %+v", added)
	}

	renamed, err := c.RenameEmoji(ctx, 42, 31, "happy_cat")
	if err != nil {
		t.Fatalf("RenameEmoji: %v", err)
	}
	if renamed.ID != 31 || renamed.Name != "happy_cat" || renamed.Mention != ":42_happy_cat:" {
		t.Errorf("renamed emoji = %+v", renamed)
	}

	if err := c.DeleteEmoji(ctx, 42, 31); err != nil {
		t.Fatalf("DeleteEmoji: %v", err)
	}

	reqs := ts.Requests()
	if len(reqs) != 4 {
		t.Fatalf("requests = %d, want 4", len(reqs))
	}
	want := []string{
		"GET /communities/42/emojis",
		"POST /communities/42/emojis",
		"PATCH /communities/42/emojis/31",
		"DELETE /communities/42/emojis/31",
	}
	for i, req := range reqs {
		if got := req.Method + " " + req.Path; got != want[i] {
			t.Errorf("request %d = %s, want %s", i, got, want[i])
		}
		assertBotAuth(t, req)
	}
	assertJSONEqual(t, "add emoji body", reqs[1].Body, `{"name":"party_cat","image":"data:image/png;base64,AAAA"}`)
	assertJSONEqual(t, "rename emoji body", reqs[2].Body, `{"name":"happy_cat"}`)
}
