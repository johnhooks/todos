BINARY  := todos
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: build test fmt check fuzz clean

build:
	CGO_ENABLED=0 go build -trimpath -ldflags '$(LDFLAGS)' -o $(BINARY) ./cmd/todos

test:
	go test ./...

fmt:
	gofmt -w .

# check is what runs before a commit: formatting, golangci-lint (vet,
# staticcheck, errcheck and the other defaults; see .golangci.yml), the tests,
# and the tests again with the race detector. The tests that only add
# volume skip under -race: they find no more races and run about twenty
# times slower there.
check:
	@test -z "$$(gofmt -l .)" || { echo "not formatted, run make fmt:"; gofmt -l .; exit 1; }
	golangci-lint run ./...
	go test ./...
	go test -race ./...

# fuzz searches each fuzz target for FUZZTIME in turn; go test runs only
# their saved inputs. Run it after changing link parsing or views.
FUZZTIME ?= 30s
fuzz:
	go test ./internal/links -run '^$$' -fuzz '^FuzzParse$$' -fuzztime $(FUZZTIME)
	go test ./internal/store -run '^$$' -fuzz '^FuzzViews$$' -fuzztime $(FUZZTIME)
	go test ./internal/store -run '^$$' -fuzz '^FuzzViewParts$$' -fuzztime $(FUZZTIME)

clean:
	rm -f $(BINARY)
