# Getting started

You'll need Go 1.27. If your `go` is older, it'll download that toolchain on its
own.

```shell
git clone https://github.com/johnhooks/todos.git
cd todos
make build                     # ./todos
./todos add "Review the route scan PR" --today -p high
./todos today
./todos serve                  # the pages, the API and MCP on 127.0.0.1:8090
```

The database lives at `~/.local/share/todos/todos.db`, or wherever `TODOS_DB`
points. Open <http://127.0.0.1:8090> for the pages, and hook it up to Claude
Code with:

```shell
claude mcp add --scope user --transport http todos http://127.0.0.1:8090/mcp
```

There's no sign-in yet, so `todos serve` only listens on your own machine and
refuses any other address.

## Day to day

Most of the time I add things from the command line or let an agent add them
mid-session, and work from Today in the browser. A few commands cover nearly
everything:

```shell
./todos person add "Sam Lee" --github samlee
./todos add "Ask Sam about the QA plan" --wait-on "sam lee" --link https://linear.app/acme/issue/ABC-123
./todos today
./todos start 4                # doing it now
./todos done 4 --comment "Shipped in 2.7.0"
```

People have to exist before an item can wait on them or be owed to them. The
full command line is in [cli.md](cli.md), the HTTP API in [api.md](api.md), and
the MCP tools in [mcp.md](mcp.md).

## Using the pages

Today is everything I've picked for the day, on one page. A pick sticks around
until I unpick it, snooze it, push it to someday or close it, and anything that
keeps carrying over shows the day I first picked it, so it's obvious what I keep
putting off. Backlog is open work I haven't picked, Someday is the maybe-later
pile, and Issues is everything.

The lists have search, filters, sorting and grouping, and each one remembers how
I left it. The eye icon on a row opens the issue in the side panel; clicking the
title opens its own page, which is the link to share. I can pick, unpick, and
change status and priority right from the pages, and copy any issue as markdown,
notes, links and comments included, to start a conversation with an agent.
Everything else goes through the command line, the API or MCP.

The pages follow your system's light or dark setting, and `/design` shows every
piece of the UI in all its variations.

## Working on the code

```shell
make build   # ./todos
make dev     # todos serve under air, rebuilt and restarted on Go changes
make test    # go test ./...
make fmt     # gofmt -w cmd internal
make check   # formatting, lint and tests; run before committing
make fuzz    # fuzz link parsing and views, 30s each; FUZZTIME=5m for longer
make backup  # copy the database safely, even while todos serve runs
```

`make check` needs golangci-lint v2 built with Go 1.27 or later:
`GOTOOLCHAIN=go1.27.2 go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest`.
`make dev` needs air: `go install github.com/air-verse/air@latest`.

The pages are [templ](https://templ.guide) components with
[htmx](https://htmx.org). The generated `*_templ.go` files are committed, so
`go build` and `go test` need no step first; `make generate` rewrites them.

See [design-system.md](design-system.md) before changing a page and
[testing.md](testing.md) before changing a test.
