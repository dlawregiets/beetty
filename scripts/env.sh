#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
export BEETTY_ROOT="$ROOT"

if [ -d "$ROOT/.toolchains/jdk21" ]; then
  export JAVA_HOME="$ROOT/.toolchains/jdk21"
fi

if [ -d "$ROOT/.toolchains/android-sdk" ]; then
  export ANDROID_HOME="$ROOT/.toolchains/android-sdk"
  export ANDROID_SDK_ROOT="$ANDROID_HOME"
fi

if [ -d "$ROOT/.toolchains/android-user" ]; then
  export ANDROID_USER_HOME="$ROOT/.toolchains/android-user"
fi

# Gradle's user home holds the wrapper distribution and dependency cache used by
# the Flutter Android build; keep it local so builds keep working offline.
if [ -d "$ROOT/.toolchains/gradle-home" ]; then
  export GRADLE_USER_HOME="$ROOT/.toolchains/gradle-home"
fi

if [ -d "$ROOT/.toolchains/flutter-sdk/bin" ]; then
  export PATH="$ROOT/.toolchains/flutter-sdk/bin:$PATH"
fi

if [ -d "$ROOT/.toolchains/pub-cache" ]; then
  export PUB_CACHE="$ROOT/.toolchains/pub-cache"
fi

if [ -n "${JAVA_HOME:-}" ]; then
  export PATH="$JAVA_HOME/bin:$PATH"
fi
if [ -n "${ANDROID_HOME:-}" ]; then
  export PATH="$ANDROID_HOME/platform-tools:$ANDROID_HOME/cmdline-tools/latest/bin:$PATH"
fi

echo "BEETTY_ROOT=$BEETTY_ROOT"
echo "JAVA_HOME=${JAVA_HOME:-<system>}"
echo "ANDROID_HOME=${ANDROID_HOME:-<system>}"
