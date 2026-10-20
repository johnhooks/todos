BINARY  := todos
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: build dev test fmt check fuzz clean worker-install worker-dev

build:
	CGO_ENABLED=0 go build -trimpath -ldflags '$(LDFLAGS)' -o $(BINARY) ./cmd/todos

# dev serves the list with air, rebuilt and restarted on every Go change; see
# .air.toml. An MCP session stays connected across a restart, as the server is
# stateless, but sees new tools or instructions only once it reconnects.
dev:
	air

test:
	go test ./...

fmt:
	gofmt -w cmd internal

# check is what runs before a commit: formatting, golangci-lint (vet,
# staticcheck, errcheck and the other defaults; see .golangci.yml), the tests,
# the tests again with the race detector, and the command line's tests once
# more against a server. The tests that only add volume skip under -race:
# they find no more races and run about twenty times slower there. The
# Worker's checks follow: generated types current, types, lint, formatting
# and its tests.
check:
	@test -z "$$(gofmt -l cmd internal)" || { echo "not formatted, run make fmt:"; gofmt -l cmd internal; exit 1; }
	golangci-lint run ./...
	go test ./...
	go test -race ./...
	TODOS_TEST_REMOTE=1 go test ./internal/cli
	@test -d worker/node_modules || { echo "the Worker's dependencies are missing, run make worker-install"; exit 1; }
	cd worker && pnpm check

worker-install:
	cd worker && pnpm install --frozen-lockfile

# worker-dev serves the Worker on http://localhost:8787, its Durable Object
# kept in worker/.wrangler between runs.
worker-dev:
	cd worker && pnpm dev

# fuzz searches each fuzz target for FUZZTIME in turn; go test runs only
# their saved inputs. Run it after changing link parsing or views.
FUZZTIME ?= 30s
fuzz:
	go test ./internal/links -run '^$$' -fuzz '^FuzzParse$$' -fuzztime $(FUZZTIME)
	go test ./internal/store -run '^$$' -fuzz '^FuzzViews$$' -fuzztime $(FUZZTIME)
	go test ./internal/store -run '^$$' -fuzz '^FuzzViewParts$$' -fuzztime $(FUZZTIME)

clean:
	rm -f $(BINARY)
