*This activity has been created as part of the 42 curriculum by flaumond, mosimon.*

# TAP — The Answer Protocol

A multiplayer text adventure (MUD) written in Go: a TCP server implementing the 42TAP protocol (RFC 42TAP, protocol version 1), a command-line client and a graphical client.

## Description

Players connect to the server, pick a unique name and explore a small fantasy village together. They can move between rooms, pick up and drop items, talk to NPCs, chat (globally, per room or per group), form groups, fight hostile NPCs and complete quests.

- **World**: 8 rooms (a loop `square → bakery → library → tavern → square`, plus a branch `square → gate → forest → cave`), 5 NPCs (3 friendly, 2 hostile), 5 items (4 obtainable), 2 quests. The whole world is described in `data/world.json`; nothing is hardcoded.
- **Server**: one goroutine per client, a single shared state protected by one mutex, and a non-blocking outgoing queue per client.
- **Clients**: a CLI client (`make run-client`) and a GUI client (`make run-client-gui`).

## Instructions

Requirements: Go 1.22+ (uses `math/rand/v2`, `slices`, `maps`), `make`, `curl`. If Go is not installed, `make install` downloads it into `/goinfre/<login>` (`GO_VERSION` and `GOINFRE` can be overridden); the Go caches and modules also go there, and every `make` target uses this Go. The GUI client uses [Fyne](https://fyne.io), which also needs a C compiler and the system graphics libraries (OpenGL / X11).

```
make help           # list all targets (default)
make install        # download Go into /goinfre/<login> if missing, then the Go dependencies (fyne, ...)
make build          # compile server, CLI and GUI into bin/ (tap-server, tap-cli, tap-gui)
make run-server     # start the server on :4242 (run from the project root)
make run-client     # start the CLI client on localhost:4242
make run-client-gui # start the GUI client
make demo           # build, start the server in the background and open the GUI
make lint           # gofmt + go vet
make clean          # remove bin/ and the Go build cache
```

Extra flags can be passed with `ARGS`, and the CLI target can be pointed at another server:

```
make run-server ARGS="-world data/world.json"
make run-client HOST=10.0.0.5 PORT=4242
```

The clients are optional; any TCP tool works:

```
go run ./cmd/server            # world: data/world.json (flag -world to change it)
nc localhost 4242
CONNECT alice
LOOK
```

The server must be started from the project root so that `data/world.json` can be found.

### Commands

| Command | Description | Success reply |
|---|---|---|
| `CONNECT <name>` | choose a unique name | `OK connected` |
| `LOOK` | describe the current room | `OK {"room":{…},"players":[…],"items":[…],"npcs":[…]}` |
| `MOVE <dir>` | go through an exit | `OK room=<id>` |
| `CHAT GLOBAL\|ROOM\|GROUP <text>` | send a message | `OK` |
| `WHO` | number of connected players | `OK players=<n>` |
| `GROUP CREATE\|INVITE\|JOIN\|LEAVE` | group management | `OK …` |
| `TAKE <item>` / `DROP <item>` / `INVENTORY` | items | `OK taken=<id>` / `OK dropped=<id>` / `OK [..]` |
| `TALK <npc>` | talk to an NPC | `OK <dialogue>` |
| `ATTACK <npc>` / `DEFEND` / `FLEE` / `STATUS` | combat | `OK {…}` |
| `QUEST <npc>` / `QUESTS` | quests | `OK {…}` / `OK [..]` |
| `QUIT` | disconnect | `OK bye` |

Command names are case-insensitive. Items and NPCs can be designated by full ID (`item.herbs`), short ID (`herbs`) or name (`Herbs`), case-insensitively.

## Architecture

```
cmd/server/main.go            server entry point (flag -world)
cmd/cli/                      CLI client (flags -host, -port)
cmd/gui/                      GUI client (Fyne)
internal/server/
  server.go                   Listen, handleConn, dispatch
  client.go                   Client: send (non-blocking), writeLoop, close
  model.go                    all types (Server, Client, Room, Item, NPC, Quest, JSON responses)
  world_loader.go             loadWorld, validateWorld, buildWorld, NewFromFile
  basic_command.go            CONNECT, QUIT, LOOK, MOVE, WHO
  broadcast.go                broadcast helpers, CHAT
  item_command.go             TAKE, DROP, INVENTORY
  npc_command.go              TALK
  group_command.go            GROUP
  combat_command.go           ATTACK, DEFEND, FLEE, STATUS
  quest_command.go            QUEST, QUESTS, quest hooks
data/world.json               the world
bin/                          binaries produced by `make build`
```

## Technical Choices

- **Concurrency model**: one goroutine reads each connection (`bufio.Scanner`, 1024-byte lines) and one goroutine writes to it (`writeLoop`). All shared state (clients, rooms, NPCs, groups) is protected by **one `sync.Mutex`** on `Server`: lock, mutate the state, queue the messages, unlock. Chosen for simplicity and to avoid lock-ordering bugs.
- **Non-blocking sends**: each client has a buffered `outbox` channel (64 messages). `send` never blocks; if the queue is full, the client is considered too slow and its connection is closed, so one slow client cannot freeze the server or the broadcasts.
- **Broadcast helpers** are always called with the mutex already held (they never lock), which avoids self-deadlock.
- **Disconnection**: the player is removed from the server state (clients map, group, room) *before* `EVT ROOM PRESENCE LEAVE` is broadcast, as required by the RFC.
- **Unique items**: an item exists in exactly one place (a room or one inventory). A completed delivery quest puts the item back in its room so that other players can still do the quest.
- **World validation**: before the server starts, `validateWorld` checks unique IDs, existing exits, items and NPCs, unique placement of items, an existing start room, at least 8 rooms, and valid quests (existing giver and target, type `fetch` or `defeat`, count ≥ 1, at least 2 quests).
- **Combat**: turn-based. Each `ATTACK` is one round with random initiative (the faster side strikes first). Player damage is 5–15 (10% chance of a critical hit ×2), NPC damage 3–10. `DEFEND` halves the next incoming damage; `FLEE` has a 50% success rate (a failed flee gives the NPC a free attack). A defeated player respawns in the start room with 50 HP. A defeated NPC disappears and respawns 30 s later. Players in combat cannot `MOVE` (`409 IN_COMBAT`).
- **Quests**: `fetch_herbs` (baker: bring `item.herbs`, delivered by talking to the baker) and `defeat_wolves` (guard: defeat 2 wolves, progress is automatic). A completed quest heals the player (`reward_hp`) and sends `EVT QUEST COMPLETED <quest_id>`.

## Protocol Implementation

The server follows the RFC for everything it specifies. Where the RFC and the subject PDF disagree (the PDF shows JSON examples for `WHO`, `TALK` and `LOOK`), **the RFC text is followed**, for interoperability with other groups.

Choices left free by the RFC, documented here:

| Code | Name | Used for |
|---|---|---|
| 100 | `UNKNOWN_COMMAND`, `EMPTY_NAME`, `BAD_NAME`, `ALREADY_CONNECTED`, `BAD_ARGS`, `BAD_CHARS`, `BAD_SCOPE`, `ITEM_NOT_OBTAINABLE` | malformed or refused requests |
| 101 | `NOT_CONNECTED` | any command other than `CONNECT`/`QUIT` before connecting |
| 202 | `PLAYER_NOT_FOUND` | `GROUP INVITE` of an unknown player |
| 403 | `NOT_INVITED` | `GROUP JOIN` without an invitation |
| 409 | `IN_COMBAT` | `MOVE` or starting another fight while in combat |
| 410 | `NOT_IN_COMBAT` | `DEFEND`/`FLEE` outside combat |
| 900 | `INTERNAL_ERROR` | unexpected server error |

Standard RFC codes used: 201 `NAME_IN_USE`, 301 `NO_EXIT`, 401 `NOT_IN_GROUP`, 402 `ALREADY_IN_GROUP`, 404 (`ITEM_NOT_FOUND`, `ITEM_NOT_IN_INVENTORY`, `NPC_NOT_FOUND`), 405 `NPC_NOT_HOSTILE`, 406 `NO_QUEST_AVAILABLE`.

Extensions:
- `EVT ROOM COMBAT <player> <npcID> <damage> <npcHP>`: sent to the other players in the room after each combat round.
- `EVT QUEST COMPLETED <quest_id>`: sent to the player when a quest is completed.
- `ATTACK` reply: `OK {"attacker_hp":..,"target_hp":..,"damage":..,"status":"combat|victory|defeated"}`; `DEFEND` → `OK {"status":"defending"}`; `FLEE` → `OK {"status":"fled"}` or the combat JSON; `STATUS` → `OK {"hp":..,"max_hp":..,"status":"healthy|wounded|combat"}`.
- Player names containing spaces or control characters are rejected. Lines are accepted with `\n` or `\r\n` and sent with `\n`.

## Testing

- **Static checks**: `make lint` runs `gofmt -l .` and `go vet ./...`; both pass.
- **Manual tests**: the server was tested with several clients connected at the same time (CLI client, GUI client and `nc`): connection errors and unique names, `WHO`, `QUIT` and abrupt disconnection, `LOOK`, movement events, items, `TALK`, the three chat scopes, groups, combat (including the events seen by a second player in the room), flee and both quests.

## Logging

*(to be completed after the logging step: structured JSON logs with `log/slog`, connection logs with IP, one entry per command with player name, responses and error codes, world changes, quest events, INFO/WARN/ERROR levels, flood detection.)*

## Known Limitations

- Single shared mutex: simple and correct, but not designed for thousands of players.
- The world is loaded once at startup; changing `world.json` requires a restart.
- Quest rewards are limited to healing (items are unique instances).
- Player progress (inventory, quests) is not persisted after disconnection.

## Resources

- RFC 42TAP and the 42 subject "TAP – The Answer Protocol".
- Go documentation: `net`, `bufio`, `sync`, `encoding/json`, `log/slog`.
- *A Tour of Go* and *Effective Go*.

**AI usage**: an AI assistant was used as a tutor to learn Go, to review code written by the team and to suggest test scenarios. The server code was written by the authors, who understand all of it.