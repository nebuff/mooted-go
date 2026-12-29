package mooted

import (
	"context"
	"net/http"
	"testing"
)

func TestListAuditLog(t *testing.T) {
	const entriesJSON = `{"entries":[{"id":9,"actorId":321,"action":"CHANNEL_CREATE","target":"101","details":"Bot API","createdAt":"2026-11-08 12:00:00"}]}`
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		writeJSON(w, http.StatusOK, entriesJSON)
	})
	ctx := context.Background()

	entries, err := c.ListAuditLog(ctx, 42, &BeforeOptions{Limit: 10, Before: 20})
	if err != nil {
		t.Fatalf("ListAuditLog: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("entries = %d, want 1", len(entries))
	}
	entry := entries[0]
	if entry.ID != 9 || entry.ActorID != 321 || entry.Action != "CHANNEL_CREATE" || entry.Target != "101" || entry.Details != "Bot API" || entry.CreatedAt != "2026-11-08 12:00:00" {
		t.Errorf("entry = %+v", entry)
	}

	if _, err := c.ListAuditLog(ctx, 42, nil); err != nil {
		t.Fatalf("ListAuditLog nil options: %v", err)
	}

	reqs := ts.Requests()
	if len(reqs) != 2 {
		t.Fatalf("requests = %d, want 2", len(reqs))
	}
	for i, req := range reqs {
		if req.Method != http.MethodGet || req.Path != "/communities/42/audit-log" {
			t.Errorf("request %d = %s %s", i, req.Method, req.Path)
		}
		assertBotAuth(t, req)
	}
	if got := reqs[0].Query.Get("limit"); got != "10" {
		t.Errorf("limit = %q, want 10", got)
	}
	if got := reqs[0].Query.Get("before"); got != "20" {
		t.Errorf("before = %q, want 20", got)
	}
	if len(reqs[1].Query) != 0 {
		t.Errorf("nil options query = %v, want empty", reqs[1].Query)
	}
}
