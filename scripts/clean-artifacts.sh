#!/usr/bin/env bash
set -euo pipefail

# Delete regenerable build state so a long-lived checkout does not grow without
# bound. Nothing tracked by git is touched.
#
#   scripts/clean-artifacts.sh            # list, ask, remove
#   scripts/clean-artifacts.sh --dry-run  # list only
#   scripts/clean-artifacts.sh --yes      # no prompt
#
# Removes:
#   - flutter_app/build/ and .dart_tool/ (the bulk: per-build caches accumulate)
#   - flutter_app/android/.gradle/
#   - everything inside .toolchains/gradle-home/ (the directory itself stays, so
#     scripts/env.sh keeps exporting GRADLE_USER_HOME)
#   - .toolchains/npm-cache/ and .toolchains/flutter-home/.dartServer/
#   - tui/bin/
#   - archived APKs beyond the 3 newest in apks/
#
# Keeps the emulator, AVD, system images, NDK, Flutter SDK, JDK, pub cache,
# node_modules and .git. The next Android build re-downloads Gradle and its
# dependencies; builds are no longer offline after this.

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
APP_DIR="$ROOT/flutter_app"
GRADLE_HOME="$ROOT/.toolchains/gradle-home"
APKS_DIR="$ROOT/apks"

KEEP_APKS=3
DRY_RUN=0
ASSUME_YES=0

usage() {
  cat <<'EOF'
Usage: scripts/clean-artifacts.sh [options]

  --dry-run   Show what would be removed, change nothing
  --yes, -y   Do not ask for confirmation
  -h, --help  Show this help
EOF
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    --dry-run) DRY_RUN=1 ;;
    --yes | -y) ASSUME_YES=1 ;;
    -h | --help) usage; exit 0 ;;
    *)
      echo "Unknown option: $1" >&2
      usage >&2
      exit 2
      ;;
  esac
  shift
done

human() {
  awk -v kb="$1" 'BEGIN {
    split("B KB MB GB TB", unit); size = kb * 1024; i = 1
    while (size >= 1024 && i < 5) { size /= 1024; i++ }
    printf "%.1f%s", size, unit[i]
  }'
}

# Only ever delete below the repo, and never follow a symlinked path.
safe_path() {
  case "$1" in
    "$ROOT"/*) ;;
    *)
      echo "ERROR: refusing to remove $1 (outside $ROOT)" >&2
      exit 1
      ;;
  esac
  if [ -L "$1" ]; then
    echo "ERROR: refusing to remove symlink $1" >&2
    exit 1
  fi
}

PLAN=()

plan_path() {
  local path="$1"
  if [ -e "$path" ]; then
    safe_path "$path"
    PLAN+=("$path")
  fi
}

plan_path "$APP_DIR/build"
plan_path "$APP_DIR/.dart_tool"
plan_path "$APP_DIR/android/.gradle"

# Keep the Gradle user home directory itself: scripts/env.sh only exports
# GRADLE_USER_HOME while it exists.
if [ -d "$GRADLE_HOME" ]; then
  for entry in "$GRADLE_HOME"/* "$GRADLE_HOME"/.*; do
    case "$entry" in
      */. | */..) continue ;;
    esac
    plan_path "$entry"
  done
fi

plan_path "$ROOT/.toolchains/npm-cache"
plan_path "$ROOT/.toolchains/flutter-home/.dartServer"
plan_path "$ROOT/tui/bin"

# Keep the newest archived builds, drop the rest. sort -V orders b9 before b10.
if [ -d "$APKS_DIR" ]; then
  apks=()
  for file in "$APKS_DIR"/beetty-*.apk; do
    [ -e "$file" ] || continue
    apks+=("$file")
  done
  if [ "${#apks[@]}" -gt "$KEEP_APKS" ]; then
    sorted=()
    while IFS= read -r file; do
      sorted+=("$file")
    done < <(printf '%s\n' "${apks[@]}" | sort -V)
    excess=$((${#sorted[@]} - KEEP_APKS))
    for ((i = 0; i < excess; i++)); do
      plan_path "${sorted[i]}"
    done
  fi
fi

if [ "${#PLAN[@]}" -eq 0 ]; then
  echo "Nothing to remove."
  exit 0
fi

# A running Flutter/Gradle build owns these paths; wait instead of corrupting it.
busy_pids="$(pgrep -af 'flutter_tools|GradleDaemon|GradleWrapperMain' | grep -F -- "$ROOT" || true)"
if [ -n "$busy_pids" ]; then
  if [ "$DRY_RUN" -eq 1 ]; then
    echo "NOTE: a build is running; sizes below will change."
  else
    echo "ERROR: a Flutter/Gradle build is running in this repo:" >&2
    echo "$busy_pids" >&2
    echo "Stop it and rerun." >&2
    exit 1
  fi
fi

echo "Regenerable state under $ROOT"
echo

FREED_KB=0
for path in "${PLAN[@]}"; do
  kb="$(du -sk "$path" | awk '{print $1}')"
  FREED_KB=$((FREED_KB + kb))
  if [ "$DRY_RUN" -eq 1 ]; then
    echo "would remove $path ($(human "$kb"))"
  else
    echo "will remove  $path ($(human "$kb"))"
  fi
done

echo
if [ "$DRY_RUN" -eq 1 ]; then
  echo "Would free $(human "$FREED_KB"). Re-run without --dry-run to remove."
  exit 0
fi

if [ "$ASSUME_YES" -eq 0 ]; then
  read -r -p "Remove these ${#PLAN[@]} paths? [y/N] " reply || reply=""
  case "$reply" in
    y | Y | yes | YES) ;;
    *)
      echo "Aborted. Nothing removed."
      exit 0
      ;;
  esac
fi

BEFORE_KB="$(du -sk "$ROOT" | awk '{print $1}')"

# Stop this repo's Gradle daemons before their caches disappear.
if [ -x "$APP_DIR/android/gradlew" ] && [ -d "$GRADLE_HOME" ]; then
  (cd "$APP_DIR/android" && GRADLE_USER_HOME="$GRADLE_HOME" ./gradlew --stop >/dev/null 2>&1) || true
fi

for path in "${PLAN[@]}"; do
  rm -rf -- "$path"
done

AFTER_KB="$(du -sk "$ROOT" | awk '{print $1}')"
echo
echo "Freed $(human "$((BEFORE_KB - AFTER_KB))"): $(human "$BEFORE_KB") -> $(human "$AFTER_KB")."
