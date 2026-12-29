package mooted

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strconv"
)

// PollAnswer is one answer in a poll. For requests, an answer without an
// Emoji is sent as a plain string and an answer with an Emoji is sent as an
// object. Responses fill ID, Votes and VoterIDs.
type PollAnswer struct {
	ID       int     `json:"id"`
	Text     string  `json:"text"`
	Emoji    string  `json:"emoji"`
	Votes    int     `json:"votes"`
	VoterIDs []int64 `json:"voterIds"`
}

// MarshalJSON sends the answer as a string when it has no emoji, or as a
// {"text", "emoji"} object when it has one.
func (a PollAnswer) MarshalJSON() ([]byte, error) {
	if a.Emoji == "" {
		return json.Marshal(a.Text)
	}
	return json.Marshal(struct {
		Text  string `json:"text"`
		Emoji string `json:"emoji"`
	}{Text: a.Text, Emoji: a.Emoji})
}

// UnmarshalJSON accepts both the string form and the object form of an answer.
func (a *PollAnswer) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	if trimmed[0] == '"' {
		var text string
		if err := json.Unmarshal(trimmed, &text); err != nil {
			return err
		}
		a.Text = text
		return nil
	}
	type answerFields PollAnswer
	var fields answerFields
	if err := json.Unmarshal(trimmed, &fields); err != nil {
		return err
	}
	*a = PollAnswer(fields)
	return nil
}

// Poll is a poll attached to a message.
type Poll struct {
	MessageID     int64        `json:"messageId"`
	ChannelID     int64        `json:"channelId"`
	Question      string       `json:"question"`
	Answers       []PollAnswer `json:"answers"`
	AllowMultiple bool         `json:"allowMultiple"`
	Anonymous     bool         `json:"anonymous"`
	TotalVoters   int          `json:"totalVoters"`
	ExpiresAt     string       `json:"expiresAt"`
	Ended         bool         `json:"ended"`
}

// CreatePollOptions posts a poll in a text channel. Answers must hold 2 to 10
// items. DurationHours may be 1, 4, 8, 24, 72, 168 or 336; zero uses the API
// default of 24.
type CreatePollOptions struct {
	Question      string       `json:"question"`
	Answers       []PollAnswer `json:"answers"`
	DurationHours int          `json:"durationHours,omitempty"`
	AllowMultiple bool         `json:"allowMultiple,omitempty"`
	Anonymous     bool         `json:"anonymous,omitempty"`
}

// CreatePoll posts a poll in a text channel and returns it.
func (c *Client) CreatePoll(ctx context.Context, channelID int64, opts CreatePollOptions) (*Poll, error) {
	var out Poll
	path := "/channels/" + strconv.FormatInt(channelID, 10) + "/polls"
	if err := c.do(ctx, http.MethodPost, path, nil, opts, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetPoll returns a poll with its current votes. VoterIDs is nil for an
// anonymous poll.
func (c *Client) GetPoll(ctx context.Context, channelID, messageID int64) (*Poll, error) {
	var out Poll
	path := "/channels/" + strconv.FormatInt(channelID, 10) + "/polls/" + strconv.FormatInt(messageID, 10)
	if err := c.do(ctx, http.MethodGet, path, nil, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// EndPoll closes a poll now and returns its final results.
func (c *Client) EndPoll(ctx context.Context, channelID, messageID int64) (*Poll, error) {
	var out Poll
	path := "/channels/" + strconv.FormatInt(channelID, 10) + "/polls/" + strconv.FormatInt(messageID, 10) + "/end"
	if err := c.do(ctx, http.MethodPost, path, nil, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
