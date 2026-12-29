package mooted

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

func TestBoolAcceptsBooleansAndNumbers(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{`true`, true},
		{`false`, false},
		{`1`, true},
		{`0`, false},
		{`null`, false},
	}
	for _, tc := range cases {
		var got Bool
		if err := json.Unmarshal([]byte(tc.in), &got); err != nil {
			t.Errorf("Unmarshal(%s): %v", tc.in, err)
			continue
		}
		if bool(got) != tc.want {
			t.Errorf("Unmarshal(%s) = %v, want %v", tc.in, bool(got), tc.want)
		}
	}
	var bad Bool
	if err := json.Unmarshal([]byte(`"maybe"`), &bad); err == nil {
		t.Error("Unmarshal(\"maybe\") should fail")
	}
}

func TestListAndSearchMembers(t *testing.T) {
	const memberJSON = `{
		"id": 123,
		"publicId": "104857600123",
		"username": "sam#1024",
		"displayName": "Sam",
		"avatarUrl": "https://mooted.app/community-uploads/sam.png",
		"bannerUrl": "https://mooted.app/community-uploads/sam-banner.png",
		"bot": 0,
		"joinedAt": "2026-11-08 12:00:00",
		"roleIds": [7, 9]
	}`
	const searchMemberJSON = `{
		"id": 123,
		"publicId": "104857600123",
		"username": "sam#1024",
		"displayName": "Sam",
		"avatarUrl": "https://mooted.app/community-uploads/sam.png",
		"bannerUrl": "https://mooted.app/community-uploads/sam-banner.png",
		"bot": 0,
		"nickname": null,
		"joinedAt": "2026-11-08 12:00:00",
		"roleIds": [7, 9],
		"owner": false,
		"permissions": ["viewChannel", "sendMessages"]
	}`
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		switch req.Path {
		case "/communities/42/members":
			writeJSON(w, http.StatusOK, `{"members":[`+memberJSON+`],"next":null}`)
		case "/communities/42/members/search":
			writeJSON(w, http.StatusOK, `{"members":[`+searchMemberJSON+`]}`)
		default:
			writeJSON(w, http.StatusNotFound, `{"error":"not found","code":"NOT_FOUND"}`)
		}
	})
	ctx := context.Background()

	page, err := c.ListMembers(ctx, 42, &ListMembersOptions{Limit: 50, After: 10})
	if err != nil {
		t.Fatalf("ListMembers: %v", err)
	}
	if len(page.Members) != 1 || page.Next != nil {
		t.Fatalf("members page = %+v", page)
	}
	member := page.Members[0]
	if member.ID != 123 || member.Username != "sam#1024" || member.DisplayName != "Sam" || bool(member.Bot) {
		t.Errorf("member = %+v", member)
	}
	if member.BannerURL != "https://mooted.app/community-uploads/sam-banner.png" {
		t.Errorf("member banner = %q", member.BannerURL)
	}
	if len(member.RoleIDs) != 2 || member.RoleIDs[0] != 7 || member.RoleIDs[1] != 9 {
		t.Errorf("member roles = %v", member.RoleIDs)
	}

	byIDs, err := c.ListMembers(ctx, 42, &ListMembersOptions{IDs: []string{"123", "104857600123"}})
	if err != nil {
		t.Fatalf("ListMembers by IDs: %v", err)
	}
	if len(byIDs.Members) != 1 {
		t.Errorf("members by IDs = %+v", byIDs)
	}

	found, err := c.SearchMembers(ctx, 42, "sam", 25)
	if err != nil {
		t.Fatalf("SearchMembers: %v", err)
	}
	if len(found) != 1 || found[0].ID != 123 || len(found[0].Permissions) != 2 || found[0].Owner {
		t.Errorf("search results = %+v", found)
	}

	reqs := ts.Requests()
	if len(reqs) != 3 {
		t.Fatalf("requests = %d, want 3", len(reqs))
	}
	if reqs[0].Query.Get("limit") != "50" || reqs[0].Query.Get("after") != "10" {
		t.Errorf("list query = %v", reqs[0].Query)
	}
	if reqs[1].Query.Get("ids") != "123,104857600123" || reqs[1].Query.Get("limit") != "" || reqs[1].Query.Get("after") != "" {
		t.Errorf("ids query = %v", reqs[1].Query)
	}
	if reqs[2].Query.Get("query") != "sam" || reqs[2].Query.Get("limit") != "25" {
		t.Errorf("search query = %v", reqs[2].Query)
	}
}

func TestGetMemberAndUser(t *testing.T) {
	const getMemberJSON = `{
		"id": 123,
		"publicId": "104857600123",
		"username": "sam#1024",
		"displayName": "Sam",
		"avatarUrl": "https://mooted.app/community-uploads/sam.png",
		"bannerUrl": "https://mooted.app/community-uploads/sam-banner.png",
		"bot": 0,
		"nickname": null,
		"joinedAt": "2026-11-08 12:00:00",
		"roleIds": [7, 9],
		"owner": false,
		"permissions": ["viewChannel", "sendMessages"]
	}`
	const userJSON = `{"id":123,"publicId":"104857600123","username":"sam#1024","displayName":"Sam","avatarUrl":"https://mooted.app/community-uploads/sam.png","bannerUrl":"https://mooted.app/community-uploads/sam-banner.png","bot":0}`
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		if req.Path == "/communities/42/members/104857600123" {
			writeJSON(w, http.StatusOK, getMemberJSON)
			return
		}
		writeJSON(w, http.StatusOK, userJSON)
	})
	ctx := context.Background()
	member, err := c.GetMember(ctx, 42, "104857600123")
	if err != nil {
		t.Fatalf("GetMember: %v", err)
	}
	if member.ID != 123 || member.Nickname != "" || member.Owner || len(member.Permissions) != 2 {
		t.Errorf("member = %+v", member)
	}
	user, err := c.GetUser(ctx, "123")
	if err != nil {
		t.Fatalf("GetUser: %v", err)
	}
	if user.ID != 123 || user.DisplayName != "Sam" || bool(user.Bot) {
		t.Errorf("user = %+v", user)
	}
	reqs := ts.Requests()
	if len(reqs) != 2 {
		t.Fatalf("requests = %d, want 2", len(reqs))
	}
	if reqs[0].Path != "/communities/42/members/104857600123" || reqs[1].Path != "/users/123" {
		t.Errorf("paths = %q, %q", reqs[0].Path, reqs[1].Path)
	}
}

func TestEditMember(t *testing.T) {
	const responseJSON = `{
		"id": 123,
		"publicId": "104857600123",
		"username": "sam#1024",
		"displayName": "Sam",
		"avatarUrl": "https://mooted.app/community-uploads/sam.png",
		"bannerUrl": "https://mooted.app/community-uploads/sam-banner.png",
		"bot": 0,
		"nickname": null,
		"joinedAt": "2026-11-08 12:00:00",
		"timeoutUntil": "2026-11-08T13:00:00.000Z",
		"roleIds": [7, 9],
		"owner": false,
		"permissions": ["viewChannel", "sendMessages"]
	}`
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		writeJSON(w, http.StatusOK, responseJSON)
	})
	ctx := context.Background()
	until := time.Date(2026, 11, 8, 13, 0, 0, 0, time.UTC)
	member, err := c.EditMember(ctx, 42, 123, EditMemberOptions{
		Nickname:     Some("Sammy"),
		TimeoutUntil: Some(until),
		Reason:       Some("Cool down"),
	})
	if err != nil {
		t.Fatalf("EditMember: %v", err)
	}
	if member.ID != 123 || member.TimeoutUntil != "2026-11-08T13:00:00.000Z" {
		t.Errorf("member = %+v", member)
	}
	if _, err := c.EditMember(ctx, 42, 123, EditMemberOptions{
		Nickname:     Null[string](),
		TimeoutUntil: Null[time.Time](),
	}); err != nil {
		t.Fatalf("EditMember clear: %v", err)
	}

	reqs := ts.Requests()
	if len(reqs) != 2 {
		t.Fatalf("requests = %d, want 2", len(reqs))
	}
	assertJSONEqual(t, "edit member body", reqs[0].Body, `{"nickname":"Sammy","timeoutUntil":"2026-11-08T13:00:00Z","reason":"Cool down"}`)
	assertJSONEqual(t, "clear member body", reqs[1].Body, `{"nickname":null,"timeoutUntil":null}`)
}

func TestModerationEndpoints(t *testing.T) {
	const banJSON = `{
		"userId": 123,
		"user": {"id": 123, "publicId": "104857600123", "username": "sam#1024", "displayName": "Sam", "avatarUrl": "https://mooted.app/community-uploads/sam.png", "bannerUrl": "https://mooted.app/community-uploads/sam-banner.png", "bot": 0},
		"reason": "Repeated spam",
		"moderatorId": 321,
		"createdAt": "2026-11-08 12:00:00"
	}`
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		switch req.Method + " " + req.Path {
		case "GET /communities/42/bans/123":
			writeJSON(w, http.StatusOK, banJSON)
		case "GET /communities/42/bans":
			writeJSON(w, http.StatusOK, `{"bans":[`+banJSON+`],"next":null}`)
		case "GET /communities/42/presences":
			writeJSON(w, http.StatusOK, `{"presences":[{"userId":123,"status":"online","activity":"Playing chess","online":true}],"next":null}`)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	})
	ctx := context.Background()
	if err := c.KickMember(ctx, 42, 123, "Spamming invites"); err != nil {
		t.Fatalf("KickMember: %v", err)
	}
	if err := c.BanMember(ctx, 42, 123, &BanOptions{Reason: "Repeated spam", DeleteMessageSeconds: 86400}); err != nil {
		t.Fatalf("BanMember: %v", err)
	}
	ban, err := c.GetBan(ctx, 42, 123)
	if err != nil {
		t.Fatalf("GetBan: %v", err)
	}
	if ban.UserID != 123 || ban.User.ID != 123 || ban.Reason != "Repeated spam" || ban.ModeratorID != 321 {
		t.Errorf("ban = %+v", ban)
	}
	bans, err := c.ListBans(ctx, 42, &PageOptions{Limit: 50})
	if err != nil {
		t.Fatalf("ListBans: %v", err)
	}
	if len(bans.Bans) != 1 || bans.Next != nil {
		t.Errorf("bans page = %+v", bans)
	}
	presences, err := c.ListPresences(ctx, 42, &PageOptions{Limit: 50})
	if err != nil {
		t.Fatalf("ListPresences: %v", err)
	}
	if len(presences.Presences) != 1 || presences.Presences[0].UserID != 123 || presences.Presences[0].Status != "online" || !presences.Presences[0].Online {
		t.Errorf("presences = %+v", presences)
	}
	if err := c.UnbanMember(ctx, 42, 123); err != nil {
		t.Fatalf("UnbanMember: %v", err)
	}

	reqs := ts.Requests()
	if len(reqs) != 6 {
		t.Fatalf("requests = %d, want 6", len(reqs))
	}
	want := []string{
		"DELETE /communities/42/members/123",
		"PUT /communities/42/bans/123",
		"GET /communities/42/bans/123",
		"GET /communities/42/bans",
		"GET /communities/42/presences",
		"DELETE /communities/42/bans/123",
	}
	for i, req := range reqs {
		if got := req.Method + " " + req.Path; got != want[i] {
			t.Errorf("request %d = %s, want %s", i, got, want[i])
		}
		assertBotAuth(t, req)
	}
	assertJSONEqual(t, "kick body", reqs[0].Body, `{"reason":"Spamming invites"}`)
	assertJSONEqual(t, "ban body", reqs[1].Body, `{"reason":"Repeated spam","deleteMessageSeconds":86400}`)
	if reqs[3].Query.Get("limit") != "50" || reqs[4].Query.Get("limit") != "50" {
		t.Errorf("page queries = %v, %v", reqs[3].Query, reqs[4].Query)
	}
}

func TestUserHelpers(t *testing.T) {
	user := User{
		ID:          123,
		PublicID:    "104857600123",
		Username:    "sam#1024",
		DisplayName: "Sam",
		Bot:         false,
	}
	if got := user.Name(); got != "Sam" {
		t.Errorf("Name() = %q, want Sam", got)
	}
	if got := user.Mention(); got != "<@123>" {
		t.Errorf("Mention() = %q, want <@123>", got)
	}
	if user.IsBot() {
		t.Error("IsBot() = true, want false")
	}

	user.DisplayName = ""
	if got := user.Name(); got != "sam#1024" {
		t.Errorf("Name() without display name = %q, want username", got)
	}
	user.ID = 0
	if got := user.Mention(); got != "<@104857600123>" {
		t.Errorf("Mention() without ID = %q, want public ID mention", got)
	}
	user.PublicID = ""
	if got := user.Mention(); got != "" {
		t.Errorf("Mention() with no IDs = %q, want empty", got)
	}

	bot := User{Bot: true}
	if !bot.IsBot() {
		t.Error("IsBot() = false, want true")
	}
}

func TestMemberHasPermission(t *testing.T) {
	member := Member{Permissions: []string{"viewChannel", "sendMessages"}}
	if !member.HasPermission("viewChannel") || !member.HasPermission("sendMessages") {
		t.Error("HasPermission returned false for held permissions")
	}
	if member.HasPermission("manageMessages") {
		t.Error("HasPermission returned true for a missing permission")
	}
	if member.HasPermission("") {
		t.Error("HasPermission returned true for an empty permission")
	}

	admin := Member{Permissions: []string{"viewChannel", "administrator"}}
	if !admin.HasPermission("manageMessages") || !admin.HasPermission("administrator") {
		t.Error("administrator should have every permission")
	}

	owner := Member{Owner: true}
	if !owner.HasPermission("manageCommunity") {
		t.Error("owner should have every permission")
	}
}
