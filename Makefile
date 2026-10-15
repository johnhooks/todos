BINARY  := todos
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: build test fmt check clean

build:
	CGO_ENABLED=0 go build -trimpath -ldflags '$(LDFLAGS)' -o $(BINARY) ./cmd/todos

test:
	go test ./...

fmt:
	gofmt -w .

# check is what runs before a commit: formatting, vet, staticcheck and the
# tests with the race detector.
check:
	@test -z "$$(gofmt -l .)" || { echo "not formatted, run make fmt:"; gofmt -l .; exit 1; }
	go vet ./...
	staticcheck ./...
	go test -race ./...

clean:
	rm -f $(BINARY)
