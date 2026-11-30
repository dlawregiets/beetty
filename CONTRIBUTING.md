# Contributing to Beetty

Bug reports and patches are welcome. The project is small and single-maintainer
run; a focused pull request with a test will land much faster than a feature
proposal.

## Before you start

Read [`README.md`](README.md). It covers the toolchain, how to build and install
each client, the local development broker, and the configuration format. For
anything larger than a bug fix, open an issue describing the change first.

## Setup

```bash
source scripts/env.sh    # local toolchain in .toolchains/ if present
make check               # shell/python syntax, go vet+test, flutter analyze+test
make broker              # unauthenticated MQTT broker on :1883 for manual testing
```

`make ci` adds the release web and APK builds. Both targets must pass before a
pull request is merged; a change that leaves `scripts/ci.sh` red will not be
reviewed.

After changing `tui/go.mod` or `tui/go.sum`, regenerate the bundled licence list
with `scripts/third-party-notices.sh` — `make check` fails while it is stale.

## Changes

- Keep the diff to the problem. Match the surrounding code rather than
  introducing a new pattern.
- Behavior changes and bug fixes come with a test that fails without the fix.
  Go tests live next to the code in `tui/`; Flutter tests are in
  `flutter_app/test/`.
- Run `gofmt` on Go and `dart format` on Dart before committing.
- Commit subjects follow the existing history: `fix(mqtt): drop stale
  subscription`, `feat(tui): ...`, `chore(ci): ...`. Conventional-commit style,
  lowercase after the type, imperative mood.
- Keep user-visible strings out of code paths that also run in the notification
  background isolate — see `flutter_app/lib/services/notification_background_io.dart`.

## Licensing

Beetty is licensed under the [Apache License 2.0](LICENSE). By submitting a pull
request you agree that your contribution is licensed under the same terms. There
is no CLA and no copyright assignment.

New third-party dependencies must be licence-compatible with Apache 2.0 and
added to [`NOTICE`](NOTICE) with their licence name and a pointer to the bundled
licence text. Fonts and other bundled assets carry their own licences (see the
`OFL.txt` files under `flutter_app/assets/fonts/` and `mockups/assets/fonts/`).

## Code of conduct

Participation is covered by [`CODE_OF_CONDUCT.md`](CODE_OF_CONDUCT.md).
