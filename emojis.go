package mooted

import (
	"context"
	"net/http"
	"strconv"
)

// CustomEmoji is one of a community's own emojis. The Emoji type is for emojis
// on buttons, options and modals.
type CustomEmoji struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	ImageURL  string `json:"imageUrl"`
	CreatorID int64  `json:"creatorId"`
	CreatedAt string `json:"createdAt"`
	// Mention is the code to put in a message, such as ":42_party_cat:".
	Mention string `json:"mention"`
}

// AddEmojiOptions adds a community emoji from a picture.
type AddEmojiOptions struct {
	// Name is 2 to 32 lowercase letters, numbers or underscores.
	Name string `json:"name"`
	// Image is a PNG, JPEG, WebP or GIF as a data:image/...;base64 URI, up to 1 MB.
	Image string `json:"image"`
}

// ListEmojis lists the community's own emojis by name.
func (c *Client) ListEmojis(ctx context.Context, communityID int64) ([]CustomEmoji, error) {
	var out struct {
		Emojis []CustomEmoji `json:"emojis"`
	}
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/emojis"
	if err := c.do(ctx, http.MethodGet, path, nil, nil, nil, &out); err != nil {
		return nil, err
	}
	return out.Emojis, nil
}

// AddEmoji adds a community emoji from a picture. The community's emoji limit
// applies.
func (c *Client) AddEmoji(ctx context.Context, communityID int64, opts AddEmojiOptions) (*CustomEmoji, error) {
	var out CustomEmoji
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/emojis"
	if err := c.do(ctx, http.MethodPost, path, nil, opts, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RenameEmoji changes a community emoji's name.
func (c *Client) RenameEmoji(ctx context.Context, communityID, emojiID int64, name string) (*CustomEmoji, error) {
	body := struct {
		Name string `json:"name"`
	}{Name: name}
	var out CustomEmoji
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/emojis/" + strconv.FormatInt(emojiID, 10)
	if err := c.do(ctx, http.MethodPatch, path, nil, body, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteEmoji removes a community emoji.
func (c *Client) DeleteEmoji(ctx context.Context, communityID, emojiID int64) error {
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/emojis/" + strconv.FormatInt(emojiID, 10)
	return c.do(ctx, http.MethodDelete, path, nil, nil, nil, nil)
}
