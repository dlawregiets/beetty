# Security policy

## Supported versions

Only the latest release is supported: the Flutter app (Android, macOS, web) and
the terminal client. There are no maintained release branches.

## Reporting a vulnerability

Use GitHub's private reporting on this repository — **Security → Report a
vulnerability** — or email steigerwald.doug@gmail.com. Please do not open a
public issue for a vulnerability.

Include the affected component (Flutter app, terminal client, or the broker
ACL/credentials code in `tui/internal/server`), the version or commit, and the
smallest steps that reproduce the problem. This is a single-maintainer project:
expect an initial reply within a week, with no further SLA.

## Scope

In scope: anything that leaks a broker password or message payload to another
app or to the network, bypasses the notification/dismiss permission model, or
escapes the sandbox of the web build.

Known and documented in the README's *Known limitations*, so not vulnerabilities
by themselves:

- broker URLs and passwords are stored in plaintext in app-private config, not
  in Keychain/Keystore;
- `mqtts://` uses the system trust store, with no custom CA or client
  certificate support;
- the web build needs a user gesture before it can play a message tone, and has
  no background service or share target.

The local development broker (`tools/dev-broker.ts`) is unauthenticated on
purpose and meant for a trusted network only.
