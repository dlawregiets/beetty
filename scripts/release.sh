#!/usr/bin/env bash
set -euo pipefail

# Prepare a release, or backfill the changelog. A release is one commit on main,
# `release: v<version>`, that bumps every version file and writes the changelog.
# This script never tags and never pushes: the Release workflow tags the commit
# when it reaches main and builds both clients from that tag.
#
#   scripts/release.sh release              # prepare the release commit
#   scripts/release.sh release --dry-run    # print the version, changelog diff
#                                           # and commit, change nothing
#   scripts/release.sh changelog            # backfill sections for v* tags
#   scripts/release.sh changelog --dry-run  # print the diff instead
#
# `make release` and `make changelog` call this.

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

VERSION_FILE="$ROOT/VERSION"
PUBSPEC="$ROOT/flutter_app/pubspec.yaml"
CHANGELOG="$ROOT/CHANGELOG.md"
HELPER="$ROOT/scripts/changelog.py"

die() {
  echo "ERROR: $*" >&2
  exit 1
}

usage() {
  cat <<'EOF'
Usage: scripts/release.sh <release|changelog> [--dry-run]

  release              Commit `release: v<version>` on main with the next
                       version from the Conventional Commits since the last
                       v* tag. Bumps VERSION and flutter_app/pubspec.yaml and
                       moves the changelog entries. Does not tag or push.
  changelog            Add a changelog section for every v* tag that has none.

  --dry-run            Print what would change, change nothing.
EOF
}

read_version() {
  [ -f "$VERSION_FILE" ] || die "no version file at $VERSION_FILE"
  local version
  IFS= read -r version <"$VERSION_FILE" || true
  [[ "$version" =~ ^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]] ||
    die "VERSION must hold major.minor.patch, got '$version'"
  printf '%s' "$version"
}

version_code() {
  local major minor patch
  IFS=. read -r major minor patch <<<"$1"
  [ "$minor" -lt 1000 ] && [ "$patch" -lt 1000 ] ||
    die "minor and patch must stay below 1000 to fit the Android version code"
  local code=$((major * 1000000 + minor * 1000 + patch))
  [ "$code" -le 2100000000 ] ||
    die "version code $code is above the Android cap of 2100000000"
  printf '%s' "$code"
}

last_tag() {
  git tag --list 'v[0-9]*' | sort -V | tail -n1
}

bump_version() {
  local major minor patch
  IFS=. read -r major minor patch <<<"$1"
  case "$2" in
    major) printf '%s' "$((major + 1)).0.0" ;;
    minor) printf '%s' "$major.$((minor + 1)).0" ;;
    patch) printf '%s' "$major.$minor.$((patch + 1))" ;;
  esac
}

# Highest change in the commits: major for `!` or a BREAKING CHANGE footer,
# minor for feat, patch for everything else.
next_level() {
  local range="$1" level=patch subject body kind bang
  local found=0
  while IFS=$'\x1f' read -r -d $'\x1e' _ subject body; do
    found=1
    kind=""
    bang=""
    if [[ "$subject" =~ ^([A-Za-z]+)(\([^\)]*\))?(!)?:[[:space:]] ]]; then
      kind="${BASH_REMATCH[1]}"
      bang="${BASH_REMATCH[3]}"
    fi
    if [ "$bang" = "!" ] || grep -qE '^BREAKING[ -]CHANGE:' <<<"$body"; then
      level=major
    elif [ "$kind" = "feat" ] && [ "$level" != "major" ]; then
      level=minor
    fi
  done < <(git log --format='%H%x1f%s%x1f%b%x1e' "$range")
  [ "$found" -eq 1 ] || return 1
  printf '%s' "$level"
}

write_version() {
  printf '%s\n' "$1" >"$VERSION_FILE"
}

write_pubspec_version() {
  python3 - "$PUBSPEC" "$1" "$2" <<'PY'
import pathlib
import re
import sys

path = pathlib.Path(sys.argv[1])
text, count = re.subn(
    r"(?m)^version:.*$", f"version: {sys.argv[2]}+{sys.argv[3]}", path.read_text()
)
if count != 1:
    sys.exit(f"ERROR: {path} has no version line")
path.write_text(text)
PY
}

dry_run_diff() {
  local work="$1"
  diff -u "$CHANGELOG" "$work/CHANGELOG.md" || true
}

do_changelog() {
  local dry="$1" work=""
  [ -f "$CHANGELOG" ] || die "no changelog at $CHANGELOG"
  if [ "$dry" -eq 1 ]; then
    work="$(mktemp -d)"
    cp "$CHANGELOG" "$work/CHANGELOG.md"
    python3 "$HELPER" backfill --path "$work/CHANGELOG.md"
    if diff -q "$CHANGELOG" "$work/CHANGELOG.md" >/dev/null; then
      echo "CHANGELOG.md needs no backfill."
    else
      dry_run_diff "$work"
    fi
    rm -rf "$work"
    return
  fi
  python3 "$HELPER" backfill --path "$CHANGELOG"
}

do_release() {
  local dry="$1" current last last_version newest level next code today work
  [ -f "$CHANGELOG" ] || die "no changelog at $CHANGELOG"
  [ -f "$PUBSPEC" ] || die "no pubspec at $PUBSPEC"
  current="$(read_version)"

  if [ "$dry" -eq 0 ]; then
    [ -t 0 ] || die "release needs a terminal; use --dry-run to preview"
    [ "$(git branch --show-current)" = "main" ] || die "release must run on main"
    [ -z "$(git status --porcelain)" ] ||
      die "the tree has uncommitted changes; commit or stash them first"
  fi

  last="$(last_tag)"
  if [ -n "$last" ]; then
    last_version="${last#v}"
    if [ "$current" != "$last_version" ]; then
      newest="$(printf '%s\n%s\n' "$current" "$last_version" | sort -V | tail -n1)"
      if [ "$newest" = "$current" ]; then
        die "VERSION is $current but the last tag is $last. A release commit landed but its workflow failed or never ran. Re-run that workflow; do not hand-edit VERSION and do not tag by hand."
      fi
      die "VERSION is $current but the last tag is $last. Restore VERSION to $last_version."
    fi
  fi

  if [ -n "$last" ]; then
    level="$(next_level "$last..HEAD")" ||
      die "nothing to release: no commits since $last"
  else
    level="$(next_level HEAD)" || die "nothing to release: no commits"
  fi
  next="$(bump_version "$current" "$level")"
  code="$(version_code "$next")"
  today="$(date +%F)"

  work=""
  if [ "$dry" -eq 1 ]; then
    work="$(mktemp -d)"
    cp "$CHANGELOG" "$work/CHANGELOG.md"
    python3 "$HELPER" backfill --path "$work/CHANGELOG.md"
    python3 "$HELPER" move-unreleased --path "$work/CHANGELOG.md" \
      --version "$next" --date "$today"

    echo "Next version: $next (from $level commits; last tag: ${last:-none})"
    echo "Android version code: $code"
    echo
    echo "CHANGELOG.md diff:"
    dry_run_diff "$work"
    echo
    echo "Commit that would be made on main:"
    echo "  release: v$next"
    echo "  VERSION, flutter_app/pubspec.yaml, CHANGELOG.md"
    rm -rf "$work"
    return
  fi

  if [ "$level" = "major" ]; then
    read -r -p "Major bump from $current to $next. Continue? [y/N] " reply || reply=""
    case "$reply" in
      y | Y | yes | YES) ;;
      *) die "aborted; nothing changed" ;;
    esac
  fi

  python3 "$HELPER" backfill --path "$CHANGELOG"
  python3 "$HELPER" move-unreleased --path "$CHANGELOG" \
    --version "$next" --date "$today"
  write_version "$next"
  write_pubspec_version "$next" "$code"
  git add -- "$VERSION_FILE" "$PUBSPEC" "$CHANGELOG"
  git commit -m "release: v$next"

  echo
  echo "Release commit created for v$next."
  echo "Next: git push. The Release workflow tags the commit and builds."
}

MODE="${1:-}"
shift || true
DRY=0
case "${1:-}" in
  --dry-run) DRY=1 ;;
  "") ;;
  *)
    usage >&2
    exit 2
    ;;
esac
[ "$#" -le 1 ] || {
  usage >&2
  exit 2
}

case "$MODE" in
  changelog) do_changelog "$DRY" ;;
  release) do_release "$DRY" ;;
  *)
    usage >&2
    exit 2
    ;;
esac
