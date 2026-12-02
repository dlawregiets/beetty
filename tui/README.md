# beetty TUI

A terminal client for Beetty, built with [Bubble Tea](https://github.com/charmbracelet/bubbletea)
and [Lip Gloss](https://github.com/charmbracelet/lipgloss). It uses the same
`config.json` as the Flutter clients, so topics, broker settings, templates and
the Beetty message envelope behave identically.

## Install

```bash
go install github.com/dlawregiets/beetty/tui/cmd/beetty@latest
```

The binary is named `beetty`.

From a checkout:

```bash
cd tui && go install ./cmd/beetty     # or: make tui-install
```

## Run

```bash
beetty                              # reads ~/.config/beetty/config.json
beetty --config ./config.json       # any other file
beetty --version
beetty --licenses                   # licenses of beetty and the modules it includes
```

Settings live in `~/.config/beetty/` (`$XDG_CONFIG_HOME/beetty/` when that is set):
`config.json` for the client and `server.json` for the embedded broker, so
neither needs a flag. Older versions kept `config.json` in
`~/.local/share/beetty/`; on the first start without `--config` it is copied to
the new place (the old file is left alone) and the TUI says so.

### Several brokers

The TUI connects to every broker in `config.json` that has at least one topic,
all at once, each with its own reconnect and backoff and the same `clientId`.
Every topic names its broker by id:

```json
{
  "version": 2,
  "clientId": "beetty-0123456789ab",
  "brokers": [
    {"id": "home", "name": "Home", "url": "mqtt://broker.local:1883",
     "username": "beetty", "password": "secret", "keepAliveSeconds": 60, "cleanSession": false},
    {"id": "work", "name": "Work", "url": "mqtts://mqtt.example.com:8883",
     "username": "", "password": "", "keepAliveSeconds": 120, "cleanSession": true}
  ],
  "topics": [
    {"id": "home-alerts", "name": "Home alerts", "broker": "home", "filter": "alerts/#", "qos": 1},
    {"id": "work-alerts", "name": "Work alerts", "broker": "work", "filter": "alerts/#", "qos": 2}
  ]
}
```

A message is matched only against the topics of the broker it arrived on, so
the same filter on two brokers is two independent topics. A broker shows by its
`name`, or its URL host when it has none. A topic without a `broker` is assigned
to the first broker.

**Migration.** A version-1 config (one `broker` object) is rewritten on start:
the broker becomes `{"id": "default", "name": "Default", …}`, every topic gets
`"broker": "default"`, and `version` becomes 2. The original file is first
copied to `config.v1.json` in the same directory (an existing backup is never
overwritten), and the TUI prints
`beetty: migrated <path> to multiple brokers (backup: <backup path>)`. Keys the
TUI does not know are kept. The top-level `broker` key is no longer written.

A config is not required to start. When no usable config exists (or it is
invalid), the TUI opens a **configuration screen** instead of exiting: the
broker list and the topic list. Saving writes `config.json` (mode 0600,
creating parent directories) and connects every broker. Press `c` at any time
to reopen it; your current settings are prefilled.

The broker list shows each broker's name, URL and connection state (`idle` when
no topic uses it). `tab` moves between the broker list and the topic list (↓
past the last broker and ↑ above the first topic do too). Both lists use the
same keys:

| Key | Action |
|---|---|
| `a` | add a broker (name, URL, username, password, keepalive, clean session) or a topic (name, filter, broker, QoS, notify, send, publish topic) |
| `enter` / `e` | edit the selected broker or topic |
| `x` / `delete` | remove the selected broker or topic |
| `ctrl+s` | save the config and reconnect |

A new broker's id is made from its name (`Home Lab` → `home-lab`, then
`home-lab-2`, …) and never changes, because topics refer to it. Removing a
broker that topics still use is refused (`<n> topic(s) still use this broker`),
and so is removing the last one. In the broker editor the password is masked
and `space` toggles clean session.

Dedupe settings on existing topics are preserved when you edit their name,
filter, broker, QoS, notify or send settings. The **Title template** and
**Body template** fields edit `templateTitle`/`templateBody`; leaving one blank
removes it, and a template that does not compile is refused with the error
before it is saved. In the topic editor
`space` toggles the notify and send fields, and on the **Broker** field
`space`, `←` and `→` pick the broker; a new topic starts on the first broker. With sending on, the publish topic (or the filter, when it is
blank) must be concrete (no `+` or `#`) and match the filter, so a wildcard
filter such as `opencode/#` needs a publish topic like `opencode/tui`.

Brokers can be reached over TCP (`mqtt://`, `mqtts://`) or over WebSockets
(`ws://`, `wss://`) — the same schemes the graphical clients accept, so a
config copied from the web client works as it is. Default ports follow the
scheme: 1883, 8883, 80 and 443. The URL's path is kept for brokers that serve
MQTT on a sub-path (for example `ws://broker.local:9001/mqtt`).

`tui/config.json` is gitignored because it holds broker credentials. Copy it from
the graphical client rather than committing it.

### Troubleshooting

- **Stuck on "Connecting…"**: brokers reject an empty `clientId` when
  `cleanSession` is false (MQTT 3.1.1 only allows an empty id for a clean
  session). The TUI now generates one and writes it back to the config; the
  generated value is printed on startup.
- **"Error: not authorized"**: wrong username/password in the config.
- **`mqtt://` URL but connection refused**: check the broker host/port; the TUI
  retries with backoff. With one broker the header shows its state; with
  several it shows `Connected` when all are up, otherwise `<k>/<n> connected`
  and the worst broker with its error. The setup screen's broker list shows
  each broker's state and last error.

## Keys

| Key | Action |
|---|---|
| `↑`/`k`, `↓`/`j` | move the selection |
| `tab` / `shift+tab` | next / previous topic view, starting with all topics |
| `g` / `G` | jump to newest / oldest |
| `enter` | open the message |
| `esc` | back, or clear the filter |
| `/` | filter by text |
| `d` / `D` | dismiss one / dismiss all in the viewed topic (or everything, seen from all topics) |
| `u` | undo the last dismissal (prompt clears after 5s) |
| `p` | toggle the raw payload (topics that opt in) |
| `c` | open the configuration screen (keys are listed there) |
| `b` | embedded broker status (with `--server`) |
| `s` | send a message to a topic that allows sending |
| `?` | help |
| `q` | quit |

`?` opens a key reference panel grouped by feed, screens and configuration.

The feed always shows a topic bar above the message list: `All` then each
configured topic, the viewed one highlighted. `tab` and `shift+tab` move
between them. `D` dismisses only the viewed topic; from `All` it dismisses
every message.

The circle before each row's topic is the read marker: filled `●` while unread,
hollow `○` once the message has been read — opened with `enter`, or left by
moving the selection with `↑`/`↓` (or `g`/`G`). Previewing it in the wide
layout's pane does not count as reading. A topic tab gets a `•` while another
topic still holds unread messages.

Wide terminals (≥100 columns) show the list on the left and the selected
message on the right — topic, timestamp, title, Markdown-rendered body
(headings, lists, code, blockquotes, links) and the topic — mirroring the
Flutter detail pane. Narrower terminals show one pane at a time; `enter` opens
the message and `esc` returns to the list.

## Sending

`s` opens the send screen for topics with sending enabled — the **Send** field
in the topic editor, `"publishEnabled": true` in `config.json`, or the
graphical client's **Send** switch. `tab` / `shift+tab`
pick the topic, type the message, `enter` sends and `esc` cancels.

The message is published as the Beetty envelope
(`{"clientId": "…", "message": "…"}`) with the topic's QoS, to its
`publishTopic`, or to its filter when that is blank. As in the Flutter client,
the target must be concrete (no `+` or `#`) and match the subscription filter,
and the topic's broker must be connected (otherwise `Not connected to <broker>`).
The message goes out through the topic's broker. The sent message loops back into the feed
marked "you", without a bell, and the status bar confirms "Sent to …".

## Embedded broker

`beetty` can also run its own MQTT broker (mochi-mqtt), so a single host can serve
a feed without installing Mosquitto:

```bash
mkdir -p ~/.config/beetty
cp server.example.json ~/.config/beetty/server.json   # then set credentials
chmod 600 ~/.config/beetty/server.json
beetty --server            # broker + TUI
beetty --server --no-tui   # broker only
```

Without `--server-config`, `beetty` uses `~/.config/beetty/server.json`, or
`./server.json` when only that one exists (where older versions looked).

Unless `--no-tui` is passed, the TUI opens against the broker it just started
and **no broker output is written to the terminal**: logs are captured in memory
and shown in the TUI (status screen → `l`). With `--no-tui` the broker prints its
listeners, users and logs to stderr as before.

When `--config` exists it is used exactly as written, including its broker URL
and credentials — running an embedded broker never overrides them, so point the
config at whatever broker you actually want to read. Without a client config the
TUI derives one from the embedded broker (its TCP address and first user) and
subscribes to `beetty/#`.

A websocket-only server needs `--no-tui` only when no client config exists,
since there is then no address to derive; with a config it can still start.

`server.json` is gitignored because it holds credentials. Configuration:

```json
{
  "tcp": {"address": ":1883", "tls": {"cert_file": "", "key_file": ""}},
  "websocket": {"address": ":9001", "tls": {"cert_file": "", "key_file": ""}},
  "authentication": {"users": [{"username": "beetty", "password": "change-me"}]},
  "log_level": "info"
}
```

- Omit `websocket.address` to disable the WebSocket listener; it serves the MQTT
  path any web client uses.
- Set `tls` on either listener to serve `mqtts://` / `wss://`; `cert_file` and
  `key_file` are required together.
- Authentication is mandatory: every client must present one of the configured
  users. `mochi-mqtt` compares passwords in plain text, so keep the file
  owner-readable only (`chmod 600 server.json`).
- `acl` on a user limits the topics it may use. Without rules (no `acl`, or an
  empty list) the user has full access.

### Access control (ACL)

```json
{
  "username": "phone",
  "password": "change-me-too",
  "acl": [
    {"filter": "beetty/private/#", "access": "deny"},
    {"filter": "beetty/#", "access": "readwrite"},
    {"filter": "opencode/#", "access": "read"},
    {"filter": "status/+/phone", "access": "write"}
  ]
}
```

- `access` is `readwrite` (publish and receive), `read` (subscribe and
  receive), `write` (publish only) or `deny`. `filter` is an MQTT filter; `+`
  and `#` work as in subscriptions, and `#` also matches its parent
  (`beetty/private/#` covers `beetty/private`).
- Rules are checked in order and the **first matching rule decides**, so put
  narrow rules (such as a `deny`) above broad ones. A topic no rule matches is
  denied.
- Publishing needs `write` or `readwrite`. A refused QoS 0 publish is dropped
  silently. MQTT 3.1.1 (what both Beetty clients speak) has no way to refuse a
  QoS 1/2 publish, so the broker disconnects that client, which then
  reconnects; MQTT 5 clients get a "not authorized" acknowledgement instead. Only
  turn on **Send** for a topic whose publish topic the user may write.
- A subscription is refused (SUBACK failure) unless a rule could grant it
  messages. Every message is checked again on delivery, so subscribing to
  `beetty/#` with the rules above never delivers `beetty/private/...`.
- `+` and `#` at the first level do not match `$`-topics such as `$SYS`, so
  they need their own rule. Shared subscriptions (`$share/<group>/…`) are
  checked against the filter after the group.
- A client whose Will (last-will message) names a topic the user may not
  publish to is refused at connect ("not authorized").
- Refused publishes, Wills and wildcard subscriptions are logged at `info`.
  Checks of a single topic (a subscription without wildcards, or a message
  filtered on delivery) log at `debug`, since deliveries repeat for every
  message.
- When `beetty --server` derives its own client config, it signs in as the first
  user, so keep that one able to read the topics the TUI shows.

`tui/server.example.json` has a full-access user and a restricted one.

While the TUI is running with `--server`, press `b` for the broker status screen
(listeners, users, log level, recent logs), `l` for the full broker log (last
few hundred lines), and `e` to edit the configuration:

- TCP and WebSocket listen addresses, log level.
- Users: `a` add, `enter`/`e` edit, `x` delete (passwords are masked).
- In a user, `tab` past the password moves to its **ACL rules**: `a` add,
  `enter`/`e` edit, `x` delete, `K`/`J` (or `shift+↑`/`shift+↓`) move a rule up
  or down. The rule editor has the filter and the access level
  (`space`/`←`/`→` cycle readwrite, read, write, deny). `ctrl+s` saves the
  user; the status screen lists each user's access.
- `ctrl+s` saves `server.json` and **restarts the broker** so it picks up the
  change. A restart that fails rolls back to the previous config, so a typo
  cannot leave you without a broker.

Point the TUI or a graphical client at the same host with the configured
credentials.

## Look

The TUI has one colour scheme, modelled on the
[Lip Gloss](https://github.com/charmbracelet/lipgloss) example layout:

- configuration, help and broker panels are solid purple cards, and the selected
  message is a purple card too;
- broker logs sit on a dark indigo console background, both in the broker
  card's recent-logs inset and in the full logs window (`l`);
- the footer is a status bar with the screen name in a pink segment, key hints,
  and the clock and quit key in violet segments;
- topics get bright accents (pink, cyan, green, yellow, lavender, orange), with a
  purple rule under the header.

Text on the cards and the status bar is checked for at least 4.5:1 contrast;
bold labels on the coloured segments for at least 3:1. A `"theme"` value in
`config.json` is kept when saving but no longer changes the colours.

Long values are wrapped inside panels — broker addresses, usernames and log
lines all break at the panel width, and the panels are clipped to the terminal
so containers never run off screen.

## Behaviour shared with the other clients

- Reads the same `config.json` (`brokers`, `topics`, `retention`,
  `notifications`, format version 2), applying the same defaults and migrating
  version-1 configs the same way.
- Keeps one connection per broker with topics; topics subscribe and send only
  on their own broker.
- Unwraps the `{clientId, message}` envelope and marks your own loopback
  messages so they can be identified.
- Applies `templateTitle`/`templateBody` (`{{path | filter}}` with the same
  filters as the Flutter client: `date(pattern)`, `timeago`, `duration`,
  `truncate(n)`, `default(x)`, `join(sep)`, `upper`, `lower`, `json`,
  `number(decimals)`). A template that does not compile falls back to the
  message as-is.
- Deduplicates by the configured id path, falling back to a payload hash per
  dedupe window, separately per broker.
- Rings the terminal bell and posts a desktop notification (via
  [beeep](https://github.com/gen2brain/beeep)) for topics with **Notify**
  enabled, for non-retained messages that did not come from this client.
- Connects with `cleanSession` from the config (persistent session by default),
  so messages published while the TUI is closed are delivered on reconnect by
  the broker (QoS 1/2).

Not implemented yet: schema validation, notification burst limits and sound,
history persistence, and publishing.

## Test

```bash
cd tui && go test ./...     # or: make tui-test
```
