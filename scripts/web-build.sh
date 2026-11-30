#!/usr/bin/env bash
set -euo pipefail

# Build the Flutter web client, optionally serving the result locally.
#
#   scripts/web-build.sh                     # release build
#   scripts/web-build.sh --serve             # build, then serve on :8080
#   scripts/web-build.sh --serve --port 9000 --host 0.0.0.0
#   scripts/web-build.sh --base-href /beetty/  # hosting under a subpath
#
# Browsers cannot open raw MQTT TCP sockets, so the web client needs a
# WebSocket listener on the broker; set a ws:// or wss:// URL in Settings.

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
APP_DIR="$ROOT/flutter_app"
OUT_DIR="$APP_DIR/build/web"

usage() {
  cat <<'EOF'
Usage: scripts/web-build.sh [options]

Builds flutter_app for the browser.

Options:
  --release            Build in release mode (default).
  --profile            Build in profile mode.
  --debug              Build in debug mode.
  --base-href PATH     Serve from a subpath (passed to flutter build web).
  --serve              Serve build/web over HTTP after building.
  --host ADDRESS       Bind address for --serve (default 127.0.0.1).
  --port PORT          Port for --serve (default 8080).
  --open               Open the served URL in the default browser.
  -h, --help           Show this help and exit.

Environment:
  FLUTTER              Path to the flutter executable to use.
  SKIP_PUB_GET         Set to 1 to skip `flutter pub get`.
EOF
}

MODE="release"
BASE_HREF=""
SERVE=0
HOST="127.0.0.1"
PORT="8080"
OPEN_BROWSER=0

need_value() {
  if [ "$#" -lt 2 ] || [ -z "$2" ]; then
    echo "ERROR: $1 needs a value." >&2
    exit 2
  fi
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    --release) MODE="release" ;;
    --profile) MODE="profile" ;;
    --debug) MODE="debug" ;;
    --base-href)
      need_value "$@"
      BASE_HREF="$2"
      shift
      ;;
    --serve) SERVE=1 ;;
    --host)
      need_value "$@"
      HOST="$2"
      shift
      ;;
    --port)
      need_value "$@"
      PORT="$2"
      shift
      ;;
    --open) OPEN_BROWSER=1 ;;
    -h | --help)
      usage
      exit 0
      ;;
    *)
      echo "Unknown option: $1" >&2
      usage >&2
      exit 2
      ;;
  esac
  shift
done

case "$PORT" in
  '' | *[!0-9]*)
    echo "ERROR: --port must be a number, got '$PORT'." >&2
    exit 2
    ;;
esac

# --- Flutter --------------------------------------------------------------

FLUTTER_BIN="${FLUTTER:-}"
if [ -z "$FLUTTER_BIN" ]; then
  if [ -x "$ROOT/.toolchains/flutter-sdk/bin/flutter" ]; then
    FLUTTER_BIN="$ROOT/.toolchains/flutter-sdk/bin/flutter"
  elif command -v flutter >/dev/null 2>&1; then
    FLUTTER_BIN="$(command -v flutter)"
  fi
fi

if [ -z "$FLUTTER_BIN" ] || [ ! -x "$FLUTTER_BIN" ]; then
  cat >&2 <<'EOF'
No flutter executable found.

Install Flutter (see .fvmrc for the pinned version) or point FLUTTER at it:

  FLUTTER=/path/to/flutter scripts/web-build.sh
EOF
  exit 1
fi

VERSION="$(sed -n 's/^version:[[:space:]]*\([^+]*\).*/\1/p' "$APP_DIR/pubspec.yaml" | head -n1)"

echo "Flutter: $FLUTTER_BIN"
echo "Mode:    $MODE"
echo "Version: ${VERSION:-unknown}"
echo

cd "$APP_DIR"

if [ "${SKIP_PUB_GET:-0}" != "1" ]; then
  "$FLUTTER_BIN" pub get
fi

BUILD_ARGS=("build" "web" "--$MODE")
if [ -n "$BASE_HREF" ]; then
  BUILD_ARGS+=("--base-href" "$BASE_HREF")
fi
"$FLUTTER_BIN" "${BUILD_ARGS[@]}"

# --- Verify the output ----------------------------------------------------

if [ ! -f "$OUT_DIR/index.html" ]; then
  echo "ERROR: expected the build at $OUT_DIR but index.html is missing." >&2
  exit 1
fi

MISSING=0
for required in flutter_bootstrap.js sqlite3.wasm drift_worker.js; do
  if [ ! -f "$OUT_DIR/$required" ]; then
    echo "ERROR: $OUT_DIR/$required is missing from the build." >&2
    MISSING=1
  fi
done
if [ "$MISSING" -ne 0 ]; then
  cat >&2 <<'EOF'

drift's browser database runtime (web/sqlite3.wasm, web/drift_worker.js) must
ship next to the app; without it the web client cannot open its database.
Check that both files are still in flutter_app/web/ and rebuild.
EOF
  exit 1
fi

echo
echo "Web build: $OUT_DIR"
echo "Size:      $(du -sh "$OUT_DIR" | cut -f1)"

# --- Serve ----------------------------------------------------------------

if [ "$SERVE" -eq 0 ]; then
  echo
  echo "Serve it over HTTP (opening index.html from the filesystem does not"
  echo "work; the service worker and WebAssembly need a real origin):"
  echo
  echo "  python3 -m http.server $PORT --directory \"$OUT_DIR\""
  exit 0
fi

if ! command -v python3 >/dev/null 2>&1; then
  echo "ERROR: --serve needs python3 for the static file server." >&2
  exit 1
fi

DISPLAY_HOST="$HOST"
case "$HOST" in
  0.0.0.0 | "::") DISPLAY_HOST="localhost" ;;
esac
URL="http://$DISPLAY_HOST:$PORT${BASE_HREF:-/}"
echo
echo "Serving on $URL (bound to $HOST)"
echo "Press Ctrl-C to stop."
echo

if [ "$OPEN_BROWSER" -eq 1 ]; then
  if command -v open >/dev/null 2>&1; then
    (sleep 1 && open "$URL") &
  elif command -v xdg-open >/dev/null 2>&1; then
    (sleep 1 && xdg-open "$URL") &
  else
    echo "No opener available; open $URL manually." >&2
  fi
fi

# Exec so Ctrl-C stops the server without leaving a shell behind.
exec python3 -m http.server "$PORT" --bind "$HOST" --directory "$OUT_DIR"
