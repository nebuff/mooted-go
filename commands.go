package mooted

import (
	"context"
	"net/http"
)

// Slash command option types.
const (
	CommandOptionString          = "string"
	CommandOptionInteger         = "integer"
	CommandOptionNumber          = "number"
	CommandOptionBoolean         = "boolean"
	CommandOptionUser            = "user"
	CommandOptionRole            = "role"
	CommandOptionChannel         = "channel"
	CommandOptionMentionable     = "mentionable"
	CommandOptionSubcommand      = "subcommand"
	CommandOptionSubcommandGroup = "subcommand_group"
)

// Command registration contexts.
const (
	CommandContextServer = 0
	CommandContextBotDM  = 1
	CommandContextDM     = 2
)

// Choice is a fixed option choice or an autocomplete suggestion. Value is a
// string for string options or a number for integer and number options.
type Choice struct {
	Name  string `json:"name"`
	Value any    `json:"value"`
}

// CommandOption is a typed slash command option or a subcommand with its own
// options.
type CommandOption struct {
	Name         string          `json:"name"`
	Description  string          `json:"description"`
	Type         string          `json:"type"`
	Required     bool            `json:"required,omitempty"`
	Choices      []Choice        `json:"choices,omitempty"`
	Autocomplete bool            `json:"autocomplete,omitempty"`
	MinValue     *float64        `json:"minValue,omitempty"`
	MaxValue     *float64        `json:"maxValue,omitempty"`
	Options      []CommandOption `json:"options,omitempty"`
}

// Command is a slash command registered for the bot's application.
type Command struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Options     []CommandOption `json:"options,omitempty"`
	// Permission hides the command from members without this permission.
	Permission string `json:"permission,omitempty"`
	// Contexts lists where the command is available: 0 for server channels and
	// 2 for private DMs. Nil uses the API default.
	Contexts []int `json:"contexts,omitempty"`
}

// ListCommands returns the slash commands registered for the application.
func (c *Client) ListCommands(ctx context.Context) ([]Command, error) {
	var out struct {
		Commands []Command `json:"commands"`
	}
	if err := c.do(ctx, http.MethodGet, "/applications/@me/commands", nil, nil, nil, &out); err != nil {
		return nil, err
	}
	return out.Commands, nil
}

// ReplaceCommands replaces the whole slash command list. A nil or empty slice
// removes all commands.
func (c *Client) ReplaceCommands(ctx context.Context, commands []Command) ([]Command, error) {
	if commands == nil {
		commands = []Command{}
	}
	body := struct {
		Commands []Command `json:"commands"`
	}{Commands: commands}
	var out struct {
		Commands []Command `json:"commands"`
	}
	if err := c.do(ctx, http.MethodPut, "/applications/@me/commands", nil, body, nil, &out); err != nil {
		return nil, err
	}
	return out.Commands, nil
}
