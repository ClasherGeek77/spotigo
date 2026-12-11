# spotigo developer commands. Run `make help`.
#
# Go 1.22 is the last Go that runs on macOS 10.15 (Go 1.23+ needs macOS 11); on such a machine put it first on PATH.

GO        ?= go
BINARY    := spotigo
BIN_DIR   := bin
DIST_DIR  := dist
PKG       := github.com/ClasherGeek77/spotigo
VERSION   ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT    := $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
LDFLAGS   := -X $(PKG)/internal/version.Version=$(VERSION) -X $(PKG)/internal/version.Commit=$(COMMIT)
MAX_LINE  := 120
TARGETS   := darwin/amd64 darwin/arm64 linux/amd64 linux/arm64 windows/amd64

.DEFAULT_GOAL := help

.PHONY: help
help: ## show this help
	@grep -E '^[a-zA-Z_-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-12s %s\n", $$1, $$2}'

.PHONY: build
build: ## build bin/spotigo for this machine
	$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/$(BINARY) ./cmd/spotigo

.PHONY: test
test: ## run the unit tests
	$(GO) test ./...

.PHONY: race
race: ## run the unit tests with the race detector
	$(GO) test -race ./...

.PHONY: cover
cover: ## unit tests with a coverage summary
	$(GO) test -coverprofile=coverage.out ./...
	$(GO) tool cover -func=coverage.out | tail -1

.PHONY: vet
vet: ## go vet for this machine and every supported platform
	$(GO) vet ./...
	@for target in $(TARGETS); do \
		GOOS=$${target%/*} GOARCH=$${target#*/} $(GO) vet ./... || exit 1; \
		echo "vet $$target ok"; \
	done

.PHONY: fmt
fmt: ## format the code with gofmt
	gofmt -w cmd internal tools test

.PHONY: fmt-check
fmt-check: ## fail when a file is not gofmt-formatted
	@unformatted="$$(gofmt -l cmd internal tools test)"; \
	if [ -n "$$unformatted" ]; then echo "not formatted:"; echo "$$unformatted"; exit 1; fi

.PHONY: line-length
line-length: ## fail when a Go line is longer than 120 columns
	@long="$$(find cmd internal tools test -name '*.go' -exec awk 'length($$0) > $(MAX_LINE) {print FILENAME":"FNR": "length($$0)" columns"}' {} +)"; \
	if [ -n "$$long" ]; then echo "$$long"; exit 1; fi

.PHONY: lint
lint: fmt-check line-length vet ## formatting, line length, vet, and golangci-lint when installed
	@if command -v golangci-lint >/dev/null 2>&1; then golangci-lint run; \
	else echo "golangci-lint not installed, skipped (CI runs it)"; fi

.PHONY: check
check: lint test ## everything CI checks

.PHONY: cross
cross: ## build binaries for macOS, Linux and Windows into dist/
	@mkdir -p $(DIST_DIR)
	@for target in $(TARGETS); do \
		os=$${target%/*}; arch=$${target#*/}; ext=""; \
		if [ "$$os" = "windows" ]; then ext=".exe"; fi; \
		GOOS=$$os GOARCH=$$arch $(GO) build -trimpath -ldflags "$(LDFLAGS)" \
			-o $(DIST_DIR)/$(BINARY)-$$os-$$arch$$ext ./cmd/spotigo || exit 1; \
		echo "built $(DIST_DIR)/$(BINARY)-$$os-$$arch$$ext"; \
	done

.PHONY: extension
extension: ## fetch the Blockify ad blocker (pinned upstream commit + our patch) into ~/.spotigo/extension
	scripts/fetch-extension.sh

.PHONY: e2e
e2e: ## end-to-end ad blocker check: real extension, real Chrome, mock Spotify (needs Chrome, see scripts/e2e.sh)
	scripts/e2e.sh

.PHONY: app
app: ## build ~/Applications/Spotigo.app (macOS only)
	scripts/build-app.sh

.PHONY: tidy
tidy: ## sync go.mod and go.sum
	$(GO) mod tidy

.PHONY: clean
clean: ## remove build output
	rm -rf $(BIN_DIR) $(DIST_DIR) coverage.out
