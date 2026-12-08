# Beetty

Beetty is a personal MQTT notification feed for **Android**, **macOS**, **web**,
and **terminal**. It subscribes to configured topics, parses each payload as JSON, and
renders JSON messages with a small template language before showing them in a
feed. It can also publish a message to a subscribed topic, so multiple devices
on the same broker can share links and notes.

The Android/macOS/web client is the Flutter app in [`flutter_app/`](flutter_app/).
On Android it runs a native foreground service so the MQTT connection survives the UI
being backgrounded or the screen being off.

The TUI in [`tui/`](tui/) is written in Go (day job) and embeds a [Mochi](https://github.com/mochi-mqtt/server)
MQTT server if needed.

## About

I use MQTT for a lot of messaging around the house. I wanted an app that fit my
needs of how I wanted to receive messages from different MQTT topics.

A few of my typical use cases for MQTT messaging:

* My homegrown BBQ thermometer so I don't overcook my meat and the grill temps stay in range
* [pi-mqtt-notify](https://github.com/dlawregiets/pi-mqtt-notify) for coding harness notifications
* Tasmota devices (outlets)

## Name

Beetty is named after [Beetty Dick](https://en.wikipedia.org/wiki/Beetty_Dick),
Town-Crier of Dalkeith, Scotland.

## Features

- One MQTT broker, MQTT 3.1.1 over `mqtt://` / `mqtts://` or `ws://` /
  `wss://`. Browsers can only use WebSockets; the native and terminal
  clients support all four schemes.
- Exact topics and wildcards (`+`, `#`), per-topic QoS.
- Every payload is parsed as JSON; JSON messages can use per-topic title/body
  templates with filters, and non-JSON payloads are shown as-is.
- Persistent feed with configurable retention (Flutter clients; the TUI keeps
  the feed in memory).
- Dismiss from the feed or from the notification action; redelivery is suppressed.
  Dismissing (including **Dismiss all**) can be undone from the snackbar.
- Filter the feed by text or by topic, with day separators from Today back.
- Copy or share a message body from the detail page.
  A **Dismiss all** button in the feed clears everything at once (with
  confirmation).
- Send a text message or link to any topic marked as sendable.
- Sent messages are wrapped in a Beetty envelope carrying the sender's client
  ID. The sending device stores its own message in the feed but never
  notifies (or sounds) for it; other devices notify as usual.
- Android share-sheet target: share a link/text from another app and compose it in Beetty.
- Open a URL from a received message in the platform browser.
- URLs in message text are rendered as clickable, underlined links.
- Message bodies render Markdown (bold, lists, code, links) in the detail
  view; the feed preview shows the same text without formatting. Remote
  images are never loaded from message payloads.
- Android foreground service with an ongoing connection notification.
- Per-topic notification opt-in with burst summaries on Android and macOS.
- Message tone on arrival for macOS and web, picked in Settings (Off, Chime,
  Bell, Ping, Blip), with a preview button. Android uses the system notification
  sound instead.
- Lock-screen privacy toggle on Android; privacy mode for Mac alerts.
- In-app settings plus ZIP config import/export (passwords excluded).
- Two-pane feed on tablets and desktop; single-pane on phones.
- Web build with browser local storage, drift WASM storage, and browser
  notifications.

## Screenshots

<img width="1280" height="716" alt="Beetty web main screen" src="https://github.com/user-attachments/assets/c013e7b5-8920-4454-8444-c09baa395cb1" />

<img width="1280" height="716" alt="Beetty web config" src="https://github.com/user-attachments/assets/9fab1bc3-fe3e-4c3d-8742-a23db534ec06" />

## Project layout

```
flutter_app/ Flutter client: Android, macOS, and web
tui/         Terminal client (Go, Bubble Tea + Lip Gloss)
fixtures/    OpenCode example payloads used by tests
tools/       Local broker, publisher, F-Droid generator, and icon generators
docker/      nginx config for the web container (see Dockerfile)
.toolchains/ Local SDK/JDK/Flutter/keystore (gitignored)
```

## Toolchain

- JDK 21 (Temurin is fine) for Android builds
- Android SDK platform 36 + build-tools 36.1.0
- Flutter 3.47.9, pinned in [`flutter_app/.fvmrc`](flutter_app/.fvmrc)
- Xcode on macOS for the Mac build
- Bun for the local broker and publisher helpers

`scripts/env.sh` points at the local toolchain in `.toolchains/` when present,
otherwise it uses your system JDK and Android SDK:

```bash
source scripts/env.sh
```

The Android SDK is found through `ANDROID_HOME`, so no `local.properties` is
needed; Flutter writes its own on demand.

### Build and install Android

```bash
make apk                       # flutter build apk --release
adb install -r flutter_app/build/app/outputs/flutter-apk/app-release.apk
```

`make apk` builds the release APK without touching the version. Release APKs
are arm64-only, which keeps them around 22 MB instead of ~63 MB with three
copies of the Flutter engine. Debug builds keep every ABI, so emulators still
work; to package every ABI in a release, run
`./gradlew app:assembleRelease -PbeettyAllAbis=true` from `flutter_app/android`.

For a debug build on a connected device, use `flutter run -d <device>`. Debug
builds get the application id suffix `.debug`, so they install next to a release
build, and always use the debug key.
`android/app/build.gradle.kts` signs release builds with
`.toolchains/keys/keystore.properties` (the personal key in
`.toolchains/keys/beetty-release.jks`, gitignored) and falls back to the debug key
when that keystore is missing. A debug-key-signed APK cannot update an install
signed with the release key. For an unsigned APK to sign elsewhere, run
`./gradlew app:assembleRelease -PbeettyUnsigned=1` from `flutter_app/android`.
Keep the personal keystore: Android updates require the same signing key.

### Build and run the web client

```bash
cd flutter_app
source ../scripts/env.sh
flutter pub get
flutter run -d chrome
```

Release build:

```bash
scripts/web-build.sh              # release build
scripts/web-build.sh --serve      # build, then serve on http://localhost:8080
```

Or by hand:

```bash
cd flutter_app
flutter build web --release
python3 -m http.server 8080 --directory build/web
```

Open `http://localhost:8080`. Browsers cannot use raw MQTT TCP, so configure a
WebSocket listener on the broker and enter a `ws://` or `wss://` URL in
Settings (for example `ws://broker.local:9001/mqtt`). Use `wss://` when the app
is served over HTTPS. Config lives in browser local storage;
messages use drift's WASM SQLite backend. See
[`flutter_app/README.md`](flutter_app/README.md) for details.

### Terminal client (TUI)

A Go client lives in [`tui/`](tui/README.md) and reads the same `config.json` as
the Flutter clients:

```bash
go install github.com/dlawregiets/beetty/tui/cmd/beetty@latest   # binary: beetty
beetty                                                         # uses ~/.config/beetty/config.json
beetty --config ./config.json
```

It renders the same feed layout with Lip Gloss (header, connection state, day
grouped messages, two panes from 100 columns), applies the same envelope,
templates and dedupe rules, and rings the terminal bell and posts a desktop
notification instead of playing a sound. No config is required to start:
without one it opens a setup screen for brokers and topics, and `c` reopens it
while running. Keys: `↑↓`/`jk` move,
`enter` opens, `d`/`D` dismiss, `u` undo, `/` filter, `p` payload, `s` send,
`?` help, `q` quit.

It can also run an embedded, authenticated MQTT broker (mochi-mqtt):

```bash
cp tui/server.example.json tui/server.json   # set credentials; the file stays private
beetty --server --server-config tui/server.json          # broker + TUI
beetty --server --server-config tui/server.json --no-tui  # broker only
```

The TUI uses `--config` as written when that file exists; the embedded broker
never overrides its broker URL or credentials.

From a checkout: `make tui` builds `tui/bin/beetty`, `make tui-install` installs
it, and `make tui-test` runs its suite (also part of `make check` when Go is
installed). Both build with plain `go build`/`go install`, so the version comes
from the checkout: `go install ...@v1.8.3` reports `1.8.3`, a local build
reports its commit (`dev-4db6da0`, `-dirty` with uncommitted changes).

### Run the web client in Docker

`compose.yaml` builds the client from source and serves it with nginx, so no
Flutter install is needed locally:

```bash
docker compose up --build -d     # build, then serve in the background
docker compose logs -f web
docker compose down
```

Then open `http://localhost:8080`. `WEB_PORT` changes the published port and
`FLUTTER_VERSION` overrides the version pinned in `flutter_app/.fvmrc`; both are
read from the environment, for example `WEB_PORT=9000 docker compose up --build`.

Without compose, the same image is one `docker build`:

```bash
docker build -t beetty-web .
docker run --rm -p 8080:80 beetty-web
```

The build follows the Flutter version pinned in `flutter_app/.fvmrc`; override
it with `docker build --build-arg FLUTTER_VERSION=3.47.9 -t beetty-web .`. The
first build downloads the SDK and web engine artifacts, so it needs network.

The container serves plain HTTP. Put TLS in front of it when the app must be
served over HTTPS, and keep the broker's WebSocket listener in mind: `ws://`
works on a trusted LAN, `wss://` is required from an HTTPS page.

### Package macOS

The Flutter client is the current one. Build it on a Mac with Xcode:

```bash
scripts/mac-flutter-build.sh            # release .app
scripts/mac-flutter-build.sh --dmg      # release .app plus a compressed DMG
scripts/mac-flutter-build.sh --debug --open
```

The helper checks for a full Xcode install (command line tools alone cannot
build an app), warns when the Flutter SDK differs from the version pinned in
`flutter_app/.fvmrc`, and prints the built architectures and signature. Output
is `flutter_app/build/macos/Build/Products/Release/Beetty.app`; `--dmg` also
writes `flutter_app/build/macos/dmg/Beetty-<version>-<archs>.dmg`.

Release builds default to a universal binary. Signing is ad-hoc
(`CODE_SIGN_IDENTITY = "-"`), so Gatekeeper blocks the app on other machines
until it is signed with a Developer ID and notarized.

## Configure

Open **Settings** in the app.

1. Add a broker (or edit the default one) with its URL, for example
   `mqtt://broker.local:1883` or `mqtts://broker.example.com:8883`. Add more
   brokers to listen to several at once.
2. Add a topic, pick its broker, and use a filter such as `opencode/#`.
3. Set optional title/body templates; they apply when the payload is JSON.
4. Enable **Notify for this topic** if you want notifications on Android or macOS.
5. Save. The connection restarts with the new config.

On macOS and web the Notifications card also chooses the message tone. It plays
in the app when a message triggers a notification, so it follows the per-topic
**Notify** opt-in; **Preview** auditions the selected tone, and **Off** silences
it. Android has no tone picker: its notifications already play the system sound,
which is chosen in Android's own settings.

The OpenCode publisher uses `opencode/{kind}` topics and publishes a JSON
payload with fields such as `kind`, `title`, and `body`. See
`/home/you/code/opencode-mqtt-notify` for the publisher and
`fixtures/examples/` for samples.

### Config files

- Android: app-private `files/config.json`; SQLite under `databases/beetty.db`.
- macOS: `~/Library/Application Support/Beetty/config.json`
- Linux dev: `~/.local/share/beetty/config.json`
- Web: browser local storage (`beetty.config`)

A sample is in `examples/config.example.json`.

### Multiple brokers

Both clients connect to every broker in `brokers` that has at least one topic,
at the same time, each with its own reconnect. Each topic names its broker by
`id`, subscribes only there, and sends through it; the same filter on two
brokers is two separate topics.

```json
{
  "version": 2,
  "brokers": [
    {"id": "home", "name": "Home", "url": "mqtt://broker.local:1883", "username": "", "password": "", "keepAliveSeconds": 60, "cleanSession": false},
    {"id": "work", "name": "Work", "url": "mqtts://mqtt.example.com:8883", "username": "", "password": "", "keepAliveSeconds": 60, "cleanSession": false}
  ],
  "topics": [
    {"id": "home-alerts", "name": "Home alerts", "broker": "home", "filter": "alerts/#", "qos": 1},
    {"id": "work-alerts", "name": "Work alerts", "broker": "work", "filter": "alerts/#", "qos": 1}
  ]
}
```

Older configs (version 1, a single `broker` object) are migrated when a client
loads them: the broker becomes `{"id": "default", "name": "Default", …}` and
every topic is assigned to it. The original is kept as `config.v1.json` next to
`config.json` (on the web, under the local-storage key `beetty.config.v1`).
Importing a version-1 export bundle migrates it the same way. A migrated config
cannot be read by older app versions, so update every client you share it with.

Broker passwords are stored in the app-private config file. Config export
removes every broker's password and the client ID. Use TLS and a dedicated MQTT credential if
the broker is not fully trusted. Keychain/Keystore-backed secrets are not
implemented yet.

### JSON messages

- Every payload is decoded as JSON. A JSON message can be rendered with the
  topic's title/body templates; a plain-text payload is shown as-is.
- The feed pretty-prints JSON. Messages that are not JSON keep their exact
  text.
- The message detail hides the raw payload unless the topic enables **Show raw
  payload**; when enabled it starts collapsed and expands on tap.

### Templates

Templates apply when the payload (or the text inside a Beetty envelope) is JSON.
Syntax:

```
{{path.to.field}}
{{field | filter}}
{{field | filter(arg) | anotherFilter}}
```

Paths use dots and array indexes, for example `detail.fields[0].key`.

Filters:

| Filter | Example | Behavior |
| --- | --- | --- |
| `date(pattern)` | `{{timestamp \| date("yyyy-MM-dd HH:mm")}}` | Formats an ISO timestamp in local time |
| `timeago` | `{{timestamp \| timeago}}` | `5m ago`, `2h ago` |
| `duration` | `{{durationMs \| duration}}` | Milliseconds → `48s`, `1h 2m` |
| `truncate(n)` | `{{body \| truncate(80)}}` | Adds an ellipsis |
| `default(x)` | `{{sessionTitle \| default("—")}}` | Fallback for missing/blank values |
| `join(sep)` | `{{detail.resources \| join(", ")}}` | Joins arrays |
| `upper` / `lower` | `{{kind \| upper}}` | Case conversion |
| `json` | `{{detail \| json}}` | Compact JSON |
| `number(decimals)` | `{{durationMs \| number(1)}}` | Numeric formatting |

Missing fields render as empty; a template with a compile error falls back to
the raw message. The topic editor shows template errors before saving.

## Sending messages

A topic can be used as a send channel. In the topic editor enable **Allow sending
from this device**. The publish topic defaults to the subscription filter; it must
be a concrete topic (no `+` or `#`) and must match the filter, so the sending
device also receives the message back from the broker.

Example shared-link topic:

```
Name:        Shared links
Filter:      beetty/share
Publish:     beetty/share
QoS:         1
Allow sending: on
```

Tap **Send** in the feed, choose the topic, paste a link or type a message, and
send. Every device subscribed to `beetty/share` receives it, including the
sending device, which stores the message without notifying for it. URLs in the
message body are underlined and clickable; the message detail also has an
**Open link** action.

On Android, sharing text or a URL from another app lists Beetty in the share sheet
and opens the send screen with the text prefilled.

Every composed message is wrapped in a Beetty envelope carrying this client's ID
alongside the exact text. Receivers unwrap the envelope and use the client ID to
suppress notifications for their own looped-back messages. If the composed text
is itself JSON, it is rendered with the topic's templates.

### Offline messages

Clients connect with a persistent session (`cleanSession: false`) under their
stable client ID, so the broker holds onto messages published while a device
is offline and delivers them when it reconnects. Three things have to hold:

- The subscription needs QoS 1 or 2 (the per-topic **QoS** setting; it
  defaults to 1). QoS 0 topics only receive live messages.
- The message must be published at QoS 1 or 2. Sends from the app use the
  topic's QoS; external publishers must do the same.
- The broker must keep persistent sessions. Mosquitto does by default, but a
  broker restart wipes them unless broker-side persistence is enabled.

## macOS notifications

The Mac app posts Notification Center alerts through
`flutter_local_notifications` for topics with **Notify for this topic** enabled.

- Alerts are attributed to **Beetty** and arrive while the window is hidden;
  closing the window only orders it out, so the app keeps listening.
- Run the app bundle (`scripts/mac-flutter-build.sh --open`) or
  `flutter run -d macos`; both have a bundle identity, which macOS needs before
  it will show alerts for the app.
- macOS asks for notification permission on first launch. If alerts are missing,
  check **System Settings → Notifications → Beetty** and allow them.
- Retained messages do not notify, matching Android, and neither do a device's
  own sent messages.
- Burst limiting and summary alerts use the same
  `burstWindowSeconds`/`burstMax` settings as Android.
- The desktop has no cross-platform lock-screen signal, so
  `hideContentOnLockscreen` acts as a privacy mode: alerts show the topic name
  and `New message`, never the message title or body.

## Android background behavior

The foreground service owns the MQTT connection, not the Activity. It:

- shows a low-importance ongoing connection notification;
- keeps reconnecting with exponential backoff (1 s doubling to at most
  5 minutes between attempts);
- pauses while the phone has no network ("Waiting for network") and reconnects
  as soon as it returns, and reconnects at once when the default network
  changes (Wi-Fi to mobile data, say);
- with **Background on Wi-Fi only** (Settings → Connection, config key
  `"backgroundWifiOnly": true`) pauses on mobile data while the app is in the
  background ("Paused until Wi-Fi") and resumes when you open the app or join
  Wi-Fi or Ethernet;
- posts high-importance message notifications for opted-in topics;
- supports a **Dismiss** notification action that marks the message dismissed
  and suppresses redelivery;
- starts on boot if at least one topic is configured;
- stops when **Stop listening** is used in Settings.

Battery: every MQTT keepalive ping wakes the phone's radio, so new brokers and
brokers without a `keepAliveSeconds` get 300 seconds in the native apps (60 in the browser,
where WebSocket proxies often drop connections idle for a minute). Brokers
saved with an explicit value keep it; raise it in the broker editor if the app
drains the battery.

Caveats:

- Android/OEM battery managers can still kill background work. If necessary,
  exempt Beetty from battery optimization.
- On Android 13+ the app asks for notification permission. The current test
  tablet runs LineageOS 18.1 (Android 11 / API 30), where no runtime permission
  is required.
- Android 14+ requires the declared `specialUse` foreground-service type; it is
  in the manifest. This is a personal sideload build, not a Play Store release.
- A force-stop from system settings stops the service; normal task removal does
  not.

## Design mockups

The `mockups/` directory contains interactive HTML/CSS design directions for the
feed. Serve it with:

```bash
python3 -m http.server 8080 --directory mockups
```

Open `http://broker.local:8080` from another computer on the LAN. The page
supports direction/device switching, message selection, dismissal, send, and
settings, plus `?concept=aurora|signal|canvas&device=phone|tablet|desktop`.

## Local development broker

```bash
bun install
bun tools/dev-broker.ts                 # listens on 0.0.0.0:1883
bun tools/publish.ts opencode/finished fixtures/examples/finished.json
bun tools/publish.ts opencode/failed '{"kind":"failed","id":"evt_bad_1","detail":{}}'
```

Point the app at `mqtt://<this-server-ip>:1883`. The broker is unauthenticated;
use it only on a trusted network.

## Local CI

```bash
make check   # shell/python syntax, flutter analyze, flutter test (~30 s)
make ci      # the above plus release web and APK builds (~1 min)
```

Both delegate to `scripts/ci.sh`, which sources `scripts/env.sh` and works
offline once dependencies are fetched. CI never bumps the version and never
writes build artifacts into the tree.

Release preparation has its own targets:

```bash
make release                          # both clients
make release COMPONENTS=tui           # the terminal client alone
make release COMPONENTS=flutter_app   # the Flutter app alone
make release DRY_RUN=1                # print the next version and commit
make changelog                        # backfill old v* tag sections
```

`make release` derives the next version from the Conventional Commits since the
last `v*` tag (`feat` bumps minor, `!` or a `BREAKING CHANGE:` footer bumps
major, everything else bumps patch), updates `VERSION`,
`flutter_app/pubspec.yaml` and `CHANGELOG.md`, and commits exactly those files
with the subject `release: v<version>` and a `Components:` line naming the
selected clients. It does not tag and does not push.

No git hooks are installed. Hosted CI runs the same scripts:
[`.github/workflows/ci.yml`](.github/workflows/ci.yml) runs `scripts/ci.sh --full`
on every pull request and on `main`, plus the macOS app build on `main`.

### Release

`VERSION` holds the one version number. `make release` updates every copy, so
nobody edits a version file by hand. The TUI and the Flutter app can ship
together or separately; each release still uses the next repo version.

```bash
make release DRY_RUN=1                         # preview
make release                                   # both clients
make release COMPONENTS=tui                    # terminal only
make release COMPONENTS=flutter_app            # Flutter app only
make check                                     # quality gates before push
git push                                       # plain push; CI tags
```

Pushing `release: v<version>` to `main` runs
[`.github/workflows/release.yml`](.github/workflows/release.yml). It checks
that the commit subject, `VERSION`, `CHANGELOG.md` and the selected tags all
agree, builds the selected clients, and only then creates `v<version>` and
their component tags: `tui/v<version>` for the terminal client (the Go module
tag for the nested `tui/` module) and `flutter_app/v<version>` for the Flutter
app. Only those clients are built: `beetty` binaries for the terminal, the
arm64 APK, web bundle and macOS DMG for the Flutter app. One GitHub release holds
the assets of that release plus `SHA256SUMS.txt`.

`make release` fetches tags first, because the workflow creates them on the
remote. If that fetch fails (offline), run `git fetch --tags origin` before the
next release. A major version also needs the nested Go module path migrated to
`/v2` (or the matching suffix) before the terminal client can ship at that
version; `make release` refuses the TUI until `tui/go.mod` matches.

Never create or push a release tag by hand. A pushed tag does not trigger a
release: the workflow only runs on a push to `main`. Android's `versionCode` is
derived from the version as `major * 1_000_000 + minor * 1_000 + patch`, so it
only goes up and is not kept by hand.

The APK is signed with the debug key unless the `KEYSTORE_BASE64`,
`KEYSTORE_PASSWORD`, `KEY_ALIAS` and `KEY_PASSWORD` repository secrets hold a
release keystore; the macOS DMG is ad-hoc signed and not notarized.

A release with nothing user-visible gets `- No user-visible changes.` under its
heading, so the release commit is never empty.

## Disk space

Long-lived checkouts accumulate tens of GB of ignored build state.
`scripts/clean-artifacts.sh` lists it with sizes, asks, then deletes everything
regenerable: Flutter `build/` and `.dart_tool/`, Gradle caches, the npm cache,
`tui/bin/`, and any APKs an older local script left in `apks/`. The emulator,
SDKs, JDK and pub cache stay. Next build re-downloads Gradle and its
dependencies.

```bash
scripts/clean-artifacts.sh --dry-run   # show sizes only
make clean                             # ask, then remove
```

## Tests

```bash
cd flutter_app
flutter test
flutter analyze
flutter build web --release
```

The suite covers topic matching, template rendering and filters, JSON display,
config round-tripping, and config bundle import/export.

Manual checks already exercised on the Fire HD 10 / LineageOS 18.1 tablet:

- live MQTT delivery over the LAN;
- JSON rendering and plain-text fallback;
- notification opt-in and dismiss action;
- delivery while the UI is backgrounded and while the screen is off;
- broker restart and reconnect;
- stop/start from Settings;
- burst summary notifications;
- in-app dismiss persistence;
- publish/subscribe round trip through the local broker (integration test).

The system file picker on this particular LineageOS build shows files but does not
return a selection.

Not yet verified on a Mac: the macOS notification permission prompt and the
actual Notification Center rendering. The app builds as a `.app`; only the
notification path itself is untested there.

Not yet verified: the Android send screen/share-sheet flow on a physical device
(the tablet's adb link dropped during this change), the API 33+ notification
permission prompt, and boot restart.

## Known limitations

- macOS can silently suppress alerts if Beetty's notifications are disabled in
  System Settings.
- Browsers block audio until the page has received a user interaction, so the
  first message tone can be silent on a freshly loaded web page.
- The broker password is in app-private plaintext config, not Keychain/Keystore.
- Only one broker and one instance at a time.
- No custom CA/client-certificate UI; `mqtts://` and `wss://` use the system
  trust store.
- iOS is out of scope.
- Web notifications require the tab to stay open; the browser version has no
  background service, share target, or foreground notification.

## License

Beetty is licensed under the [Apache License, Version 2.0](LICENSE); see
[NOTICE](NOTICE) for attributions. Bundled fonts are under the SIL Open Font
License 1.1 (`flutter_app/assets/fonts/OFL.txt`, `mockups/assets/fonts/OFL.txt`).

Third-party licenses ship with each client: the app lists them under
Settings > Open-source licenses, and `beetty --licenses` prints those of the Go
modules in the terminal client. After changing `tui/go.mod`, regenerate that
list with `scripts/third-party-notices.sh` (`scripts/ci.sh` fails while it is
out of date).

Patches and bug reports are covered by [`CONTRIBUTING.md`](CONTRIBUTING.md),
vulnerabilities by [`SECURITY.md`](SECURITY.md), and community standards by
[`CODE_OF_CONDUCT.md`](CODE_OF_CONDUCT.md).
