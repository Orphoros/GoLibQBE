.DEFAULT_GOAL := help

.PHONY: help lint sec-check test test-native docs

GO ?= go

##@ Quality checks

lint: ## Run linter
	@echo "Running linter..."
	@command -v golangci-lint >/dev/null 2>&1 || { echo >&2 "golangci-lint is required but not installed. Aborting."; exit 1; }
	@golangci-lint run --timeout 5m
	@echo "[DONE]: Linter completed"

sec-check: ## Automatic Static Code Security Analysis
	@echo "Static Code Checking for Security Vulnerabilities..."
	@command -v gosec >/dev/null 2>&1 || { echo >&2 "gosec is required but not installed. Aborting."; exit 1; }
	@gosec ./...
	@echo "[DONE]: Security Check completed"

##@ Testing

test: ## Run all Go unit tests
	$(GO) test ./...

test-native: ## Run all tests with native QBE integration required
	REQUIRE_QBE=1 $(GO) test -count=1 -v ./...

##@ Documentation

docs: ## Generate Go API documentation in build/docs/API.md
	@echo "Generating Go API documentation..."
	@mkdir -p build/docs
	@set -e; \
		packages=$$($(GO) list -f '{{if ne .Name "main"}}{{.ImportPath}}{{end}}' ./...); \
		test -n "$$packages"; \
		{ printf '# Go LibQBE API documentation\n\n'; \
		  for pkg in $$packages; do \
			printf '## %s\n\n```text\n' "$$pkg"; \
			$(GO) doc -all "$$pkg"; \
			printf '\n```\n\n'; \
		  done; \
		} > build/docs/API.md.tmp; \
		mv build/docs/API.md.tmp build/docs/API.md
	@echo "[DONE]: Documentation generated at build/docs/API.md"

lint-ci: ## Validate GitHub Actions workflows
	@echo "Validating GitHub Actions workflows..."
	@command -v actionlint >/dev/null 2>&1 || { echo >&2 "actionlint is required but not installed. Aborting."; exit 1; }
	@actionlint
	@echo "[DONE]: Workflow validation completed"

##@ General

help: ## Display available commands
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make <command> \033[36m\033[0m\n"} /^[a-zA-Z_-]+:.*##/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)
