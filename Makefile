BINARY  := todos
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -s -w -X main.version=$(VERSION)

# templ fmt formats style blocks with prettier when it finds prettier on the
# PATH, so the experiments' CSS would be rewritten on one machine and not on
# another. Naming a command that does not exist keeps it off everywhere.
TEMPL_FMT := go tool templ fmt -log-level warn -prettier-command no-prettier

.PHONY: build dev generate test fmt check fuzz backup clean

build: generate
	CGO_ENABLED=0 go build -trimpath -ldflags '$(LDFLAGS)' -o $(BINARY) ./cmd/todos

# dev serves the list with air, rebuilt and restarted on every change to Go, a
# template, the stylesheet or a script; see .air.toml. An MCP session stays connected
# across a restart, as the server is stateless, but sees new tools or
# instructions only once it reconnects.
dev:
	air

# generate writes the pages' Go from their .templ files. The generated files
# are committed, so go build, go install and go test need no step first.
generate:
	go tool templ generate -log-level warn -path internal/web

test:
	go test ./...

fmt:
	gofmt -w cmd internal
	$(TEMPL_FMT) internal/web

# check is what runs before a commit: formatting, generated code that matches
# its .templ files, golangci-lint (vet, staticcheck, errcheck and the other
# defaults; see .golangci.yml), the tests, the tests again with the race
# detector, and the command line's tests once more against a server. The
# tests that only add volume skip under -race: they find no more races and run
# about twenty times slower there.
check:
	@test -z "$$(gofmt -l cmd internal)" || { echo "not formatted, run make fmt:"; gofmt -l cmd internal; exit 1; }
	@$(TEMPL_FMT) -fail internal/web || { echo "templ files were not formatted and now are; check them"; exit 1; }
	@go tool templ generate -check -log-level warn -path internal/web || { echo "generated code is out of date, run make generate"; exit 1; }
	golangci-lint run ./...
	go test ./...
	go test -race ./...
	TODOS_TEST_REMOTE=1 go test ./internal/cli

# fuzz searches each fuzz target for FUZZTIME in turn; go test runs only
# their saved inputs. Run it after changing link parsing or views.
FUZZTIME ?= 30s
fuzz:
	go test ./internal/links -run '^$$' -fuzz '^FuzzParse$$' -fuzztime $(FUZZTIME)
	go test ./internal/store -run '^$$' -fuzz '^FuzzViews$$' -fuzztime $(FUZZTIME)
	go test ./internal/store -run '^$$' -fuzz '^FuzzViewParts$$' -fuzztime $(FUZZTIME)

# backup copies the database TODOS_DB names, or the default one, to
# BACKUP_DIR (~/Documents/backups unless set); see scripts/backup.sh.
backup:
	scripts/backup.sh

clean:
	rm -f $(BINARY)
