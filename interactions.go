package mooted

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// Interaction types from INTERACTION_CREATE.
const (
	InteractionApplicationCommand = "APPLICATION_COMMAND"
	InteractionMessageComponent   = "MESSAGE_COMPONENT"
	InteractionModalSubmit        = "MODAL_SUBMIT"
	InteractionAutocomplete       = "AUTOCOMPLETE"
)

// Interaction response types for RespondToInteraction.
const (
	InteractionResponseReply        = "reply"
	InteractionResponseDefer        = "defer"
	InteractionResponseUpdate       = "update"
	InteractionResponseDeferUpdate  = "defer_update"
	InteractionResponseModal        = "modal"
	InteractionResponseAutocomplete = "autocomplete"
)

// FocusedOption is the option a member is typing in an AUTOCOMPLETE interaction.
type FocusedOption struct {
	Name  string `json:"name"`
	Type  string `json:"type"`
	Value any    `json:"value"`
}

// ResolvedUser is a resolved user with optional member details.
type ResolvedUser struct {
	User
	Member *Member `json:"member,omitempty"`
}

// ResolvedData holds details for IDs chosen in command options, component
// menus or modals, keyed by ID as a string.
type ResolvedData struct {
	Users    map[string]ResolvedUser `json:"users"`
	Roles    map[string]Role         `json:"roles"`
	Channels map[string]Channel      `json:"channels"`
}

// Interaction is the data of an INTERACTION_CREATE event. Options, Fields,
// Values and Focused.Value hold any JSON values. When decoded with Event.Decode
// or RespondToInteraction's event path, numbers are json.Number values.
type Interaction struct {
	ID                string  `json:"id"`
	Type              string  `json:"type"`
	CommunityID       *int64  `json:"communityId"`
	ChannelID         int64   `json:"channelId"`
	UserID            int64   `json:"userId"`
	DM                bool    `json:"dm"`
	Context           int     `json:"context,omitempty"`
	InstallationType  string  `json:"installationType,omitempty"`
	AuthorizingUserID int64   `json:"authorizingUserId,omitempty"`
	User              User    `json:"user"`
	Member            *Member `json:"member"`

	// Slash command fields.
	Name            string         `json:"name,omitempty"`
	Arguments       string         `json:"arguments,omitempty"`
	Options         map[string]any `json:"options,omitempty"`
	CommandPath     []string       `json:"commandPath,omitempty"`
	SubcommandGroup string         `json:"subcommandGroup,omitempty"`
	Subcommand      string         `json:"subcommand,omitempty"`
	MessageID       *int64         `json:"messageId,omitempty"`

	// Component and modal fields.
	CustomID      string         `json:"customId,omitempty"`
	ComponentType int            `json:"componentType,omitempty"`
	Values        []any          `json:"values,omitempty"`
	Message       *Message       `json:"message,omitempty"`
	Fields        map[string]any `json:"fields,omitempty"`

	// Autocomplete fields.
	Focused *FocusedOption `json:"focused,omitempty"`

	// Resolved details for chosen IDs.
	Resolved *ResolvedData `json:"resolved,omitempty"`
}

// InteractionResponse is a full response body for RespondToInteraction. The
// zero Type means "reply".
type InteractionResponse struct {
	Type            string           `json:"type,omitempty"`
	Ephemeral       bool             `json:"ephemeral,omitempty"`
	Content         string           `json:"content,omitempty"`
	Embeds          []Embed          `json:"embeds,omitempty"`
	Components      []Component      `json:"components,omitempty"`
	AllowedMentions *AllowedMentions `json:"allowed_mentions,omitempty"`
	// CustomID and Title are used for a modal response. Components then holds
	// the modal parts.
	CustomID string   `json:"custom_id,omitempty"`
	Title    string   `json:"title,omitempty"`
	Choices  []Choice `json:"choices,omitempty"`
}

// Modal is the body for RespondWithModal. Components holds label parts, text
// parts and fields.
type Modal struct {
	CustomID   string      `json:"custom_id"`
	Title      string      `json:"title"`
	Components []Component `json:"components"`
}

// RespondToInteraction sends the first response to an interaction. The result
// is nil when the API answers 204 No Content (defer_update, modal and
// autocomplete). A repeated reply can return a Message with AlreadyResponded
// true and only ID set.
func (c *Client) RespondToInteraction(ctx context.Context, interactionID string, response InteractionResponse) (*Message, error) {
	var out *Message
	path := "/interactions/" + url.PathEscape(interactionID) + "/response"
	if err := c.doUnlimited(ctx, http.MethodPost, path, nil, response, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ReplyToInteraction replies to an interaction with a message.
func (c *Client) ReplyToInteraction(ctx context.Context, interactionID string, opts ReplyOptions) (*Message, error) {
	return c.RespondToInteraction(ctx, interactionID, InteractionResponse{
		Type:            InteractionResponseReply,
		Ephemeral:       opts.Ephemeral,
		Content:         opts.Content,
		Embeds:          opts.Embeds,
		Components:      opts.Components,
		AllowedMentions: opts.AllowedMentions,
	})
}

// DeferInteraction acknowledges an interaction and shows a thinking state.
// Fill the response in later with EditInteractionResponse.
func (c *Client) DeferInteraction(ctx context.Context, interactionID string, ephemeral bool) error {
	_, err := c.RespondToInteraction(ctx, interactionID, InteractionResponse{
		Type:      InteractionResponseDefer,
		Ephemeral: ephemeral,
	})
	return err
}

// UpdateInteraction edits the message a component is on and returns it.
func (c *Client) UpdateInteraction(ctx context.Context, interactionID string, content MessageContent) (*Message, error) {
	return c.RespondToInteraction(ctx, interactionID, InteractionResponse{
		Type:            InteractionResponseUpdate,
		Content:         content.Content,
		Embeds:          content.Embeds,
		Components:      content.Components,
		AllowedMentions: content.AllowedMentions,
	})
}

// DeferUpdateInteraction acknowledges a component or modal without changing
// the message. Edit it later with EditInteractionResponse.
func (c *Client) DeferUpdateInteraction(ctx context.Context, interactionID string) error {
	_, err := c.RespondToInteraction(ctx, interactionID, InteractionResponse{Type: InteractionResponseDeferUpdate})
	return err
}

// RespondWithModal opens a modal form for the member.
func (c *Client) RespondWithModal(ctx context.Context, interactionID string, modal Modal) error {
	_, err := c.RespondToInteraction(ctx, interactionID, InteractionResponse{
		Type:       InteractionResponseModal,
		CustomID:   modal.CustomID,
		Title:      modal.Title,
		Components: modal.Components,
	})
	return err
}

// AutocompleteInteraction answers an AUTOCOMPLETE interaction with up to 25
// choices.
func (c *Client) AutocompleteInteraction(ctx context.Context, interactionID string, choices []Choice) error {
	_, err := c.RespondToInteraction(ctx, interactionID, InteractionResponse{
		Type:    InteractionResponseAutocomplete,
		Choices: choices,
	})
	return err
}

// EditInteractionResponse edits the original response for up to 15 minutes.
func (c *Client) EditInteractionResponse(ctx context.Context, interactionID string, opts EditMessageOptions) (*Message, error) {
	var out Message
	path := "/interactions/" + url.PathEscape(interactionID) + "/response"
	if err := c.doUnlimited(ctx, http.MethodPatch, path, nil, opts, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteInteractionResponse deletes the original response.
func (c *Client) DeleteInteractionResponse(ctx context.Context, interactionID string) error {
	path := "/interactions/" + url.PathEscape(interactionID) + "/response"
	return c.doUnlimited(ctx, http.MethodDelete, path, nil, nil, nil, nil)
}

// FollowUpInteraction sends a follow-up message after the initial response.
func (c *Client) FollowUpInteraction(ctx context.Context, interactionID string, opts ReplyOptions) (*Message, error) {
	var out Message
	path := "/interactions/" + url.PathEscape(interactionID) + "/followups"
	if err := c.doUnlimited(ctx, http.MethodPost, path, nil, opts, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// EditInteractionFollowUp edits a follow-up message.
func (c *Client) EditInteractionFollowUp(ctx context.Context, interactionID string, messageID int64, opts EditMessageOptions) (*Message, error) {
	var out Message
	path := "/interactions/" + url.PathEscape(interactionID) + "/followups/" + strconv.FormatInt(messageID, 10)
	if err := c.doUnlimited(ctx, http.MethodPatch, path, nil, opts, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteInteractionFollowUp deletes a follow-up message.
func (c *Client) DeleteInteractionFollowUp(ctx context.Context, interactionID string, messageID int64) error {
	path := "/interactions/" + url.PathEscape(interactionID) + "/followups/" + strconv.FormatInt(messageID, 10)
	return c.doUnlimited(ctx, http.MethodDelete, path, nil, nil, nil, nil)
}
