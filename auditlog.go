package mooted

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// AuditLogEntry is one community audit log entry. Target is a string because
// its meaning depends on Action, and it can be a channel, role, member or
// other ID.
type AuditLogEntry struct {
	ID        int64  `json:"id"`
	ActorID   int64  `json:"actorId"`
	Action    string `json:"action"`
	Target    string `json:"target"`
	Details   string `json:"details"`
	CreatedAt string `json:"createdAt"`
}

// ListAuditLog returns audit log entries, newest first. Pass the smallest ID
// received as Before in BeforeOptions to get the next page.
func (c *Client) ListAuditLog(ctx context.Context, communityID int64, opts *BeforeOptions) ([]AuditLogEntry, error) {
	query := url.Values{}
	addBeforeQuery(query, opts)
	var out struct {
		Entries []AuditLogEntry `json:"entries"`
	}
	path := "/communities/" + strconv.FormatInt(communityID, 10) + "/audit-log"
	if err := c.do(ctx, http.MethodGet, path, query, nil, nil, &out); err != nil {
		return nil, err
	}
	return out.Entries, nil
}
