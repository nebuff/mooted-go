# Forums and polls

## Forum posts

`ForumPost` has these fields:

- `ID`, `ChannelID`, `CommunityID`, `Title`, `Content`
- `Attachments []Attachment`, `Tags []string`
- `Pinned`, `Locked`, `ReplyCount`
- `CreatedAt`, `LastActivityAt`, `Author User`
- `Replies []ForumReply`: set only by `GetForumPost`

`ForumReply` has `ID`, `PostID`, `Content`, `Attachments []Attachment`,
`ReplyToID *int64`, `Pinned`, `CreatedAt` and `Author User`.

Forum channels use `ChannelKindForum` when you create them. See
[Channels](channels.md).

## List and get forum posts

```go
func (c *Client) ListForumPosts(ctx context.Context, channelID int64, opts *BeforeOptions) ([]ForumPost, error)
func (c *Client) GetForumPost(ctx context.Context, channelID, postID int64, opts *BeforeOptions) (*ForumPost, error)
```

`ListForumPosts` returns posts in a forum channel, newest first.
`GetForumPost` returns one post with its replies, newest first. Use
`BeforeOptions` to page older replies.

```go
posts, err := client.ListForumPosts(ctx, channelID, &mooted.BeforeOptions{Limit: 25})
if err != nil {
	return err
}

post, err := client.GetForumPost(ctx, channelID, postID, nil)
```

## Create, edit and delete forum posts

```go
func (c *Client) CreateForumPost(ctx context.Context, channelID int64, opts CreateForumPostOptions) (*ForumPost, error)
func (c *Client) EditForumPost(ctx context.Context, channelID, postID int64, opts EditForumPostOptions) (*ForumPost, error)
func (c *Client) DeleteForumPost(ctx context.Context, channelID, postID int64) error
```

`CreateForumPostOptions` has `Title`, `Content` and `Tags []string`. `Tags`
holds names of tags the forum already has, up to 5 items. The API returns a
400 error when a tag is not on the forum.

`EditForumPostOptions` has `Optional` fields for `Title`, `Content`, `Tags`,
`Pinned` and `Locked`. Unset fields are omitted. Use `Some([]string{})` to
clear tags and `Some(false)` to unpin or unlock.

```go
post, err := client.CreateForumPost(ctx, channelID, mooted.CreateForumPostOptions{
	Title:   "Release 1.4",
	Content: "Notes for the release.",
	Tags:    []string{"release"},
})
if err != nil {
	return err
}

post, err = client.EditForumPost(ctx, channelID, post.ID, mooted.EditForumPostOptions{
	Tags:   mooted.Some([]string{}),
	Pinned: mooted.Some(true),
})
```

Creating posts needs `PermissionCreateForumPosts`. Editing, tagging, pinning,
locking and deleting posts needs `PermissionManageForumPosts`. Deleting a post
also deletes its replies.

## Forum replies

```go
func (c *Client) ReplyToForumPost(ctx context.Context, channelID, postID int64, opts ForumReplyOptions) (*ForumReply, error)
func (c *Client) DeleteForumReply(ctx context.Context, channelID, postID, replyID int64) error
```

`ForumReplyOptions` has `Content` and `ReplyToID *int64`. `ReplyToID` answers
one particular reply in the same post.

```go
reply, err := client.ReplyToForumPost(ctx, channelID, postID, mooted.ForumReplyOptions{
	Content:   "Thanks for the report.",
	ReplyToID: mooted.Ptr(otherReplyID),
})
if err != nil {
	return err
}

err = client.DeleteForumReply(ctx, channelID, postID, reply.ID)
```

Replying needs `PermissionSendForumMessages`. Deleting a reply needs
`PermissionManageForumPosts`.

## Polls

`Poll` is a poll attached to a message:

- `MessageID`, `ChannelID`, `Question`
- `Answers []PollAnswer`
- `AllowMultiple`, `Anonymous`, `TotalVoters`
- `ExpiresAt`, `Ended`

`PollAnswer` has `ID`, `Text`, `Emoji`, `Votes` and `VoterIDs []int64`. For
requests, an answer without an emoji is sent as a plain string. An answer with
an emoji is sent as a `{"text", "emoji"}` object. Responses fill `ID`, `Votes`
and `VoterIDs`.

```go
answer := mooted.PollAnswer{Text: "Yes"}
```

`CreatePollOptions` has `Question`, `Answers []PollAnswer`, `DurationHours`,
`AllowMultiple` and `Anonymous`. Answers must hold 2 to 10 items.
`DurationHours` may be 1, 4, 8, 24, 72, 168 or 336. Zero uses the API default
of 24.

```go
func (c *Client) CreatePoll(ctx context.Context, channelID int64, opts CreatePollOptions) (*Poll, error)
func (c *Client) GetPoll(ctx context.Context, channelID, messageID int64) (*Poll, error)
func (c *Client) EndPoll(ctx context.Context, channelID, messageID int64) (*Poll, error)
```

```go
poll, err := client.CreatePoll(ctx, channelID, mooted.CreatePollOptions{
	Question: "Which day works?",
	Answers: []mooted.PollAnswer{
		{Text: "Monday"},
		{Text: "Tuesday", Emoji: "🔥"},
	},
	DurationHours: 24,
	AllowMultiple: false,
})
if err != nil {
	return err
}

results, err := client.GetPoll(ctx, channelID, poll.MessageID)
if err != nil {
	return err
}
fmt.Println(results.TotalVoters, results.Ended)

ended, err := client.EndPoll(ctx, channelID, poll.MessageID)
```

Creating a poll needs `PermissionCreatePolls` and `PermissionSendMessages`.
Reading results and ending a poll need `PermissionReadHistory`.
`GetPoll` returns nil `VoterIDs` for an anonymous poll. Ending a poll needs
`PermissionManageMessages` when the bot did not create it.

The API has no documented endpoint for a bot to vote in a poll. To remove a
poll message, use `DeleteMessage` from [Messages](messages.md).
