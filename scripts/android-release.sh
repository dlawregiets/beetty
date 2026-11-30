#!/usr/bin/env bash
set -euo pipefail

# Build the Android release APK, bumping the build number first and keeping the
# artifact outside git.
#
#   scripts/android-release.sh
#   scripts/android-release.sh --no-bump   # archive the current version as-is
#
# What it does:
#   1. increments the build number in flutter_app/pubspec.yaml (1.6.11+31 ->
#      1.6.11+32), leaving the version name alone, unless --no-bump is given;
#   2. builds the release APK (arm64 only, per android/app/build.gradle.kts),
#      leaving it unsigned (-PbeettyUnsigned) for signing outside Gradle;
#   3. copies it to apks/beetty-<versionName>-b<build>-arm64-unsigned.apk.
#
# apks/ is gitignored: artifacts are never committed.

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
APP_DIR="$ROOT/flutter_app"
OUT_DIR="$ROOT/apks"

BUMP=1
case "${1:-}" in
  --no-bump) BUMP=0 ;;
  "") ;;
  *)
    echo "Usage: scripts/android-release.sh [--no-bump]" >&2
    exit 2
    ;;
esac

# shellcheck source=/dev/null
source "$ROOT/scripts/env.sh" >/dev/null

# Leave the release APK unsigned so signing can happen outside Gradle with a
# consolidated key. Plain builds still sign from
# .toolchains/keys/keystore.properties or the debug key.
export ORG_GRADLE_PROJECT_beettyUnsigned=1

cd "$APP_DIR"

CURRENT="$(sed -n 's/^version:[[:space:]]*//p' pubspec.yaml | head -n1)"

if [ "$BUMP" -eq 1 ]; then
  # python3 is already a repo dependency and keeps the bump portable (GNU vs
  # BSD sed -i differ).
  BUMPED="$(python3 - pubspec.yaml "$CURRENT" <<'PY'
import pathlib, re, sys

path, current = pathlib.Path(sys.argv[1]), sys.argv[2]
match = re.fullmatch(r"(\d+\.\d+\.\d+)\+(\d+)", current)
if not match:
    sys.exit(f"ERROR: unexpected version in pubspec.yaml: {current!r}")
name, code = match.group(1), int(match.group(2)) + 1
text = path.read_text()
path.write_text(re.sub(r"^version:.*$", f"version: {name}+{code}", text, count=1, flags=re.M))
print(f"{name} {code}")
PY
)"
  read -r NAME NEXT <<< "$BUMPED"
  echo "Version: ${NAME}+${NEXT} (was ${CURRENT})"
else
  if [[ ! "$CURRENT" =~ ^([0-9]+\.[0-9]+\.[0-9]+)\+([0-9]+)$ ]]; then
    echo "ERROR: unexpected version in pubspec.yaml: '$CURRENT'" >&2
    exit 1
  fi
  NAME="${BASH_REMATCH[1]}"
  NEXT="${BASH_REMATCH[2]}"
  echo "Version: ${NAME}+${NEXT} (unchanged)"
fi

flutter build apk --release

mkdir -p "$OUT_DIR"
APK="$OUT_DIR/beetty-${NAME}-b${NEXT}-arm64-unsigned.apk"
cp build/app/outputs/flutter-apk/app-release.apk "$APK"

echo
echo "APK (unsigned): $APK"
echo "Size: $(du -h "$APK" | cut -f1)"
