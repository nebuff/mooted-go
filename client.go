// Package mooted is a Go client for the Mooted chat API.
//
// Mooted is not Discord. Its API uses integer IDs, Mooted JSON shapes and
// "Authorization: Bot <token>" for bot requests. The default API base is
// https://mooted.app/api/v1.
package mooted

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// DefaultBaseURL is the default Mooted Bot API base URL.
	DefaultBaseURL = "https://mooted.app/api/v1"
	// DefaultUserAgent is sent as User-Agent when WithUserAgent is not used.
	DefaultUserAgent = "mooted-go/1.0"
	// DefaultRateLimit is the default bot REST budget in requests per minute.
	DefaultRateLimit = 120

	defaultHTTPTimeout  = 60 * time.Second
	rateLimitWindow     = time.Minute
	maxRateLimitRetries = 3
	maxWebhookRetries   = 2
	maxErrorBodyBytes   = 1 << 20
)

type clientConfig struct {
	baseURL    string
	httpClient *http.Client
	userAgent  string
}

// Option configures a Client or a WebhookClient.
type Option func(*clientConfig)

func defaultConfig() clientConfig {
	return clientConfig{
		baseURL:    DefaultBaseURL,
		httpClient: &http.Client{Timeout: defaultHTTPTimeout},
		userAgent:  DefaultUserAgent,
	}
}

func applyOptions(opts []Option) clientConfig {
	cfg := defaultConfig()
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return cfg
}

// WithBaseURL sets the API base URL. The default is DefaultBaseURL. A trailing
// slash is removed. The base URL is not used by WebhookClient.
func WithBaseURL(baseURL string) Option {
	return func(cfg *clientConfig) {
		if trimmed := strings.TrimRight(strings.TrimSpace(baseURL), "/"); trimmed != "" {
			cfg.baseURL = trimmed
		}
	}
}

// WithHTTPClient sets the HTTP client used for requests. A nil client is ignored.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(cfg *clientConfig) {
		if httpClient != nil {
			cfg.httpClient = httpClient
		}
	}
}

// WithUserAgent sets the User-Agent header. An empty value is ignored.
func WithUserAgent(userAgent string) Option {
	return func(cfg *clientConfig) {
		if userAgent != "" {
			cfg.userAgent = userAgent
		}
	}
}

// Client calls the Mooted Bot API. It is safe for concurrent use.
type Client struct {
	token      string
	baseURL    string
	httpClient *http.Client
	userAgent  string
	limiter    *rateLimiter
}

// New creates a bot API client. The token is sent as
// "Authorization: Bot <token>" on every request.
func New(token string, opts ...Option) *Client {
	cfg := applyOptions(opts)
	return &Client{
		token:      token,
		baseURL:    cfg.baseURL,
		httpClient: cfg.httpClient,
		userAgent:  cfg.userAgent,
		limiter:    newRateLimiter(DefaultRateLimit),
	}
}

// Optional is a request field that can be omitted, set to a value, or set to
// JSON null. The zero value is omitted when its struct is marshaled. Use Some
// to set a value and Null to send null.
type Optional[T any] struct {
	set  bool
	null bool
	val  T
}

// Some returns an Optional set to v.
func Some[T any](v T) Optional[T] {
	return Optional[T]{set: true, val: v}
}

// Null returns an Optional that marshals as JSON null.
func Null[T any]() Optional[T] {
	return Optional[T]{set: true, null: true}
}

// Ptr returns a pointer to v. It helps set optional pointer fields in request
// structs.
func Ptr[T any](v T) *T {
	return &v
}

// IsZero reports whether the field is unset, so encoding/json omits it with
// the omitzero tag option.
func (o Optional[T]) IsZero() bool { return !o.set }

// IsSet reports whether the field was set to a value or to null.
func (o Optional[T]) IsSet() bool { return o.set }

// IsNull reports whether the field was set to JSON null.
func (o Optional[T]) IsNull() bool { return o.set && o.null }

// Get returns the set value and true, or the zero value and false when the
// field is unset or null.
func (o Optional[T]) Get() (T, bool) {
	if !o.set || o.null {
		var zero T
		return zero, false
	}
	return o.val, true
}

// MarshalJSON encodes the field as its value, null, or null when unset.
func (o Optional[T]) MarshalJSON() ([]byte, error) {
	if !o.set || o.null {
		return []byte("null"), nil
	}
	return json.Marshal(o.val)
}

// PageOptions selects one page for list endpoints that use limit and after.
type PageOptions struct {
	// Limit is the number of items to return. Zero uses the API default.
	Limit int
	// After returns only items with an ID higher than this value. Zero omits it.
	After int64
}

func addPageQuery(query url.Values, opts *PageOptions) {
	if opts == nil {
		return
	}
	if opts.Limit > 0 {
		query.Set("limit", strconv.Itoa(opts.Limit))
	}
	if opts.After > 0 {
		query.Set("after", strconv.FormatInt(opts.After, 10))
	}
}

// BeforeOptions selects a page for endpoints that page backwards with limit
// and before. Zero values omit that parameter.
type BeforeOptions struct {
	// Limit is the number of items to return. Zero uses the API default.
	Limit int
	// Before returns only items with an ID lower than this value. Zero omits it.
	Before int64
}

func addBeforeQuery(query url.Values, opts *BeforeOptions) {
	if opts == nil {
		return
	}
	if opts.Limit > 0 {
		query.Set("limit", strconv.Itoa(opts.Limit))
	}
	if opts.Before > 0 {
		query.Set("before", strconv.FormatInt(opts.Before, 10))
	}
}

type rateLimiter struct {
	mu        sync.Mutex
	limit     int
	remaining int
	reset     time.Time
	started   bool
}

func newRateLimiter(limit int) *rateLimiter {
	if limit <= 0 {
		limit = DefaultRateLimit
	}
	return &rateLimiter{limit: limit}
}

// wait blocks until the local budget allows another request, then reserves one
// request from the remaining count.
func (l *rateLimiter) wait(ctx context.Context) error {
	for {
		l.mu.Lock()
		now := time.Now()
		if !l.started {
			l.started = true
			l.remaining = l.limit
			l.reset = now.Add(rateLimitWindow)
		}
		if l.remaining <= 0 {
			if l.reset.After(now) {
				wait := time.Until(l.reset) + 5*time.Millisecond
				l.mu.Unlock()
				if err := sleepContext(ctx, wait); err != nil {
					return err
				}
				continue
			}
			l.remaining = l.limit
			l.reset = now.Add(rateLimitWindow)
		}
		l.remaining--
		l.mu.Unlock()
		return nil
	}
}

// update stores the X-RateLimit-* headers from a bot REST response.
func (l *rateLimiter) update(header http.Header) {
	if header == nil || strings.EqualFold(header.Get("X-RateLimit-Scope"), "interaction") {
		return
	}
	limitValue := header.Get("X-RateLimit-Limit")
	remainingValue := header.Get("X-RateLimit-Remaining")
	resetValue := header.Get("X-RateLimit-Reset")
	if limitValue == "" && remainingValue == "" && resetValue == "" {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.started = true
	if n, err := strconv.Atoi(limitValue); err == nil && n > 0 {
		l.limit = n
	}
	if n, err := strconv.Atoi(remainingValue); err == nil && n >= 0 {
		l.remaining = n
	}
	if n, err := strconv.ParseInt(resetValue, 10, 64); err == nil {
		l.reset = time.Unix(n, 0)
	}
}

type requestConfig struct {
	httpClient *http.Client
	userAgent  string
	headers    http.Header
	limiter    *rateLimiter
	maxRetries int
}

func sleepContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			return nil
		}
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func parseRetryAfter(value string) (time.Duration, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, false
	}
	if seconds, err := strconv.ParseFloat(value, 64); err == nil {
		if seconds < 0 {
			seconds = 0
		}
		return time.Duration(seconds * float64(time.Second)), true
	}
	if when, err := http.ParseTime(value); err == nil {
		wait := time.Until(when)
		if wait < 0 {
			wait = 0
		}
		return wait, true
	}
	return 0, false
}

func shouldRetry429(err *APIError) bool {
	if err == nil {
		return true
	}
	switch err.Code {
	// Each interaction has a hard call limit, so retrying cannot succeed.
	case "INTERACTION_LIMIT":
		return false
	// The gateway loop must jump to Cursor instead of repeating the same poll.
	case ErrorCodeGatewayReplayLimit:
		return false
	}
	return true
}

func doJSON(ctx context.Context, cfg requestConfig, method, rawURL string, body any, out any) error {
	var payload []byte
	if body != nil {
		var err error
		payload, err = json.Marshal(body)
		if err != nil {
			return fmt.Errorf("mooted: encode request: %w", err)
		}
	}

	for attempt := 0; ; attempt++ {
		if cfg.limiter != nil {
			if err := cfg.limiter.wait(ctx); err != nil {
				return err
			}
		}

		var reader io.Reader
		if payload != nil {
			reader = bytes.NewReader(payload)
		}
		req, err := http.NewRequestWithContext(ctx, method, rawURL, reader)
		if err != nil {
			return fmt.Errorf("mooted: build request: %w", err)
		}
		for key, values := range cfg.headers {
			for _, value := range values {
				req.Header.Add(key, value)
			}
		}
		if cfg.userAgent != "" {
			req.Header.Set("User-Agent", cfg.userAgent)
		}
		req.Header.Set("Accept", "application/json")
		if payload != nil {
			req.Header.Set("Content-Type", "application/json")
		}

		resp, err := cfg.httpClient.Do(req)
		if err != nil {
			// Do not include the URL in errors: webhook URLs contain a secret.
			var urlErr *url.Error
			if errors.As(err, &urlErr) {
				err = urlErr.Err
			}
			return fmt.Errorf("mooted: %s request: %w", method, err)
		}
		if cfg.limiter != nil {
			cfg.limiter.update(resp.Header)
		}

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return decodeResponse(resp, out)
		}

		apiErr := readAPIError(resp)
		if resp.StatusCode == http.StatusTooManyRequests && attempt < cfg.maxRetries && shouldRetry429(apiErr) {
			wait := apiErr.RetryAfter
			if wait <= 0 {
				wait = time.Second
			}
			if err := sleepContext(ctx, wait); err != nil {
				return err
			}
			continue
		}
		return apiErr
	}
}

func decodeResponse(resp *http.Response, out any) error {
	defer resp.Body.Close()
	if out == nil || resp.StatusCode == http.StatusNoContent {
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil
	}
	dec := json.NewDecoder(resp.Body)
	dec.UseNumber()
	if err := dec.Decode(out); err != nil {
		if errors.Is(err, io.EOF) {
			return nil
		}
		return fmt.Errorf("mooted: decode response: %w", err)
	}
	return nil
}

func readAPIError(resp *http.Response) *APIError {
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes))

	apiErr := &APIError{StatusCode: resp.StatusCode}
	var payload struct {
		Error      string   `json:"error"`
		Code       string   `json:"code"`
		RetryAfter *float64 `json:"retryAfter"`
		Cursor     *int64   `json:"cursor"`
	}
	if len(body) > 0 && json.Unmarshal(body, &payload) == nil && (payload.Error != "" || payload.Code != "" || payload.RetryAfter != nil || payload.Cursor != nil) {
		apiErr.Message = payload.Error
		apiErr.Code = payload.Code
		apiErr.Cursor = payload.Cursor
		if payload.RetryAfter != nil && *payload.RetryAfter > 0 {
			apiErr.RetryAfter = time.Duration(*payload.RetryAfter * float64(time.Second))
		}
	} else if len(body) > 0 {
		text := strings.TrimSpace(string(body))
		if len(text) > 512 {
			text = text[:512]
		}
		apiErr.Message = text
	}
	if wait, ok := parseRetryAfter(resp.Header.Get("Retry-After")); ok {
		apiErr.RetryAfter = wait
	}
	if apiErr.Message == "" {
		apiErr.Message = http.StatusText(resp.StatusCode)
	}
	return apiErr
}

func (c *Client) do(ctx context.Context, method, path string, query url.Values, body any, headers http.Header, out any) error {
	return c.doWithLimiter(ctx, c.limiter, method, path, query, body, headers, out)
}

// doUnlimited sends a request that does not use the bot REST budget, such as
// an interaction response or a gateway long poll.
func (c *Client) doUnlimited(ctx context.Context, method, path string, query url.Values, body any, headers http.Header, out any) error {
	return c.doWithLimiter(ctx, nil, method, path, query, body, headers, out)
}

func (c *Client) doWithLimiter(ctx context.Context, limiter *rateLimiter, method, path string, query url.Values, body any, headers http.Header, out any) error {
	rawURL := c.baseURL + path
	if len(query) > 0 {
		rawURL += "?" + query.Encode()
	}
	h := make(http.Header, len(headers)+1)
	for key, values := range headers {
		h[key] = append([]string(nil), values...)
	}
	h.Set("Authorization", "Bot "+c.token)
	return doJSON(ctx, requestConfig{
		httpClient: c.httpClient,
		userAgent:  c.userAgent,
		headers:    h,
		limiter:    limiter,
		maxRetries: maxRateLimitRetries,
	}, method, rawURL, body, out)
}

// Discovery is the response from GET /api/v1.
type Discovery struct {
	Name           string        `json:"name"`
	Version        string        `json:"version"`
	BaseURL        string        `json:"baseUrl"`
	Documentation  string        `json:"documentation"`
	OpenAPI        string        `json:"openapi"`
	LLMS           string        `json:"llms"`
	Authentication DiscoveryAuth `json:"authentication"`
}

// DiscoveryAuth describes the Authorization header in a Discovery response.
type DiscoveryAuth struct {
	Header      string `json:"header"`
	Format      string `json:"format"`
	RequiredFor string `json:"requiredFor"`
}

// Discovery returns the API name, version and documentation links.
func (c *Client) Discovery(ctx context.Context) (*Discovery, error) {
	var out Discovery
	if err := c.do(ctx, http.MethodGet, "", nil, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetCurrentBot returns the bot account that owns the token.
func (c *Client) GetCurrentBot(ctx context.Context) (*User, error) {
	var out User
	if err := c.do(ctx, http.MethodGet, "/users/@me", nil, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// PresenceStatus is the bot status sent by SetPresence.
type PresenceStatus string

// Bot presence statuses.
const (
	PresenceOnline    PresenceStatus = "online"
	PresenceIdle      PresenceStatus = "idle"
	PresenceDND       PresenceStatus = "dnd"
	PresenceInvisible PresenceStatus = "invisible"
)

// SetPresence sets the bot's status and activity in every community. An empty
// status uses "online". An empty activity clears the activity text.
func (c *Client) SetPresence(ctx context.Context, status PresenceStatus, activity string) error {
	if status == "" {
		status = PresenceOnline
	}
	body := struct {
		Status   PresenceStatus `json:"status"`
		Activity string         `json:"activity"`
	}{Status: status, Activity: activity}
	return c.do(ctx, http.MethodPatch, "/presence", nil, body, nil, nil)
}

// InstalledCommunity is one item from ListCommunities.
type InstalledCommunity struct {
	CommunityID int64    `json:"communityId"`
	Name        string   `json:"name"`
	IconURL     string   `json:"iconUrl"`
	Permissions []string `json:"permissions"`
	CreatedAt   string   `json:"createdAt"`
}

// Community is the detailed community from GetCommunity.
type Community struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	IconURL        string `json:"iconUrl"`
	OwnerID        int64  `json:"ownerId"`
	MemberCount    int    `json:"memberCount"`
	EveryoneRoleID int64  `json:"everyoneRoleId"`
	CreatedAt      string `json:"createdAt"`
}

// ListCommunities returns the communities the bot is installed in.
func (c *Client) ListCommunities(ctx context.Context) ([]InstalledCommunity, error) {
	var out struct {
		Communities []InstalledCommunity `json:"communities"`
	}
	if err := c.do(ctx, http.MethodGet, "/communities", nil, nil, nil, &out); err != nil {
		return nil, err
	}
	return out.Communities, nil
}

// GetCommunity returns one community the bot is installed in.
func (c *Client) GetCommunity(ctx context.Context, communityID int64) (*Community, error) {
	var out Community
	path := "/communities/" + strconv.FormatInt(communityID, 10)
	if err := c.do(ctx, http.MethodGet, path, nil, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RenameCommunity changes a community's name. It needs the manageCommunity permission.
func (c *Client) RenameCommunity(ctx context.Context, communityID int64, name string) (*Community, error) {
	body := struct {
		Name string `json:"name"`
	}{Name: name}
	var out Community
	path := "/communities/" + strconv.FormatInt(communityID, 10)
	if err := c.do(ctx, http.MethodPatch, path, nil, body, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetBotMember returns the bot's own membership and permissions in a community.
func (c *Client) GetBotMember(ctx context.Context, communityID int64) (*Member, error) {
	var out Member
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/members/@me"
	if err := c.do(ctx, http.MethodGet, path, nil, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// EditBotProfileOptions sets the bot's community profile. Send Null[T]() to
// reset a field. Images are data:image/...;base64 URIs.
type EditBotProfileOptions struct {
	Nickname Optional[string] `json:"nickname,omitzero"`
	Avatar   Optional[string] `json:"avatar,omitzero"`
	Banner   Optional[string] `json:"banner,omitzero"`
	Bio      Optional[string] `json:"bio,omitzero"`
}

// EditBotProfile sets the bot's nickname, picture, banner or bio in one
// community and returns the updated membership.
func (c *Client) EditBotProfile(ctx context.Context, communityID int64, opts EditBotProfileOptions) (*Member, error) {
	var out Member
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/members/@me"
	if err := c.do(ctx, http.MethodPatch, path, nil, opts, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// LeaveCommunity uninstalls the bot from a community.
func (c *Client) LeaveCommunity(ctx context.Context, communityID int64) error {
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/members/@me"
	return c.do(ctx, http.MethodDelete, path, nil, nil, nil, nil)
}
