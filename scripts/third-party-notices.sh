#!/usr/bin/env bash
set -euo pipefail

# Writes the license texts of every Go module linked into the terminal client
# to tui/cmd/beetty/third_party_notices.txt, which `beetty --licenses` prints.
# Modules are collected for every platform the client is built for, so one
# file covers every release binary.
#
#   scripts/third-party-notices.sh          # regenerate the file
#   scripts/third-party-notices.sh --check  # fail when the file is out of date
#
# Run it after changing tui/go.mod.

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TUI_DIR="$ROOT/tui"
OUT="$TUI_DIR/cmd/beetty/third_party_notices.txt"
PLATFORMS=(linux darwin windows)

CHECK=0
case "${1:-}" in
  "") ;;
  --check) CHECK=1 ;;
  -h | --help) sed -n '4,12p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'; exit 0 ;;
  *) echo "Unknown option: $1" >&2; exit 2 ;;
esac

# shellcheck source=/dev/null
[ -f "$ROOT/scripts/env.sh" ] && source "$ROOT/scripts/env.sh" >/dev/null

# go-localereader declares MIT in its README but ships no license file.
localereader_license() {
  cat <<'EOF'
(This module ships no license file; its README declares the MIT License.)

MIT License

Copyright (c) Yasuhiro Matsumoto

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
EOF
}

section() {
  printf '\n%s\n%s\n\n' "================================================================================" "$1"
}

generate() {
  local main_module modules goroot missing=0
  cd "$TUI_DIR"
  main_module="$(go list -m)"
  modules="$(
    for os in "${PLATFORMS[@]}"; do
      GOOS="$os" go list -e -deps -f '{{with .Module}}{{.Path}} {{.Version}} {{.Dir}}{{end}}' ./cmd/beetty
    done | grep -v "^$main_module " | LC_ALL=C sort -u
  )"
  goroot="$(go env GOROOT)"

  cat <<'EOF'
Beetty terminal client: third-party notices

Beetty is licensed under the Apache License, Version 2.0
(https://www.apache.org/licenses/LICENSE-2.0).

The beetty binary includes the Go standard library and the Go modules below,
each under its own license, reproduced here.
EOF

  section "Go standard library ($(go env GOVERSION))"
  cat "$goroot/LICENSE"

  local path version dir file found
  while read -r path version dir; do
    section "$path $version"
    found=0
    # License, notice and EDL texts at the module root, in name order.
    while IFS= read -r file; do
      [ "$found" -eq 1 ] && printf '\n--- %s ---\n\n' "$file"
      [ "$found" -eq 0 ] && [ "$(basename "$file")" != LICENSE ] && printf -- '--- %s ---\n\n' "$file"
      cat "$dir/$file"
      found=1
    done < <(ls "$dir" | grep -iE '^(licen[cs]e|copying|notice|edl-v10)' | LC_ALL=C sort)
    if [ "$found" -eq 0 ]; then
      if [ "$path" = github.com/mattn/go-localereader ]; then
        localereader_license
      else
        echo "beetty: no license file found for $path $version" >&2
        missing=1
      fi
    fi
  done <<< "$modules"
  return "$missing"
}

tmp="$(mktemp)"
trap 'rm -f "$tmp"' EXIT
generate > "$tmp"

if [ "$CHECK" -eq 1 ]; then
  if ! cmp -s "$tmp" "$OUT"; then
    echo "beetty: $OUT is out of date; run scripts/third-party-notices.sh" >&2
    exit 1
  fi
  echo "third-party notices are up to date"
else
  cp "$tmp" "$OUT"
  echo "wrote $OUT"
fi
