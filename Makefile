SHELL := bash
.DEFAULT_GOAL := help

COMPONENTS ?= all
export COMPONENTS

.PHONY: help check ci analyze test web apk release changelog broker tui tui-install tui-test clean

help: ## Show the available targets
	@grep -hE '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) \
		| awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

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

apk: ## Build a release APK without touching the version
	cd flutter_app && flutter build apk --release

release: ## Prepare the release commit (COMPONENTS=tui|flutter_app; DRY_RUN=1)
	case "$(DRY_RUN)" in 1) scripts/release.sh release --dry-run ;; *) scripts/release.sh release ;; esac

changelog: ## Backfill CHANGELOG.md sections for v* tags (dry run: DRY_RUN=1)
	case "$(DRY_RUN)" in 1) scripts/release.sh changelog --dry-run ;; *) scripts/release.sh changelog ;; esac

broker: ## Run the local MQTT broker for development
	bun tools/dev-broker.ts

tui: ## Build the TUI to tui/bin/beetty
	cd tui && go build -o bin/beetty ./cmd/beetty

tui-install: ## Install the TUI as 'beetty' into GOBIN
	cd tui && go install ./cmd/beetty

tui-test: ## Run the TUI test suite
	cd tui && go test ./...

clean: ## Remove regenerable build state (see scripts/clean-artifacts.sh --dry-run)
	scripts/clean-artifacts.sh
