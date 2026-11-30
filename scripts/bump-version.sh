#!/usr/bin/env bash
set -euo pipefail

# Update the version name in flutter_app/pubspec.yaml and bump the build number.
#
#   scripts/bump-version.sh patch   # 1.6.11+35 -> 1.6.12+36
#   scripts/bump-version.sh minor   # 1.6.11+35 -> 1.7.0+36
#   scripts/bump-version.sh major   # 1.6.11+35 -> 2.0.0+36
#   scripts/bump-version.sh patch --dry-run   # print the result, change nothing
#
# The build number always increments so versionCode never repeats.

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PUBSPEC="$ROOT/flutter_app/pubspec.yaml"

KIND="${1:-}"
DRY=0
case "${2:-}" in
  --dry-run) DRY=1 ;;
  "") ;;
  *) echo "Unknown option: $2" >&2; exit 2 ;;
esac

case "$KIND" in
  patch | minor | major) ;;
  *)
    echo "Usage: scripts/bump-version.sh <patch|minor|major> [--dry-run]" >&2
    exit 2
    ;;
esac

BEFORE="$(sed -n 's/^version:[[:space:]]*//p' "$PUBSPEC" | head -n1)"

AFTER="$(python3 - "$PUBSPEC" "$KIND" "$DRY" <<'PY'
import pathlib
import re
import sys

path, kind, dry = pathlib.Path(sys.argv[1]), sys.argv[2], sys.argv[3] == "1"
text = path.read_text()
match = re.search(r"^version:\s*(\d+)\.(\d+)\.(\d+)\+(\d+)$", text, re.M)
if match is None:
    sys.exit("ERROR: expected 'version: <major>.<minor>.<patch>+<build>' in pubspec.yaml")

major, minor, patch, build = (int(part) for part in match.groups())
if kind == "patch":
    patch += 1
elif kind == "minor":
    minor, patch = minor + 1, 0
else:
    major, minor, patch = major + 1, 0, 0
build += 1

updated = f"{major}.{minor}.{patch}+{build}"
if not dry:
    path.write_text(
        re.sub(r"^version:.*$", f"version: {updated}", text, count=1, flags=re.M)
    )
print(updated)
PY
)"

if [ "$DRY" -eq 1 ]; then
  echo "${BEFORE} -> ${AFTER} (dry run, nothing written)"
else
  echo "${BEFORE} -> ${AFTER}"
fi
