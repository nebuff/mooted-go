# mooted-go documentation

`mooted-go` is a Go client for the Mooted chat API. It covers bot REST calls,
interaction responses, gateway event long polling and webhook messages. Mooted
is not Discord. The API uses integer IDs, Mooted JSON shapes and the
`Authorization: Bot <token>` header for bot requests.

Go 1.24 or newer is required.

## Install

```sh
go get github.com/nebuff/mooted-go
```

## Quick start

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/nebuff/mooted-go"
)

func main() {
	client := mooted.New(os.Getenv("MOOTED_BOT_TOKEN"), mooted.WithUserAgent("my-bot/1.0"))

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	me, err := client.GetCurrentBot(ctx)
	if err != nil {
		log.Fatal(err)
	}

	msg, err := client.SendMessage(ctx, 100, mooted.MessageOptions{
		Content: fmt.Sprintf("Hello from %s", me.Name()),
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Message ID:", msg.ID)
}
```

Every API method takes a `context.Context` as its first argument. A `Client` is
safe for concurrent use. The default base URL is
`https://mooted.app/api/v1`.

## Pages

- [Client and options](client.md): creating a client, options, rate limit
  handling, `Optional`, `Null` and `Ptr` helpers, paging options and discovery.
- [Messages](messages.md): sending, editing and deleting messages, replies,
  embeds, components, allowed mentions, reactions, pins, typing and direct
  messages.
- [Channels](channels.md): channels, categories, permission overwrites and
  private channels.
- [Communities](communities.md): communities, invites, emojis, stickers, the
  audit log, the bot's own community profile and leaving a community.
- [Members](members.md): members, users, presences, search, kick, ban,
  nickname and timeout.
- [Roles](roles.md): listing, creating, editing and deleting roles, and
  assigning roles to members.
- [Commands and interactions](commands.md): slash commands, interaction
  responses, modals, autocomplete, buttons and menus.
- [Forums and polls](forums-polls.md): forum posts, replies, polls and poll
  results.
- [Events and voice](events-voice.md): community events, voice states, moving
  members and disconnecting members.
- [Gateway](gateway.md): `Info`, `Poll`, `Run`, `RunFrom`, cursors, event types
  and reconnect behavior.
- [Webhooks](webhooks.md): `WebhookClient`, webhook management and `on_press`
  buttons.
- [Permissions](permissions.md): permission constants and what each one allows.
- [Errors](errors.md): `APIError`, error code constants, `RetryAfter` and
  `UserMessage`.

The repository root `README.md` is the short project overview. This folder is
the detailed guide.
