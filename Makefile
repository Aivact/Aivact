GO ?= go
BINDIR ?= $(HOME)/.local/bin
COMMANDS := aivact aivact-mcp aivact-api aivact-control
COVER_PACKAGES := github.com/Aivact/Aivact/pkg/controlledwrite,github.com/Aivact/Aivact/pkg/aivact,github.com/Aivact/Aivact/internal/cli,github.com/Aivact/Aivact/internal/connectors,github.com/Aivact/Aivact/internal/httpapi,github.com/Aivact/Aivact/internal/jsonutil,github.com/Aivact/Aivact/internal/storage,github.com/Aivact/Aivact/internal/publication,github.com/Aivact/Aivact/schemas

.PHONY: install build test test-postgres coverage check release
build:
	@mkdir -p bin
	@for name in $(COMMANDS); do CGO_ENABLED=0 $(GO) build -trimpath -o bin/$$name ./cmd/$$name || exit 1; done
install:
	@mkdir -p "$(BINDIR)"
	GOBIN="$$(cd "$(BINDIR)" && pwd -P)" CGO_ENABLED=0 $(GO) install -trimpath ./cmd/...
test:
	$(GO) test -race ./...
test-postgres:
	$(GO) run ./tools/test-postgres
coverage:
	@mkdir -p reports/coverage
	$(GO) run ./tools/test-postgres -race -count=1 -coverpkg=$(COVER_PACKAGES) -coverprofile=reports/coverage/coverage.out ./...
	$(GO) tool cover -func=reports/coverage/coverage.out
check:
	$(GO) vet ./...
	$(GO) mod verify
	$(GO) run ./tools/check-publication
release:
	$(GO) run ./tools/release -targets linux/amd64,linux/arm64,darwin/amd64,darwin/arm64,windows/amd64,windows/arm64
