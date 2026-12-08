#!/usr/bin/env bash
set -euo pipefail

# Local CI for Beetty. Runs the checks a hosted runner would, without mutating
# anything: no version bump, no archived artifacts.
#
#   scripts/ci.sh            # quick: syntax, analyze, tests, license list (~15s)
#   scripts/ci.sh --web      # also build the web bundle (~40s)
#   scripts/ci.sh --apk      # also build the release APK (~60s)
#   scripts/ci.sh --full     # both builds
#
# Exit code is zero only when every selected step passes.

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
APP_DIR="$ROOT/flutter_app"

RUN_WEB=0
RUN_APK=0

usage() {
  cat <<'EOF'
Usage: scripts/ci.sh [--web] [--apk] [--full]

  --web    Also build the release web bundle.
  --apk    Also build the release APK (does not bump or archive it).
  --full   Both of the above.
  -h       Show this help.
EOF
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    --web) RUN_WEB=1 ;;
    --apk) RUN_APK=1 ;;
    --full) RUN_WEB=1; RUN_APK=1 ;;
    -h | --help) usage; exit 0 ;;
    *) echo "Unknown option: $1" >&2; usage >&2; exit 2 ;;
  esac
  shift
done

START_TOTAL=$SECONDS
step() {
  echo
  echo "== $1 =="
  local start=$SECONDS
  shift
  "$@"
  echo "-- $(($SECONDS - start))s"
}

# `bash -n` only parses the first file it is given, so loop explicitly.
check_shell_syntax() {
  for script in "$ROOT"/scripts/*.sh; do
    bash -n "$script"
  done
}

# Toolchain: local SDK/JDK when present, system otherwise.
# shellcheck source=/dev/null
source "$ROOT/scripts/env.sh" >/dev/null

step "shell syntax" check_shell_syntax
step "python syntax" python3 -m compileall -q "$ROOT/tools" "$ROOT/scripts"

cd "$APP_DIR"
if command -v go >/dev/null 2>&1 && [ -f "$ROOT/tui/go.mod" ]; then
  step "go vet (tui)" bash -c "cd '$ROOT/tui' && go vet ./..."
  step "go tests (tui)" bash -c "cd '$ROOT/tui' && go test ./..."
  step "third-party notices (tui)" "$ROOT/scripts/third-party-notices.sh" --check
fi

step "dependencies" flutter pub get
step "analyze" flutter analyze
step "tests" flutter test

if [ "$RUN_WEB" -eq 1 ]; then
  step "web build" env SKIP_PUB_GET=1 "$ROOT/scripts/web-build.sh"
fi

if [ "$RUN_APK" -eq 1 ]; then
  # Build only: CI must not bump the version or write to apks/.
  step "apk build" flutter build apk --release
fi

echo
echo "CI passed in $(($SECONDS - START_TOTAL))s"
