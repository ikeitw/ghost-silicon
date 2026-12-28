# Makefile
# Ghost-Silicon build system.
# Use a POSIX shell. Cross-compilation targets Windows amd64.

BINARY        = ghost-silicon
CMD_DIR       = ./cmd/ghost-silicon
OUT_DIR       = bin
DIST_DIR      = dist
VERSION      ?= 0.1.0
COMMIT       ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
BUILD_TIME   ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ 2>/dev/null || echo unknown)

LDFLAGS = -X ghost-silicon/pkg/version.Version=$(VERSION) \
          -X ghost-silicon/pkg/version.CommitHash=$(COMMIT) \
          -X ghost-silicon/pkg/version.BuildTime=$(BUILD_TIME) \
          -s -w

# ── Primary targets ────────────────────────────────────────────────────────────

.PHONY: all build build-windows test test-verbose test-cover test-race lint fmt tidy clean
.PHONY: tools dist install-tools version help

all: build

## build: Compile the Windows browser
build: build-windows

## build-windows: Cross-compile for Windows amd64
build-windows:
	@mkdir -p $(OUT_DIR)
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
		go build -ldflags "$(LDFLAGS)" -o $(OUT_DIR)/$(BINARY).exe $(CMD_DIR)
	@echo "→ $(OUT_DIR)/$(BINARY).exe"

## test: Run the full test suite
test:
	CGO_ENABLED=0 go test ./... -timeout=120s

## test-verbose: Run tests with verbose output
test-verbose:
	CGO_ENABLED=0 go test ./... -timeout=120s -v

## test-cover: Run tests with coverage report
test-cover:
	CGO_ENABLED=0 go test ./... -timeout=120s -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

## test-race: Run tests with race detector
test-race:
	CGO_ENABLED=1 go test -timeout=120s -race ./...

## lint: Run go vet (and staticcheck if available)
lint:
	go vet ./...
	@if command -v staticcheck >/dev/null 2>&1; then staticcheck ./...; \
	else echo "staticcheck unavailable. Run make install-tools to install it."; fi

## fmt: Format all Go source files
fmt:
	gofmt -w -s .

## tidy: Tidy go.mod and go.sum
tidy:
	go mod tidy

## clean: Remove build artifacts
clean:
	rm -rf $(OUT_DIR) $(DIST_DIR) coverage.out coverage.html

# ── Tool targets ───────────────────────────────────────────────────────────────

TOOLS = profile-inspector network-debugger sandbox-checker windows-env-checker renderer-mock
.PHONY: $(TOOLS)

## tools: Build all developer tools for Windows amd64
tools: $(TOOLS)

$(TOOLS):
	@mkdir -p $(OUT_DIR)
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o $(OUT_DIR)/$@.exe ./tools/$@

# ── Distribution ───────────────────────────────────────────────────────────────

ARCHIVE = $(DIST_DIR)/ghost-silicon-v$(VERSION)-windows-amd64.zip

## dist: Package a Windows release zip
dist: build-windows
	@mkdir -p $(DIST_DIR)
	zip -j "$(ARCHIVE)" $(OUT_DIR)/$(BINARY).exe
	zip -r "$(ARCHIVE)" configs profiles README.md
	@echo "→ $(ARCHIVE)"

# ── Helpers ────────────────────────────────────────────────────────────────────

## install-tools: Install recommended dev tools
install-tools:
	go install honnef.co/go/tools/cmd/staticcheck@latest
	go install golang.org/x/tools/cmd/goimports@latest

## version: Print the version string
version:
	@go run $(CMD_DIR) -version

## help: List available make targets
help:
	@grep -E '^## ' Makefile | sed 's/## /  /'
