# Beetty Flutter client

This is the Flutter client for Beetty. It is the Android release
(**1.8.3, versionCode 56**) and also builds for macOS and the web.

## Requirements

- Flutter 3.47.9 or newer (see `.fvmrc`)
- Android SDK 37 and JDK 21 for Android builds
- Xcode on macOS for the Mac build
- A modern browser for the web build (Chrome, Edge, Firefox, or Safari)

The local development SDK in this workspace is
`.toolchains/flutter-sdk/bin/flutter`. When running in a restricted
environment, point `HOME` and `PUB_CACHE` at writable directories.

## Run

```bash
cd flutter_app
flutter pub get
flutter run -d <device>
```

Use `flutter devices` to find a browser or device id. For the web:

```bash
flutter run -d chrome
# or, when no Chrome is installed:
flutter run -d web-server --web-port 8080
```

Android release:

```bash
make apk     # from the repo root
```

`make apk` builds the release APK without touching the version and leaves it at
`flutter_app/build/app/outputs/flutter-apk/app-release.apk`. Release versions
come from the repo-root `VERSION` file, and `make release` prepares the release
commit; you do not bump `pubspec.yaml` by hand.

Release APKs are arm64-only (`android/app/build.gradle.kts` drops the other
ABIs from the release variant), which keeps the APK around 22 MB instead of
~63 MB. Debug builds include every ABI for emulators, use the application id
suffix `.debug`, and are signed with the debug key so they install next to a
release build. To ship every ABI anyway, run
`./gradlew app:assembleRelease -PbeettyAllAbis=true` from `android/`.

The release build signs with `.toolchains/keys/keystore.properties` (the
personal key in `.toolchains/keys/beetty-release.jks`) when it exists; without
it, Gradle falls back to the debug key. A debug-key-signed APK cannot update an
install signed with the release key. For an unsigned APK to sign elsewhere, run
`./gradlew app:assembleRelease -PbeettyUnsigned=1` from `android/`.

macOS release (on a Mac):

```bash
scripts/mac-flutter-build.sh              # from the repo root
cd flutter_app && flutter build macos --release
```

`scripts/mac-flutter-build.sh` also accepts `--dmg`, `--debug`, `--profile`,
and `--open`, validates the Xcode install, and prints the produced bundle's
architectures and signature.

The macOS menu-bar item and hide-on-close behavior are implemented natively in
`macos/Runner/AppDelegate.swift` and `macos/Runner/MainFlutterWindow.swift`.
No `tray_manager`/`window_manager` dependency is used.

Beetty launches dockless through `LSUIElement` in `macos/Runner/Info.plist`, so
there is no Dock icon. Closing the window orders it out and the app keeps
running. Get it back with **Show Beetty** in the menu-bar item; **Quit Beetty** is
in the same menu.

Web release:

```bash
scripts/web-build.sh --serve      # from the repo root
flutter build web --release
python3 -m http.server 8080 --directory build/web
```

`scripts/web-build.sh` builds the release bundle and serves it on
`http://localhost:8080` with `--serve`; it also accepts `--debug`, `--profile`,
`--port`, `--host` (for testing from another device on the LAN), `--base-href`
when hosting under a subpath, and `--open`. It fails the build if drift's
browser runtime is missing from the output.

Then open the served URL. Serve the build over HTTP; opening
`index.html` from the filesystem does not work because browsers block the
service worker and WebAssembly loading.

To build and serve it in a container instead, run `docker compose up --build -d`
from the repo root and open `http://localhost:8080`; see `compose.yaml` and
`Dockerfile`.

`web/sqlite3.wasm` and `web/drift_worker.js` are drift's browser database
runtime and must stay alongside the rest of `web/`. The build copies them to
`build/web/`, where the app loads them at runtime.

### Web broker requirements

Browsers cannot open raw MQTT TCP sockets. Configure a WebSocket listener on the
broker and use a `ws://` or `wss://` URL for each broker in Settings, for example:

- Mosquitto: `listener 9001` + `protocol websockets`,
  then `ws://host:9001/mqtt`
- EMQX: `ws://host:8083/mqtt`
- A broker behind HTTPS should use `wss://` so the browser does not block the
  connection as mixed content.

Native builds keep using `mqtt://` and `mqtts://`. The accepted schemes are
validated per platform.

### Web storage

- Config lives in browser local storage so it survives a reload.
- Messages are stored in drift's browser SQLite backend (OPFS or IndexedDB,
  depending on what the browser supports).
- Clearing site data removes the config and message history.

### Web notifications

Browser notifications use the Notification API and ask for permission when you
save a topic with **Notify for this topic** enabled. They work while the tab is
open. Closing the tab stops the MQTT connection, so there is no background
delivery and no Android-style foreground service.

## Current coverage

- Config models, validation, config store, ZIP import/export
- Topic matcher, JSON path, templates and filters
- JSON payload parsing and plain-text fallback
- Drift/SQLite storage using the existing `message` table
- Drift WASM storage (OPFS/IndexedDB) on the web
- MQTT over TCP/TLS on native, MQTT over WebSocket on the web
- Reconnect/backoff, receive, send, dedupe
- Aurora feed, detail pane, swipe-to-dismiss, links
- Settings, topic editor, send screen
- Browser feed/detail two-pane layout at desktop widths
- Android message notifications, burst summaries, privacy mode
- Feed search and per-topic filtering, day separators, undo on dismiss
- Copy or share a message from the detail page
- Browser notifications with permission-on-save
- Selectable message tone on macOS and web (Off, Chime, Bell, Ping, Blip) with
  preview; Android uses the system notification sound
- Android foreground service (native Kotlin service + MethodChannel)
- Android, macOS, and web app icons; bee Android status-bar icon;
  macOS menu-bar icon

## Android share target

Text shares are received natively in `MainActivity` and forwarded over the
`beetty/share` method channel. A cold-start share opens the send screen with the
text prefilled; a warm share updates it in place.

`MainActivity` must stay `launchMode="singleTask"`. With `singleTop`, sharing
while Beetty is backgrounded started a second activity, which built a second
Flutter engine and therefore a second MQTT client with the same client id; the
broker then kicked one client whenever the other connected, producing an
endless reconnect loop. `test/android_manifest_test.dart` guards this.

## Notification actions

Notifications include a **Dismiss** action. It is handled in the
`flutter_local_notifications` background isolate and marks the message dismissed
in SQLite. The UI refreshes the feed when it resumes.

## Boot restart

`BootReceiver` starts the foreground service and attempts to bring the app up in
the background. Some Android versions block background activity starts; in that
case the ongoing “Beetty” notification is the tap-to-reconnect fallback. Verify
after a reboot on each device.

## Known gaps

- Cross-device verification of macOS notifications/tray
- Automated browser integration tests (the web build is covered by
  `flutter analyze`, unit tests, and `flutter build web`)
- Web notifications require the tab to stay open

## Data compatibility

- Config: `files/config.json` on Android; `~/Library/Application Support/Beetty/config.json` on macOS
- Database: `databases/beetty.db` on Android; `~/Library/Application Support/Beetty/beetty.db` on macOS
- Web: config in local storage; messages in drift's browser database
- The table name and columns match earlier Beetty releases. The config is now
  version 2: a `brokers` list, with each topic naming its broker. A version-1
  config (one `broker` object) is migrated on load to a broker with id
  `default`, and the original is kept as `config.v1.json` beside `config.json`
  (web: local-storage key `beetty.config.v1`). Older app versions cannot read a
  migrated config.
- Settings lists every broker with its connection state. Add, edit or delete
  brokers there (a broker that topics still use cannot be deleted), and pick a
  topic's broker in the topic editor. Each broker with topics gets its own
  connection; the status bar shows `<k>/<n> connected` while not all are up.
- Config ZIP bundles move between all three platforms, and version-1 bundles
  are migrated on import.

## Impeller note

`android/app/src/main/AndroidManifest.xml` disables Impeller. On the Fire HD 10
(LineageOS 18.1), Impeller rendered a blank frame with Flutter 3.47.9; the Skia
backend renders correctly. Remove the opt-out once Impeller works on that device.
The warning printed by Flutter about the deprecated opt-out is expected.
