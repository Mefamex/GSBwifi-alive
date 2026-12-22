BINARY := gsbwifi-alive
PKG := ./cmd/gsbwifi-alive
GO ?= go
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
BUILD_DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

# Pinned analyzer versions; CI runs the same targets. staticcheck 2026.2.2 = module v0.8.2.
STATICCHECK_VERSION ?= v0.8.2
GOVULNCHECK_VERSION ?= v1.11.0
LINT_GOOS := linux windows darwin
TOOLS := $(CURDIR)/.tools

.DEFAULT_GOAL := help

.PHONY: help all install reinstall update run build test test-race vet fmt lint staticcheck vuln verify hooks snapshot clean remove dist

help: ## Show the targets
	@LC_ALL=C grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-10s %s\n", $$1, $$2}'

all: test build ## Test and build

# Lifecycle
install: hooks ## Enable git hooks, create docs/NOTES.local.md from the example
	@test -f docs/NOTES.local.md || cp docs/NOTES.local.example.md docs/NOTES.local.md

reinstall: clean install ## clean + install

update: ## go mod tidy
	$(GO) mod tidy

run: build ## Build and run in the foreground
	./$(BINARY) run

# Build
build: ## Build ./gsbwifi-alive for this OS
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags "-s -w -X main.version=$(VERSION) -X github.com/Mefamex/GSBwifi-alive/internal/cli.buildCommit=$(COMMIT) -X github.com/Mefamex/GSBwifi-alive/internal/cli.buildDate=$(BUILD_DATE)" -o $(BINARY) $(PKG)

dist: snapshot ## Cross-platform archives in dist/ (same as snapshot)

# Verification
test: ## go test
	$(GO) test ./...

test-race: ## go test -race
	$(GO) test -race ./...

vet: ## go vet
	$(GO) vet ./...

fmt: ## gofmt -w (rewrites files)
	gofmt -w cmd internal

lint: ## Check only: gofmt -l, vet, staticcheck (3 OS)
	@test -z "$$(gofmt -l cmd internal)" || { echo "gofmt kontrolü başarısız"; gofmt -l cmd internal; exit 1; }
	$(GO) vet ./...
	$(MAKE) staticcheck
	@if command -v golangci-lint >/dev/null 2>&1; then golangci-lint run; else echo "golangci-lint yok; go vet kullanıldı"; fi

staticcheck: ## staticcheck for linux/windows/darwin (pinned version, installed into .tools/)
	GOBIN=$(TOOLS) $(GO) install honnef.co/go/tools/cmd/staticcheck@$(STATICCHECK_VERSION)
	@for os in $(LINT_GOOS); do echo "staticcheck GOOS=$$os"; GOOS=$$os $(TOOLS)/staticcheck ./... || exit 1; done

vuln: ## govulncheck for linux/windows/darwin (pinned version, installed into .tools/, needs network)
	GOBIN=$(TOOLS) $(GO) install golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION)
	@for os in $(LINT_GOOS); do echo "govulncheck GOOS=$$os"; GOOS=$$os $(TOOLS)/govulncheck ./... || exit 1; done

verify: ## Full check: gofmt, vet, test, race, build
	@test -z "$$(gofmt -l cmd internal)" || { echo "gofmt kontrolü başarısız"; gofmt -l cmd internal; exit 1; }
	$(GO) vet ./...
	$(GO) test ./...
	$(GO) test -race ./...
	$(MAKE) build

hooks: ## git config core.hooksPath .githooks
	git config core.hooksPath .githooks
	chmod +x .githooks/pre-commit .githooks/pre-push

snapshot: ## Release archives in dist/ with GoReleaser, no publish
	goreleaser release --snapshot --clean

# Cleanup
clean: ## Remove build outputs
	rm -f $(BINARY) $(BINARY).exe
	rm -rf dist .tools

remove: clean ## clean + disable git hooks (keeps docs/NOTES.local.md)
	-git config --unset core.hooksPath
