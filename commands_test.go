package mooted

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestCommands(t *testing.T) {
	const listJSON = `{"commands":[{"name":"ping","description":"Check the bot is online","options":[],"permission":null}]}`
	const replacedJSON = `{"commands":[
		{"name":"ping","description":"Check the bot is online","options":[],"permission":null},
		{"name":"warn","description":"Warn a member","options":[
			{"name":"user","description":"Who to warn","type":"user","required":true},
			{"name":"reason","description":"Why","type":"string","required":false}
		],"permission":"kickMembers"}
	]}`
	ts, c := newTestServer(t, func(w http.ResponseWriter, req recordedRequest, n int) {
		if req.Method == http.MethodGet {
			writeJSON(w, http.StatusOK, listJSON)
			return
		}
		writeJSON(w, http.StatusOK, replacedJSON)
	})
	ctx := context.Background()

	commands, err := c.ListCommands(ctx)
	if err != nil {
		t.Fatalf("ListCommands: %v", err)
	}
	if len(commands) != 1 || commands[0].Name != "ping" || commands[0].Description != "Check the bot is online" || commands[0].Permission != "" {
		t.Errorf("commands = %+v", commands)
	}
	if commands[0].Options == nil || len(commands[0].Options) != 0 {
		t.Errorf("ping options = %#v, want empty non-nil slice", commands[0].Options)
	}

	replaced, err := c.ReplaceCommands(ctx, []Command{
		{Name: "ping", Description: "Check the bot is online"},
		{
			Name:        "warn",
			Description: "Warn a member",
			Permission:  "kickMembers",
			Options: []CommandOption{
				{Name: "user", Description: "Who to warn", Type: CommandOptionUser, Required: true},
				{Name: "reason", Description: "Why", Type: CommandOptionString},
			},
		},
	})
	if err != nil {
		t.Fatalf("ReplaceCommands: %v", err)
	}
	if len(replaced) != 2 || replaced[1].Name != "warn" || replaced[1].Permission != "kickMembers" {
		t.Errorf("replaced commands = %+v", replaced)
	}
	if len(replaced[1].Options) != 2 || replaced[1].Options[0].Type != CommandOptionUser || !replaced[1].Options[0].Required || replaced[1].Options[1].Required {
		t.Errorf("replaced options = %+v", replaced[1].Options)
	}

	if _, err := c.ReplaceCommands(ctx, nil); err != nil {
		t.Fatalf("ReplaceCommands empty: %v", err)
	}

	reqs := ts.Requests()
	if len(reqs) != 3 {
		t.Fatalf("requests = %d, want 3", len(reqs))
	}
	if reqs[0].Method != http.MethodGet || reqs[0].Path != "/applications/@me/commands" {
		t.Errorf("list request = %s %s", reqs[0].Method, reqs[0].Path)
	}
	if reqs[1].Method != http.MethodPut || reqs[1].Path != "/applications/@me/commands" {
		t.Errorf("replace request = %s %s", reqs[1].Method, reqs[1].Path)
	}
	assertJSONEqual(t, "replace commands body", reqs[1].Body, `{"commands":[
		{"name":"ping","description":"Check the bot is online"},
		{"name":"warn","description":"Warn a member","permission":"kickMembers","options":[
			{"name":"user","description":"Who to warn","type":"user","required":true},
			{"name":"reason","description":"Why","type":"string"}
		]}
	]}`)
	assertJSONEqual(t, "empty replace body", reqs[2].Body, `{"commands":[]}`)
}

func TestCommandOptionJSON(t *testing.T) {
	command := Command{
		Name:        "timeout",
		Description: "Time out a member",
		Permission:  "moderateMembers",
		Contexts:    []int{CommandContextServer, CommandContextDM},
		Options: []CommandOption{
			{Name: "user", Description: "Who", Type: CommandOptionUser, Required: true},
			{Name: "minutes", Description: "How long", Type: CommandOptionInteger, Required: true, MinValue: Ptr(1.0), MaxValue: Ptr(40320.0)},
			{
				Name:         "cup",
				Description:  "Which cup",
				Type:         CommandOptionString,
				Autocomplete: true,
				Choices:      []Choice{{Name: "Cup #1", Value: "t1"}, {Name: "Ten", Value: 10}},
			},
			{
				Name:        "afk",
				Description: "Manage AFK status",
				Type:        CommandOptionSubcommandGroup,
				Options: []CommandOption{{
					Name:        "clear",
					Description: "Clear AFK",
					Type:        CommandOptionSubcommand,
					Options: []CommandOption{{
						Name:        "member",
						Description: "Member to clear",
						Type:        CommandOptionUser,
						Required:    true,
					}},
				}},
			},
		},
	}
	raw, err := json.Marshal(command)
	if err != nil {
		t.Fatal(err)
	}
	assertJSONEqual(t, "command JSON", raw, `{
		"name": "timeout",
		"description": "Time out a member",
		"permission": "moderateMembers",
		"contexts": [0, 2],
		"options": [
			{"name": "user", "description": "Who", "type": "user", "required": true},
			{"name": "minutes", "description": "How long", "type": "integer", "required": true, "minValue": 1, "maxValue": 40320},
			{"name": "cup", "description": "Which cup", "type": "string", "autocomplete": true, "choices": [{"name": "Cup #1", "value": "t1"}, {"name": "Ten", "value": 10}]},
			{"name": "afk", "description": "Manage AFK status", "type": "subcommand_group", "options": [
				{"name": "clear", "description": "Clear AFK", "type": "subcommand", "options": [
					{"name": "member", "description": "Member to clear", "type": "user", "required": true}
				]}
			]}
		]
	}`)
}
