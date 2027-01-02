# Commands and interactions

## Slash command types

Command option type constants:

- `CommandOptionString`, `CommandOptionInteger`, `CommandOptionNumber`
- `CommandOptionBoolean`, `CommandOptionUser`, `CommandOptionRole`
- `CommandOptionChannel`, `CommandOptionMentionable`
- `CommandOptionSubcommand`, `CommandOptionSubcommandGroup`

Command context constants: `CommandContextServer` (0), `CommandContextBotDM`
(1) and `CommandContextDM` (2).

`Choice` has `Name` and `Value any`. `Value` is a string for string options or
a number for integer and number options. It is also used for autocomplete
suggestions.

`CommandOption` has `Name`, `Description`, `Type`, `Required`, `Choices`,
`Autocomplete`, `MinValue *float64`, `MaxValue *float64` and
`Options []CommandOption`.

`Command` has `Name`, `Description`, `Options []CommandOption`,
`Permission string` and `Contexts []int`. `Permission` hides the command from
members without that permission. `Contexts` uses the context constants. A nil
`Contexts` uses the API default.

## Register commands

```go
func (c *Client) ListCommands(ctx context.Context) ([]Command, error)
func (c *Client) ReplaceCommands(ctx context.Context, commands []Command) ([]Command, error)
```

`ListCommands` returns the slash commands for the bot's application.
`ReplaceCommands` replaces the whole list. A nil or empty slice removes all
commands.

```go
commands := []mooted.Command{{
	Name:        "deploy",
	Description: "Start a deploy",
	Options: []mooted.CommandOption{{
		Name:        "service",
		Description: "Service name",
		Type:        mooted.CommandOptionString,
		Required:    true,
		Choices: []mooted.Choice{
			{Name: "API", Value: "api"},
			{Name: "Web", Value: "web"},
		},
	}},
	Permission: mooted.PermissionManageCommunity,
	Contexts:   []int{mooted.CommandContextServer},
}}

saved, err := client.ReplaceCommands(ctx, commands)
if err != nil {
	return err
}
fmt.Println("Commands:", len(saved))
```

## Interaction events

Interaction event constant: `EventInteractionCreate` with value
`"INTERACTION_CREATE"`. Interaction type constants:

- `InteractionApplicationCommand`
- `InteractionMessageComponent`
- `InteractionModalSubmit`
- `InteractionAutocomplete`

Decode an event into an `Interaction`:

```go
var interaction mooted.Interaction
if err := event.Decode(&interaction); err != nil {
	return err
}
```

`Interaction` fields:

- Common: `ID string`, `Type`, `CommunityID *int64`, `ChannelID`, `UserID`,
  `DM`, `Context`, `InstallationType`, `AuthorizingUserID`, `User`, `Member`
- Slash commands: `Name`, `Arguments`, `Options map[string]any`,
  `CommandPath []string`, `SubcommandGroup`, `Subcommand`, `MessageID *int64`
- Components and modals: `CustomID`, `ComponentType`, `Values []any`,
  `Message *Message`, `Fields map[string]any`
- Autocomplete: `Focused *FocusedOption`
- Resolved details: `Resolved *ResolvedData`

`FocusedOption` has `Name`, `Type` and `Value any`. `ResolvedData` has `Users
map[string]ResolvedUser`, `Roles map[string]Role` and
`Channels map[string]Channel`. `ResolvedUser` embeds `User` and adds
`Member *Member`. Keys are IDs as strings.

`Options`, `Fields`, `Values` and `Focused.Value` hold any JSON values. When
decoded with `Event.Decode`, numbers are `json.Number` values.

```go
err := client.Gateway().Run(ctx, func(ctx context.Context, event mooted.Event) error {
	if event.Type != mooted.EventInteractionCreate {
		return nil
	}
	var interaction mooted.Interaction
	if err := event.Decode(&interaction); err != nil {
		return err
	}
	switch interaction.Type {
	case mooted.InteractionApplicationCommand:
		return client.DeferInteraction(ctx, interaction.ID, false)
	case mooted.InteractionMessageComponent:
		_, err := client.UpdateInteraction(ctx, interaction.ID, mooted.MessageContent{
			Content: "Button pressed",
		})
		return err
	}
	return nil
})
```

## Interaction responses

Response type constants:

- `InteractionResponseReply`, `InteractionResponseDefer`
- `InteractionResponseUpdate`, `InteractionResponseDeferUpdate`
- `InteractionResponseModal`, `InteractionResponseAutocomplete`

`InteractionResponse` is the full body for `RespondToInteraction`:

- `Type`, `Ephemeral`, `Content`, `Embeds`, `Components`, `AllowedMentions`
- `CustomID`, `Title`, `Choices []Choice`

A zero `Type` means reply. `RespondToInteraction` returns the response message,
or nil when the API answers 204 No Content. A repeated reply can return a
`Message` with `AlreadyResponded` true and only `ID` set.

```go
func (c *Client) RespondToInteraction(ctx context.Context, interactionID string, response InteractionResponse) (*Message, error)
```

Most handlers use the helper methods instead:

```go
func (c *Client) ReplyToInteraction(ctx context.Context, interactionID string, opts ReplyOptions) (*Message, error)
func (c *Client) DeferInteraction(ctx context.Context, interactionID string, ephemeral bool) error
func (c *Client) UpdateInteraction(ctx context.Context, interactionID string, content MessageContent) (*Message, error)
func (c *Client) DeferUpdateInteraction(ctx context.Context, interactionID string) error
func (c *Client) RespondWithModal(ctx context.Context, interactionID string, modal Modal) error
func (c *Client) AutocompleteInteraction(ctx context.Context, interactionID string, choices []Choice) error
```

`ReplyOptions` has `Content`, `Embeds`, `Components`, `AllowedMentions` and
`Ephemeral`.

```go
_, err := client.ReplyToInteraction(ctx, interaction.ID, mooted.ReplyOptions{
	Content:   "You are registered!",
	Ephemeral: true,
})
```

`UpdateInteraction` edits the message a component is on and returns it.
`DeferInteraction` shows a thinking state. Fill it in later with
`EditInteractionResponse`. `DeferUpdateInteraction` acknowledges a component or
modal without changing the message.

## Modals

`Modal` has `CustomID`, `Title` and `Components []Component`. A modal has 1 to
5 parts. A part is a label (`ComponentLabel`) with a label, an optional
`Description`, and one field in the `Component` pointer field. A text part
(`ComponentTextDisplay`) uses `Content` and is not a field.

Text input styles are `TextInputStyleShort` and `TextInputStyleParagraph`.

```go
modal := mooted.Modal{
	CustomID: "report:42",
	Title:    "Report a message",
	Components: []mooted.Component{
		{Type: mooted.ComponentTextDisplay, Content: "Tell us what happened."},
		{
			Type:  mooted.ComponentLabel,
			Label: "Reason",
			Component: &mooted.Component{
				Type:        mooted.ComponentTextInput,
				CustomID:    "reason",
				Style:       mooted.TextInputStyleParagraph,
				Placeholder: "Describe the problem",
				MaxLength:   mooted.Ptr(400),
			},
		},
		{
			Type:  mooted.ComponentLabel,
			Label: "Include logs",
			Component: &mooted.Component{
				Type:     mooted.ComponentCheckbox,
				CustomID: "logs",
				Default:  mooted.Ptr(true),
			},
		},
	},
}

err := client.RespondWithModal(ctx, interactionID, modal)
```

When the form is submitted, the bot receives a `MODAL_SUBMIT` interaction. Its
`CustomID` matches the modal, and `Fields` holds the answers keyed by field
`custom_id`.

Component menu types in modals: `ComponentStringSelect`,
`ComponentUserSelect`, `ComponentRoleSelect`, `ComponentChannelSelect`,
`ComponentRadioGroup` and `ComponentCheckboxGroup`. `Required`, `MinValues`,
`MaxValues` and `Default` are pointer fields. A field is required unless
`Required` is false. A single checkbox is never required.

## Autocomplete

`AutocompleteInteraction` answers an `AUTOCOMPLETE` interaction with up to 25
choices. `interaction.Focused` names the option being typed.

```go
if interaction.Type == mooted.InteractionAutocomplete && interaction.Focused != nil {
	err := client.AutocompleteInteraction(ctx, interaction.ID, []mooted.Choice{
		{Name: "api", Value: "api"},
		{Name: "web", Value: "web"},
	})
	return err
}
```

## Edit and delete interaction messages

```go
func (c *Client) EditInteractionResponse(ctx context.Context, interactionID string, opts EditMessageOptions) (*Message, error)
func (c *Client) DeleteInteractionResponse(ctx context.Context, interactionID string) error
func (c *Client) FollowUpInteraction(ctx context.Context, interactionID string, opts ReplyOptions) (*Message, error)
func (c *Client) EditInteractionFollowUp(ctx context.Context, interactionID string, messageID int64, opts EditMessageOptions) (*Message, error)
func (c *Client) DeleteInteractionFollowUp(ctx context.Context, interactionID string, messageID int64) error
```

The original response can be edited for up to 15 minutes. Each interaction
allows up to 25 calls and 5 follow ups.

```go
reply, err := client.FollowUpInteraction(ctx, interactionID, mooted.ReplyOptions{
	Content: "A follow up message",
})
if err != nil {
	return err
}

_, err = client.EditInteractionFollowUp(ctx, interactionID, reply.ID, mooted.EditMessageOptions{
	Content: mooted.Some("Edited follow up"),
})
```

## Limits and timing

Interaction responses, edits, deletes and follow ups do not use the bot REST
budget. Components and modal submits must be answered within 15 seconds. Slash
commands must be answered within 15 minutes. Too many calls for one interaction
return `ErrorCodeInteractionLimit`, which the client does not retry. Buttons
and select menus are built with the component types in
[Messages](messages.md).
