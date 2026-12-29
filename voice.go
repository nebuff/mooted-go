package mooted

import (
	"context"
	"net/http"
	"strconv"
)

// VoiceState is one member's current voice channel and voice flags.
type VoiceState struct {
	UserID        int64 `json:"userId"`
	ChannelID     int64 `json:"channelId"`
	Muted         bool  `json:"muted"`
	Deafened      bool  `json:"deafened"`
	CameraOn      bool  `json:"cameraOn"`
	SharingScreen bool  `json:"sharingScreen"`
}

// ListVoiceStates lists everyone in a voice channel the bot can view.
func (c *Client) ListVoiceStates(ctx context.Context, communityID int64) ([]VoiceState, error) {
	var out struct {
		VoiceStates []VoiceState `json:"voiceStates"`
	}
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/voice-states"
	if err := c.do(ctx, http.MethodGet, path, nil, nil, nil, &out); err != nil {
		return nil, err
	}
	return out.VoiceStates, nil
}

// MoveVoiceMember moves a member to another voice channel. The same role
// hierarchy as kicking applies.
func (c *Client) MoveVoiceMember(ctx context.Context, communityID, userID, channelID int64) error {
	body := struct {
		ChannelID *int64 `json:"channelId"`
	}{ChannelID: &channelID}
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/voice-states/" + strconv.FormatInt(userID, 10)
	return c.do(ctx, http.MethodPatch, path, nil, body, nil, nil)
}

// DisconnectVoiceMember disconnects a member from voice.
func (c *Client) DisconnectVoiceMember(ctx context.Context, communityID, userID int64) error {
	body := struct {
		ChannelID *int64 `json:"channelId"`
	}{}
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/voice-states/" + strconv.FormatInt(userID, 10)
	return c.do(ctx, http.MethodPatch, path, nil, body, nil, nil)
}
