package mooted

import (
	"context"
	"net/http"
	"strconv"
)

// Sticker is one of a community's stickers.
type Sticker struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	ImageURL  string `json:"imageUrl"`
	CreatorID int64  `json:"creatorId"`
	CreatedAt string `json:"createdAt"`
}

// ListStickers lists the community's stickers by name.
func (c *Client) ListStickers(ctx context.Context, communityID int64) ([]Sticker, error) {
	var out struct {
		Stickers []Sticker `json:"stickers"`
	}
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/stickers"
	if err := c.do(ctx, http.MethodGet, path, nil, nil, nil, &out); err != nil {
		return nil, err
	}
	return out.Stickers, nil
}
