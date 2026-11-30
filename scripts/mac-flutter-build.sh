#!/usr/bin/env bash
set -euo pipefail

# Build the Flutter macOS app. Must run on macOS with Xcode installed: the
# Flutter tool cannot cross-compile for macOS.
#
#   scripts/mac-flutter-build.sh              # release .app
#   scripts/mac-flutter-build.sh --dmg        # release .app plus a DMG
#   scripts/mac-flutter-build.sh --debug --open

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
APP_DIR="$ROOT/flutter_app"
PINNED_FLUTTER="$(sed -n 's/.*"flutter"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' "$APP_DIR/.fvmrc" 2>/dev/null || true)"

usage() {
  cat <<'EOF'
Usage: scripts/mac-flutter-build.sh [options]

Builds flutter_app for macOS. Requires macOS and a full Xcode install.

Options:
  --release          Build in release mode (default).
  --profile          Build in profile mode.
  --debug            Build in debug mode.
  --dmg              Also package the .app into a compressed DMG.
  --open             Open the built app when the build finishes.
  -h, --help         Show this help and exit.

Environment:
  FLUTTER            Path to the flutter executable to use.
  SKIP_PUB_GET       Set to 1 to skip `flutter pub get`.
EOF
}

MODE="release"
MAKE_DMG=0
OPEN_APP=0

while [ "$#" -gt 0 ]; do
  case "$1" in
    --release) MODE="release" ;;
    --profile) MODE="profile" ;;
    --debug) MODE="debug" ;;
    --dmg) MAKE_DMG=1 ;;
    --open) OPEN_APP=1 ;;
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

if [ "$(uname -s)" != "Darwin" ]; then
  cat >&2 <<'EOF'
This helper builds the macOS app and only runs on macOS.

The Flutter tool does not cross-compile for macOS, so this cannot run on Linux
or in a container. Build on the target machine instead.
EOF
  exit 1
fi

# --- Xcode ----------------------------------------------------------------

if ! xcode-select -p >/dev/null 2>&1; then
  cat >&2 <<'EOF'
No Xcode developer directory is selected.

  xcode-select --install          # command line tools only, not enough
  sudo xcode-select -s /Applications/Xcode.app

Then accept the license with `sudo xcodebuild -license accept`.
EOF
  exit 1
fi

DEVELOPER_DIR_PATH="$(xcode-select -p)"
case "$DEVELOPER_DIR_PATH" in
  *CommandLineTools*)
    cat >&2 <<EOF
Only the command line tools are selected ($DEVELOPER_DIR_PATH).

Building a macOS app needs the full Xcode application:

  sudo xcode-select -s /Applications/Xcode.app
EOF
    exit 1
    ;;
esac

if ! xcodebuild -version >/dev/null 2>&1; then
  echo "ERROR: xcodebuild is not usable. Finish installing Xcode and accept its license." >&2
  exit 1
fi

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

  FLUTTER=/path/to/flutter scripts/mac-flutter-build.sh
EOF
  exit 1
fi

if [ -n "$PINNED_FLUTTER" ]; then
  ACTUAL_FLUTTER="$("$FLUTTER_BIN" --version 2>/dev/null | sed -n 's/^Flutter \([^ ]*\).*/\1/p' | head -n1)"
  if [ -n "$ACTUAL_FLUTTER" ] && [ "$ACTUAL_FLUTTER" != "$PINNED_FLUTTER" ]; then
    echo "WARNING: .fvmrc pins Flutter $PINNED_FLUTTER but $FLUTTER_BIN is $ACTUAL_FLUTTER." >&2
    echo "         Differences here can change the Xcode project or build output." >&2
  fi
fi

echo "Flutter: $FLUTTER_BIN"
echo "Xcode:   $DEVELOPER_DIR_PATH"
echo "Mode:    $MODE"
echo

cd "$APP_DIR"

if [ "${SKIP_PUB_GET:-0}" != "1" ]; then
  "$FLUTTER_BIN" pub get
fi

"$FLUTTER_BIN" build macos "--$MODE"

case "$MODE" in
  release) CONFIG="Release" ;;
  profile) CONFIG="Profile" ;;
  debug) CONFIG="Debug" ;;
esac

APP="$APP_DIR/build/macos/Build/Products/$CONFIG/Beetty.app"
if [ ! -d "$APP" ]; then
  echo "ERROR: expected the app bundle at $APP but it is missing." >&2
  exit 1
fi

BINARY="$APP/Contents/MacOS/Beetty"
if [ ! -x "$BINARY" ]; then
  echo "ERROR: the app bundle has no executable at $BINARY." >&2
  exit 1
fi

ARCHS="$(lipo -archs "$BINARY" 2>/dev/null || echo unknown)"

echo
echo "App bundle: $APP"
echo "Architectures: $ARCHS"

if [ "$MODE" = "release" ] && [ "$ARCHS" != "unknown" ] && ! printf '%s' "$ARCHS" | grep -q 'x86_64'; then
  echo "Note: this build contains only $ARCHS. Release builds default to a"
  echo "      universal binary, so look for arm64-only settings such as"
  echo "      'flutter config --enable-macos-arm64-only' or EXCLUDED_ARCHS."
fi

# Signing is ad-hoc (CODE_SIGN_IDENTITY = "-"), so Gatekeeper blocks the app on
# other machines until it is signed with a Developer ID and notarized.
if codesign -dv "$APP" >/dev/null 2>&1; then
  SIG="$(codesign -dv --verbose=2 "$APP" 2>&1 | sed -n 's/^Authority=//p' | paste -sd ', ' -)"
  if [ -z "$SIG" ]; then
    SIG="ad-hoc (not notarized)"
  fi
  echo "Signature: $SIG"
fi

if [ "$MAKE_DMG" -eq 1 ]; then
  VERSION="$(sed -n 's/^version:[[:space:]]*\([^+]*\).*/\1/p' "$APP_DIR/pubspec.yaml" | head -n1)"
  ARCH_SLUG="$(printf '%s' "$ARCHS" | tr ' ' '-')"
  DMG_DIR="$APP_DIR/build/macos/dmg"
  DMG="$DMG_DIR/Beetty-${VERSION:-dev}-${ARCH_SLUG}.dmg"
  mkdir -p "$DMG_DIR"
  rm -f "$DMG"
  hdiutil create -volname "Beetty" -srcfolder "$APP" -ov -format UDZO "$DMG" >/dev/null
  echo "DMG: $DMG"
fi

if [ "$OPEN_APP" -eq 1 ]; then
  open "$APP"
fi

echo
echo "Run it with:"
echo "  open \"$APP\""
echo "  \"$BINARY\""
echo
echo "Closing the window hides the app; reopen it from the menu-bar item,"
echo "Window > Show Beetty (Cmd-O), or the Dock icon."
