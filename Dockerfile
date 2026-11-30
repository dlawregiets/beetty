# syntax=docker/dockerfile:1

# Builds the Flutter web client and serves it with nginx.
#
#   docker build -t beetty-web .
#   docker run --rm -p 8080:80 beetty-web
#
# Then open http://localhost:8080. The image is self-contained apart from the
# broker: browsers cannot open raw MQTT TCP sockets, so the client needs a
# WebSocket listener and a ws:// or wss:// URL in Settings.
#
# The build downloads the Flutter SDK pinned in flutter_app/.fvmrc plus the web
# engine artifacts, so the first build needs network and a few hundred MB.

ARG DEBIAN_VERSION=bookworm-slim

# --------------------------------------------------------------- Flutter SDK --
FROM debian:${DEBIAN_VERSION} AS flutter-sdk

# Empty means "use the version pinned in .fvmrc".
ARG FLUTTER_VERSION=""

ENV FLUTTER_ROOT=/opt/flutter \
    PUB_CACHE=/opt/pub-cache \
    PATH=/opt/flutter/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin \
    CI=true \
    FLUTTER_SUPPRESS_ANALYTICS=true

# Flutter's installer needs git and an unzip/xz toolchain; the rest is the
# runtime for `flutter build web`.
RUN apt-get update \
 && apt-get install -y --no-install-recommends \
      ca-certificates \
      curl \
      git \
      unzip \
      xz-utils \
      zip \
 && rm -rf /var/lib/apt/lists/*

COPY flutter_app/.fvmrc /tmp/.fvmrc
RUN set -eu; \
    version="${FLUTTER_VERSION}"; \
    if [ -z "$version" ]; then \
      version="$(sed -n 's/.*"flutter"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' /tmp/.fvmrc)"; \
    fi; \
    if [ -z "$version" ]; then \
      echo "No Flutter version found: set --build-arg FLUTTER_VERSION=<version>." >&2; \
      exit 1; \
    fi; \
    echo "Installing Flutter ${version}"; \
    git clone --depth 1 --branch "$version" \
      https://github.com/flutter/flutter.git "$FLUTTER_ROOT"; \
    flutter --version; \
    flutter --disable-analytics >/dev/null 2>&1 || true; \
    flutter precache --web

# ------------------------------------------------------------------ Web build --
FROM flutter-sdk AS build

WORKDIR /app
COPY scripts/web-build.sh scripts/web-build.sh
COPY flutter_app/ flutter_app/

# The script runs `flutter pub get`, builds web/ and fails when the bundle is
# missing index.html, flutter_bootstrap.js, sqlite3.wasm, or drift_worker.js.
RUN bash scripts/web-build.sh

# ---------------------------------------------------------------------- Serve --
FROM nginx:alpine AS serve

COPY docker/web-nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/flutter_app/build/web /usr/share/nginx/html

EXPOSE 80

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s \
  CMD wget -q -O /dev/null http://127.0.0.1/index.html || exit 1
