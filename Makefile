BINARY := gsbwifi-alive
PKG := ./cmd/gsbwifi-alive
GO ?= go
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
BUILD_DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

.DEFAULT_GOAL := help

.PHONY: help all install reinstall update run build test test-race vet fmt lint verify hooks snapshot clean remove dist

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
	gofmt -w .

lint: ## Check only: gofmt -l, vet, staticcheck if installed
	@test -z "$$(gofmt -l .)" || { echo "gofmt kontrolü başarısız"; gofmt -l .; exit 1; }
	$(GO) vet ./...
	@if command -v staticcheck >/dev/null 2>&1; then staticcheck ./...; else echo "staticcheck yok; CI çalıştırır"; fi
	@if command -v golangci-lint >/dev/null 2>&1; then golangci-lint run; else echo "golangci-lint yok; go vet kullanıldı"; fi

verify: ## Full check: gofmt, vet, test, race, build
	@test -z "$$(gofmt -l .)" || { echo "gofmt kontrolü başarısız"; gofmt -l .; exit 1; }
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
	rm -rf dist

remove: clean ## clean + disable git hooks (keeps docs/NOTES.local.md)
	-git config --unset core.hooksPath
