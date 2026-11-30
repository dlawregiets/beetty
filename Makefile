SHELL := bash
.DEFAULT_GOAL := help

.PHONY: help check ci analyze test web apk release broker bump-patch bump-minor bump-major tui tui-install tui-test clean

help: ## Show the available targets
	@grep -hE '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) \
		| awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

bump-patch: ## Bump the patch version, then run check and ci
	scripts/bump-version.sh patch
	$(MAKE) check
	$(MAKE) ci

bump-minor: ## Bump the minor version, then run check and ci
	scripts/bump-version.sh minor
	$(MAKE) check
	$(MAKE) ci

bump-major: ## Bump the major version, then run check and ci
	scripts/bump-version.sh major
	$(MAKE) check
	$(MAKE) ci

check: ## Fast checks: syntax, analyze, tests
	scripts/ci.sh

ci: ## Full checks, including web and APK builds
	scripts/ci.sh --full

analyze: ## Static analysis only
	cd flutter_app && flutter analyze

test: ## Unit and widget tests only
	cd flutter_app && flutter test

web: ## Build the release web bundle
	scripts/web-build.sh

apk: ## Build a release APK without bumping the version
	cd flutter_app && flutter build apk --release

release: ## Bump the build number, build and archive an APK in apks/
	scripts/android-release.sh

broker: ## Run the local MQTT broker for development
	bun tools/dev-broker.ts

VERSION := $(shell sed -n 's/^version:[[:space:]]*\([0-9.]*\)+.*/\1/p' flutter_app/pubspec.yaml)
TUI_LDFLAGS := -X github.com/dlawregiets/beetty/tui/internal/ui.Version=$(VERSION)

tui: ## Build the TUI to tui/bin/beetty
	cd tui && go build -ldflags "$(TUI_LDFLAGS)" -o bin/beetty ./cmd/beetty

tui-install: ## Install the TUI as 'beetty' into GOBIN
	cd tui && go install -ldflags "$(TUI_LDFLAGS)" ./cmd/beetty

tui-test: ## Run the TUI test suite
	cd tui && go test ./...

clean: ## Remove regenerable build state (see scripts/clean-artifacts.sh --dry-run)
	scripts/clean-artifacts.sh
