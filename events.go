package mooted

import (
	"context"
	"net/http"
	"strconv"
)

// Community event location types.
const (
	CommunityEventLocationVoice    = "voice"
	CommunityEventLocationExternal = "external"
)

// Community event statuses.
const (
	CommunityEventStatusScheduled = "scheduled"
	CommunityEventStatusActive    = "active"
	CommunityEventStatusCompleted = "completed"
	CommunityEventStatusCancelled = "cancelled"
)

// Community event repeat frequencies.
const (
	CommunityEventFrequencyNone    = "none"
	CommunityEventFrequencyDaily   = "daily"
	CommunityEventFrequencyWeekly  = "weekly"
	CommunityEventFrequencyMonthly = "monthly"
)

// CommunityEvent is a scheduled community event.
type CommunityEvent struct {
	ID              int64   `json:"id"`
	CommunityID     int64   `json:"communityId"`
	Name            string  `json:"name"`
	Description     string  `json:"description"`
	LocationType    string  `json:"locationType"`
	ChannelID       *int64  `json:"channelId"`
	Location        string  `json:"location"`
	ScheduledStart  string  `json:"scheduledStart"`
	ScheduledEnd    *string `json:"scheduledEnd"`
	Frequency       string  `json:"frequency"`
	Status          string  `json:"status"`
	CreatorID       int64   `json:"creatorId"`
	InterestedCount int     `json:"interestedCount"`
	CreatedAt       string  `json:"createdAt"`
	UpdatedAt       string  `json:"updatedAt"`
}

// CreateCommunityEventOptions plans a community event. Set ChannelID for a
// voice event or LocationType and Location for an external event.
// ScheduledStart must be an ISO 8601 time in the future.
type CreateCommunityEventOptions struct {
	Name           string  `json:"name"`
	Description    string  `json:"description,omitempty"`
	LocationType   string  `json:"locationType,omitempty"`
	ChannelID      *int64  `json:"channelId,omitempty"`
	Location       string  `json:"location,omitempty"`
	ScheduledStart string  `json:"scheduledStart"`
	ScheduledEnd   *string `json:"scheduledEnd,omitempty"`
	Frequency      string  `json:"frequency,omitempty"`
}

// EditCommunityEventOptions changes a community event. Unset fields are
// omitted. Use Null[string]() for ScheduledEnd to remove the end time. Set
// Status to active, completed or cancelled to start, end or call off an event.
type EditCommunityEventOptions struct {
	Name           Optional[string] `json:"name,omitzero"`
	Description    Optional[string] `json:"description,omitzero"`
	LocationType   Optional[string] `json:"locationType,omitzero"`
	ChannelID      Optional[int64]  `json:"channelId,omitzero"`
	Location       Optional[string] `json:"location,omitzero"`
	ScheduledStart Optional[string] `json:"scheduledStart,omitzero"`
	ScheduledEnd   Optional[string] `json:"scheduledEnd,omitzero"`
	Frequency      Optional[string] `json:"frequency,omitzero"`
	Status         Optional[string] `json:"status,omitzero"`
}

// ListCommunityEvents lists upcoming and running events that the bot can see.
func (c *Client) ListCommunityEvents(ctx context.Context, communityID int64) ([]CommunityEvent, error) {
	var out struct {
		Events []CommunityEvent `json:"events"`
	}
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/events"
	if err := c.do(ctx, http.MethodGet, path, nil, nil, nil, &out); err != nil {
		return nil, err
	}
	return out.Events, nil
}

// GetCommunityEvent returns one event with how many people are interested.
func (c *Client) GetCommunityEvent(ctx context.Context, communityID, eventID int64) (*CommunityEvent, error) {
	var out CommunityEvent
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/events/" + strconv.FormatInt(eventID, 10)
	if err := c.do(ctx, http.MethodGet, path, nil, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateCommunityEvent plans an event in a voice channel or somewhere else.
func (c *Client) CreateCommunityEvent(ctx context.Context, communityID int64, opts CreateCommunityEventOptions) (*CommunityEvent, error) {
	var out CommunityEvent
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/events"
	if err := c.do(ctx, http.MethodPost, path, nil, opts, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// EditCommunityEvent changes, starts, ends or cancels an event.
func (c *Client) EditCommunityEvent(ctx context.Context, communityID, eventID int64, opts EditCommunityEventOptions) (*CommunityEvent, error) {
	var out CommunityEvent
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/events/" + strconv.FormatInt(eventID, 10)
	if err := c.do(ctx, http.MethodPatch, path, nil, opts, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteCommunityEvent removes an event.
func (c *Client) DeleteCommunityEvent(ctx context.Context, communityID, eventID int64) error {
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/events/" + strconv.FormatInt(eventID, 10)
	return c.do(ctx, http.MethodDelete, path, nil, nil, nil, nil)
}
