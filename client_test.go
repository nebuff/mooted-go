package mooted

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

const botUserJSON = `{
  "id": 321,
  "applicationId": "65f0c2a1b3d4e5f601234567",
  "username": "orbit#0001",
  "displayName": "Orbit",
  "publicId": "104857600321",
  "avatarUrl": "https://mooted.app/community-uploads/orbit.png",
  "bannerUrl": "",
  "bot": true
}`

type recordedRequest struct {
	Method      string
	Path        string
	EscapedPath string
	Query       url.Values
	Header      http.Header
	Body        []byte
}

type testServer struct {
	*httptest.Server
	mu       sync.Mutex
	requests []recordedRequest
}

func newTestServer(t *testing.T, responder func(w http.ResponseWriter, req recordedRequest, n int)) (*testServer, *Client) {
	t.Helper()
	ts := &testServer{}
	ts.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		rec := recordedRequest{
			Method:      r.Method,
			Path:        r.URL.Path,
			EscapedPath: r.URL.EscapedPath(),
			Query:       r.URL.Query(),
			Header:      r.Header.Clone(),
			Body:        body,
		}
		ts.mu.Lock()
		ts.requests = append(ts.requests, rec)
		n := len(ts.requests)
		ts.mu.Unlock()
		responder(w, rec, n)
	}))
	t.Cleanup(ts.Close)
	return ts, New("test-token", WithBaseURL(ts.URL))
}

func (ts *testServer) Requests() []recordedRequest {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	out := make([]recordedRequest, len(ts.requests))
	copy(out, ts.requests)
	return out
}

func writeJSON(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, body)
}

func assertJSONEqual(t *testing.T, label string, got []byte, want string) {
	t.Helper()
	var g, w any
	if err := json.Unmarshal(got, &g); err != nil {
		t.Fatalf("%s: invalid JSON %q: %v", label, string(got), err)
	}
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatalf("%s: invalid expected JSON: %v", label, err)
	}
	if !reflect.DeepEqual(g, w) {
		t.Errorf("%s = %s, want %s", label, string(got), want)
	}
}

func assertBotAuth(t *testing.T, req recordedRequest) {
	t.Helper()
	if got := req.Header.Get("Authorization"); got != "Bot test-token" {
		t.Errorf("Authorization = %q, want %q", got, "Bot test-token")
	}
}

func TestNewDefaultsAndOptions(t *testing.T) {
	c := New("token")
	if c.baseURL != DefaultBaseURL {
		t.Errorf("baseURL = %q, want %q", c.baseURL, DefaultBaseURL)
	}
	if c.userAgent != DefaultUserAgent {
		t.Errorf("userAgent = %q, want %q", c.userAgent, DefaultUserAgent)
	}
	if c.httpClient == nil {
		t.Fatal("httpClient is nil")
	}
	if c.limiter == nil || c.limiter.limit != DefaultRateLimit {
		t.Fatalf("limiter = %+v, want default limit %d", c.limiter, DefaultRateLimit)
	}

	hc := &http.Client{Timeout: 2 * time.Second}
	custom := New("token",
		WithBaseURL(" https://example.test/api/v1/ "),
		WithHTTPClient(hc),
		WithUserAgent("my-agent/2"),
	)
	if custom.baseURL != "https://example.test/api/v1" {
		t.Errorf("custom baseURL = %q", custom.baseURL)
	}
	if custom.httpClient != hc {
		t.Error("custom httpClient was not used")
	}
	if custom.userAgent != "my-agent/2" {
		t.Errorf("custom userAgent = %q", custom.userAgent)
	}
}

func TestGetCurrentBot(t *testing.T) {
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		writeJSON(w, http.StatusOK, botUserJSON)
	})
	me, err := c.GetCurrentBot(context.Background())
	if err != nil {
		t.Fatalf("GetCurrentBot: %v", err)
	}
	if me.ID != 321 || me.Username != "orbit#0001" || me.DisplayName != "Orbit" {
		t.Errorf("bot = %+v", me)
	}
	if me.PublicID != "104857600321" || !bool(me.Bot) {
		t.Errorf("bot public ID or flag = %+v", me)
	}
	if me.AvatarURL != "https://mooted.app/community-uploads/orbit.png" || me.BannerURL != "" {
		t.Errorf("bot URLs = %+v", me)
	}

	reqs := ts.Requests()
	if len(reqs) != 1 {
		t.Fatalf("requests = %d, want 1", len(reqs))
	}
	req := reqs[0]
	if req.Method != http.MethodGet || req.Path != "/users/@me" {
		t.Errorf("request = %s %s", req.Method, req.Path)
	}
	assertBotAuth(t, req)
	if got := req.Header.Get("User-Agent"); got != DefaultUserAgent {
		t.Errorf("User-Agent = %q, want %q", got, DefaultUserAgent)
	}
	if got := req.Header.Get("Accept"); got != "application/json" {
		t.Errorf("Accept = %q", got)
	}
}

func TestAPIError(t *testing.T) {
	t.Run("json error", func(t *testing.T) {
		_, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
			writeJSON(w, http.StatusNotFound, `{"error":"Message not found in this channel.","code":"NOT_FOUND"}`)
		})
		_, err := c.GetMessage(context.Background(), 100, 999)
		if err == nil {
			t.Fatal("expected an error")
		}
		var apiErr *APIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("error type = %T, want *APIError", err)
		}
		if apiErr.StatusCode != http.StatusNotFound || apiErr.Code != "NOT_FOUND" {
			t.Errorf("APIError = %+v", apiErr)
		}
		if apiErr.Message != "Message not found in this channel." {
			t.Errorf("Message = %q", apiErr.Message)
		}
		if apiErr.RetryAfter != 0 {
			t.Errorf("RetryAfter = %v, want 0", apiErr.RetryAfter)
		}
		if !strings.Contains(apiErr.Error(), "NOT_FOUND") || !strings.Contains(apiErr.Error(), "404") {
			t.Errorf("Error() = %q", apiErr.Error())
		}
	})

	t.Run("non-json error", func(t *testing.T) {
		_, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
			w.WriteHeader(http.StatusBadGateway)
			_, _ = io.WriteString(w, "bad gateway")
		})
		_, err := c.GetCurrentBot(context.Background())
		var apiErr *APIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("error = %v, want *APIError", err)
		}
		if apiErr.StatusCode != http.StatusBadGateway || apiErr.Code != "" || apiErr.Message != "bad gateway" {
			t.Errorf("APIError = %+v", apiErr)
		}
	})
}

func TestRateLimitRetryAfterHeader(t *testing.T) {
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		if n == 1 {
			w.Header().Set("Retry-After", "0.05")
			writeJSON(w, http.StatusTooManyRequests, `{"error":"REST budget exceeded."}`)
			return
		}
		writeJSON(w, http.StatusOK, botUserJSON)
	})
	start := time.Now()
	me, err := c.GetCurrentBot(context.Background())
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("GetCurrentBot: %v", err)
	}
	if me.ID != 321 {
		t.Errorf("bot ID = %d, want 321", me.ID)
	}
	if elapsed < 40*time.Millisecond {
		t.Errorf("retry waited %v, want about 50ms", elapsed)
	}
	reqs := ts.Requests()
	if len(reqs) != 2 {
		t.Fatalf("requests = %d, want 2", len(reqs))
	}
	for _, req := range reqs {
		assertBotAuth(t, req)
	}
}

func TestRateLimitRetryAfterBody(t *testing.T) {
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		if n == 1 {
			writeJSON(w, http.StatusTooManyRequests, `{"error":"Slow down.","retryAfter":0.05}`)
			return
		}
		writeJSON(w, http.StatusOK, botUserJSON)
	})
	start := time.Now()
	if _, err := c.GetCurrentBot(context.Background()); err != nil {
		t.Fatalf("GetCurrentBot: %v", err)
	}
	if elapsed := time.Since(start); elapsed < 40*time.Millisecond {
		t.Errorf("retry waited %v, want about 50ms", elapsed)
	}
	if got := len(ts.Requests()); got != 2 {
		t.Fatalf("requests = %d, want 2", got)
	}
}

func TestRateLimitHeadersPause(t *testing.T) {
	resetUnix := time.Now().Add(2 * time.Second).Unix()
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		if n == 1 {
			w.Header().Set("X-RateLimit-Limit", "120")
			w.Header().Set("X-RateLimit-Remaining", "0")
			w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(resetUnix, 10))
		}
		writeJSON(w, http.StatusOK, botUserJSON)
	})
	if _, err := c.GetCurrentBot(context.Background()); err != nil {
		t.Fatalf("first GetCurrentBot: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := c.GetCurrentBot(ctx)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("second GetCurrentBot error = %v, want context.DeadlineExceeded", err)
	}
	if elapsed := time.Since(start); elapsed > 1500*time.Millisecond {
		t.Errorf("wait took %v; it should stop at the context deadline", elapsed)
	}
	if got := len(ts.Requests()); got != 1 {
		t.Errorf("requests reaching server = %d, want 1 while the client waits", got)
	}
}

func TestRateLimiterWaitsForReset(t *testing.T) {
	l := newRateLimiter(2)
	ctx := context.Background()
	if err := l.wait(ctx); err != nil {
		t.Fatalf("first wait: %v", err)
	}
	if err := l.wait(ctx); err != nil {
		t.Fatalf("second wait: %v", err)
	}
	l.mu.Lock()
	l.reset = time.Now().Add(60 * time.Millisecond)
	l.mu.Unlock()

	start := time.Now()
	if err := l.wait(ctx); err != nil {
		t.Fatalf("third wait: %v", err)
	}
	if elapsed := time.Since(start); elapsed < 50*time.Millisecond {
		t.Errorf("wait = %v, want at least 50ms until reset", elapsed)
	}
}

func TestRateLimiterIgnoresInteractionScope(t *testing.T) {
	l := newRateLimiter(120)
	l.update(http.Header{
		"X-Ratelimit-Scope":     []string{"interaction"},
		"X-Ratelimit-Remaining": []string{"0"},
		"X-Ratelimit-Reset":     []string{strconv.FormatInt(time.Now().Add(time.Hour).Unix(), 10)},
	})
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if err := l.wait(ctx); err != nil {
		t.Fatalf("wait after interaction headers: %v", err)
	}
}

func TestOptionalAndPtrJSON(t *testing.T) {
	type payload struct {
		A Optional[string]  `json:"a,omitzero"`
		B Optional[string]  `json:"b,omitzero"`
		C Optional[int]     `json:"c,omitzero"`
		D Optional[[]int64] `json:"d,omitzero"`
		E *int64            `json:"e,omitempty"`
	}
	zero, err := json.Marshal(payload{})
	if err != nil {
		t.Fatal(err)
	}
	assertJSONEqual(t, "zero payload", zero, `{}`)

	set, err := json.Marshal(payload{
		A: Some("x"),
		B: Null[string](),
		C: Some(0),
		D: Some([]int64{}),
		E: Ptr(int64(7)),
	})
	if err != nil {
		t.Fatal(err)
	}
	assertJSONEqual(t, "set payload", set, `{"a":"x","b":null,"c":0,"d":[],"e":7}`)
}

func TestSetPresence(t *testing.T) {
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		w.WriteHeader(http.StatusNoContent)
	})
	ctx := context.Background()
	if err := c.SetPresence(ctx, PresenceDND, ""); err != nil {
		t.Fatalf("SetPresence dnd: %v", err)
	}
	if err := c.SetPresence(ctx, "", "Helping with tickets"); err != nil {
		t.Fatalf("SetPresence default: %v", err)
	}
	reqs := ts.Requests()
	if len(reqs) != 2 {
		t.Fatalf("requests = %d, want 2", len(reqs))
	}
	for i, req := range reqs {
		if req.Method != http.MethodPatch || req.Path != "/presence" {
			t.Errorf("request %d = %s %s", i, req.Method, req.Path)
		}
		assertBotAuth(t, req)
	}
	assertJSONEqual(t, "dnd body", reqs[0].Body, `{"status":"dnd","activity":""}`)
	assertJSONEqual(t, "default body", reqs[1].Body, `{"status":"online","activity":"Helping with tickets"}`)
}

func TestCommunityEndpoints(t *testing.T) {
	const checkinJSON = `{"id":321,"publicId":"104857600321","username":"orbit#0001","displayName":"Orbit","avatarUrl":"https://mooted.app/community-uploads/orbit.png","bot":1,"roleIds":[12],"nickname":null,"joinedAt":"2026-11-08 12:00:00","owner":false,"permissions":["viewChannel","sendMessages"]}`
	const profileJSON = `{"id":321,"publicId":"104857600321","username":"orbit#0001","displayName":"Orbit","avatarUrl":"https://mooted.app/community-uploads/orbit.png","bot":1,"roleIds":[12],"nickname":"Dropmark","joinedAt":"2026-11-08 12:00:00","owner":false,"permissions":["viewChannel","sendMessages"],"bio":"Scrims and drop maps","bannerUrl":""}`

	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		switch req.Method + " " + req.Path {
		case "GET /communities":
			writeJSON(w, http.StatusOK, `{"communities":[{"communityId":42,"name":"My community","iconUrl":"","permissions":["viewChannel","sendMessages"],"createdAt":"2026-11-08 12:00:00"}]}`)
		case "GET /communities/42":
			writeJSON(w, http.StatusOK, `{"id":42,"name":"My community","iconUrl":"https://mooted.app/community-uploads/icon.png","ownerId":123,"memberCount":118,"everyoneRoleId":1,"createdAt":"2026-11-08 12:00:00"}`)
		case "PATCH /communities/42":
			writeJSON(w, http.StatusOK, `{"id":42,"name":"Orbit HQ"}`)
		case "GET /communities/42/members/@me":
			writeJSON(w, http.StatusOK, checkinJSON)
		case "PATCH /communities/42/members/@me":
			writeJSON(w, http.StatusOK, profileJSON)
		case "DELETE /communities/42/members/@me":
			w.WriteHeader(http.StatusNoContent)
		default:
			writeJSON(w, http.StatusNotFound, `{"error":"not found","code":"NOT_FOUND"}`)
		}
	})
	ctx := context.Background()

	communities, err := c.ListCommunities(ctx)
	if err != nil {
		t.Fatalf("ListCommunities: %v", err)
	}
	if len(communities) != 1 || communities[0].CommunityID != 42 || communities[0].Name != "My community" {
		t.Errorf("communities = %+v", communities)
	}
	if len(communities[0].Permissions) != 2 || communities[0].CreatedAt != "2026-11-08 12:00:00" {
		t.Errorf("community item = %+v", communities[0])
	}

	community, err := c.GetCommunity(ctx, 42)
	if err != nil {
		t.Fatalf("GetCommunity: %v", err)
	}
	if community.ID != 42 || community.OwnerID != 123 || community.MemberCount != 118 || community.EveryoneRoleID != 1 {
		t.Errorf("community = %+v", community)
	}

	renamed, err := c.RenameCommunity(ctx, 42, "Orbit HQ")
	if err != nil {
		t.Fatalf("RenameCommunity: %v", err)
	}
	if renamed.ID != 42 || renamed.Name != "Orbit HQ" {
		t.Errorf("renamed = %+v", renamed)
	}

	member, err := c.GetBotMember(ctx, 42)
	if err != nil {
		t.Fatalf("GetBotMember: %v", err)
	}
	if member.ID != 321 || !bool(member.Bot) || len(member.RoleIDs) != 1 || member.RoleIDs[0] != 12 || member.Owner {
		t.Errorf("bot member = %+v", member)
	}

	profile, err := c.EditBotProfile(ctx, 42, EditBotProfileOptions{
		Nickname: Some("Dropmark"),
		Bio:      Null[string](),
	})
	if err != nil {
		t.Fatalf("EditBotProfile: %v", err)
	}
	if profile.Nickname != "Dropmark" || profile.Bio != "Scrims and drop maps" {
		t.Errorf("profile = %+v", profile)
	}

	if err := c.LeaveCommunity(ctx, 42); err != nil {
		t.Fatalf("LeaveCommunity: %v", err)
	}

	reqs := ts.Requests()
	if len(reqs) != 6 {
		t.Fatalf("requests = %d, want 6", len(reqs))
	}
	for i, req := range reqs {
		assertBotAuth(t, req)
		if req.Header.Get("Content-Type") != "" && req.Header.Get("Content-Type") != "application/json" {
			t.Errorf("request %d Content-Type = %q", i, req.Header.Get("Content-Type"))
		}
	}
	assertJSONEqual(t, "rename body", reqs[2].Body, `{"name":"Orbit HQ"}`)
	assertJSONEqual(t, "profile body", reqs[4].Body, `{"nickname":"Dropmark","bio":null}`)
	if reqs[5].Method != http.MethodDelete || reqs[5].Path != "/communities/42/members/@me" {
		t.Errorf("leave request = %s %s", reqs[5].Method, reqs[5].Path)
	}
}
