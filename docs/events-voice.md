# Events and voice

## Community events

Location type constants: `CommunityEventLocationVoice` and
`CommunityEventLocationExternal`.

Status constants: `CommunityEventStatusScheduled`,
`CommunityEventStatusActive`, `CommunityEventStatusCompleted` and
`CommunityEventStatusCancelled`.

Frequency constants: `CommunityEventFrequencyNone`,
`CommunityEventFrequencyDaily`, `CommunityEventFrequencyWeekly` and
`CommunityEventFrequencyMonthly`.

`CommunityEvent` has these fields:

- `ID`, `CommunityID`, `Name`, `Description`
- `LocationType`, `ChannelID *int64`, `Location`
- `ScheduledStart`, `ScheduledEnd *string`
- `Frequency`, `Status`
- `CreatorID`, `InterestedCount`, `CreatedAt`, `UpdatedAt`

## List, get and create events

```go
func (c *Client) ListCommunityEvents(ctx context.Context, communityID int64) ([]CommunityEvent, error)
func (c *Client) GetCommunityEvent(ctx context.Context, communityID, eventID int64) (*CommunityEvent, error)
func (c *Client) CreateCommunityEvent(ctx context.Context, communityID int64, opts CreateCommunityEventOptions) (*CommunityEvent, error)
```

`ListCommunityEvents` lists upcoming and running events the bot can see.
`GetCommunityEvent` returns one event with `InterestedCount`.

`CreateCommunityEventOptions` has `Name`, `Description`, `LocationType`,
`ChannelID *int64`, `Location`, `ScheduledStart`, `ScheduledEnd *string` and
`Frequency`.

Set `ChannelID` for a voice event. For an external event, set `LocationType`
to `CommunityEventLocationExternal` and set `Location`. `ScheduledStart` must
be an ISO 8601 time in the future.

```go
event, err := client.CreateCommunityEvent(ctx, communityID, mooted.CreateCommunityEventOptions{
	Name:           "Release review",
	Description:    "Walk through the 1.4 changes.",
	LocationType:   mooted.CommunityEventLocationVoice,
	ChannelID:      mooted.Ptr(voiceChannelID),
	ScheduledStart: "2027-01-10T18:00:00Z",
	Frequency:      mooted.CommunityEventFrequencyWeekly,
})
if err != nil {
	return err
}
```

Creating events needs `PermissionCreateEvents`.

## Edit and delete events

```go
func (c *Client) EditCommunityEvent(ctx context.Context, communityID, eventID int64, opts EditCommunityEventOptions) (*CommunityEvent, error)
func (c *Client) DeleteCommunityEvent(ctx context.Context, communityID, eventID int64) error
```

`EditCommunityEventOptions` has `Optional` fields for `Name`, `Description`,
`LocationType`, `ChannelID`, `Location`, `ScheduledStart`, `ScheduledEnd`,
`Frequency` and `Status`. Unset fields are omitted. Use
`Null[string]()` for `ScheduledEnd` to remove the end time.

Set `Status` to `CommunityEventStatusActive`, `CommunityEventStatusCompleted`
or `CommunityEventStatusCancelled` to start, end or call off an event.

```go
started, err := client.EditCommunityEvent(ctx, communityID, event.ID, mooted.EditCommunityEventOptions{
	Status:       mooted.Some(mooted.CommunityEventStatusActive),
	ScheduledEnd: mooted.Null[string](),
})
if err != nil {
	return err
}

err = client.DeleteCommunityEvent(ctx, communityID, started.ID)
```

Creating, editing, starting, ending and deleting events needs
`PermissionManageEvents`.

The API has no documented endpoint to mark interest in an event. The client
can read `InterestedCount` only.

## Voice states

`VoiceState` has `UserID`, `ChannelID`, `Muted`, `Deafened`, `CameraOn` and
`SharingScreen`.

```go
func (c *Client) ListVoiceStates(ctx context.Context, communityID int64) ([]VoiceState, error)
```

`ListVoiceStates` lists everyone in a voice channel the bot can view.

```go
states, err := client.ListVoiceStates(ctx, communityID)
if err != nil {
	return err
}
for _, state := range states {
	fmt.Println(state.UserID, state.ChannelID, state.CameraOn)
}
```

## Move and disconnect members

```go
func (c *Client) MoveVoiceMember(ctx context.Context, communityID, userID, channelID int64) error
func (c *Client) DisconnectVoiceMember(ctx context.Context, communityID, userID int64) error
```

```go
err := client.MoveVoiceMember(ctx, communityID, userID, otherVoiceChannelID)
if err != nil {
	return err
}

err = client.DisconnectVoiceMember(ctx, communityID, userID)
```

These calls need `PermissionMoveMembers`. The same role hierarchy as kicking
applies. A bot can only move or disconnect a member ranked below it.
