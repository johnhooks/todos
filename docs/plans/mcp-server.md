# MCP server

What the MCP phase of `docs/roadmap.md` became and why. Worked out on 2026-10-17, when
the app moved to Cloudflare, and revised on 2026-10-18, when it moved back to Go on a
server of its own. How it is built belongs to the OpenSpec changes that follow.

## What we want

Agents in any repo, on any device, can add to the list and read it back, and so can
its owner, from any device. Every device and agent reaches the same list.

## Why the roadmap's stdio plan no longer fits

The roadmap said MCP runs over stdio: each Claude session starts `todos mcp` itself.
That came from an early proposal, chosen so nothing had to run in the background, and
listed then as unconfirmed. It went into the roadmap without being revisited. The
original design had one long-running server instead.

Stdio only works when the agent and the database are on the same machine. It cannot
serve another device. Reaching the list from several devices means a hosted server.

On 2026-10-22 `add-mcp-stdio` brought `todos mcp` back as a local way in, beside the
server rather than instead of it: a client that launches its server, or a session
given a scratch database, needs nothing running, and with `TODOS_SERVER` set it still
reaches the one list the server holds.

## Why Cloudflare, at first

Hosting the Go binary needs a server, HTTPS through a proxy, backups and sign-in, each
something to run. Cloudflare covered them, with libraries for MCP servers and the OAuth
MCP clients need, and JavaScript had official GitHub, Linear and Slack clients. So the
store was ported to a Worker in TypeScript, with one Durable Object holding SQLite.
The port reached parity with the Go store; it has since been removed, and
`git log -- worker` finds its last state.

## Why back to Go

- **Work data on a personal account.** The list is work data: tickets, pull requests,
  people and notes. The plan also had the server hold read-only GitHub and Linear
  tokens for work. A personal Cloudflare account would hold both. Where they may live
  is a question for work, and the answer may be a server work approves, which Workers
  do not fit.
- **The clients are small.** Refreshing a link needs a handful of read calls: a pull
  request's or issue's state and title on GitHub, an issue's state and title on Linear.
  Clients written for those few calls, against the APIs' own documentation, are
  enough; the official SDKs were the other half of the case for TypeScript.
- **The Go app is further along where it matters.** Its store already matches the
  specs, with Unicode case folding where the Worker only folds ASCII, fuzzing and race
  tests, and the command line is built.
- **One binary is the least to run.** On a server of our own, the command line, the
  HTTP server and MCP in one Go binary, with no runtime to keep patched, beat a Node
  service.

## Decisions

- **Go, one binary: `todos`.** It is the command line, the HTTP server and the MCP
  server, over one SQLite file.
- **One service, three ways in.** The store's operations sit behind Go interfaces, one
  per kind of record (issues, comments, labels, links, relations, projects, history),
  which `store.Service` brings together. The command line, the HTTP API and MCP each
  call them; none reaches the database another way. An HTTP client implements them
  all, so the command line works on a local file or against the server, by
  configuration.
- **The HTTP API is the full surface; MCP is a chosen subset.** Both run the same
  operations, so they behave the same. MCP tools are named and described for agents,
  and leave out what only a person should do, such as purging.
- **No RPC protocol of its own.** Inside the binary the adapters make plain calls; the
  command line reaches the server over the JSON HTTP API; MCP brings its own JSON-RPC.
- **A server, behind sign-in.** One long-running process holds the database, so there
  is one writer. Nothing but a health check is reachable without a token.
- **Sign-in is built into the binary.** `internal/auth`, a package with its own
  storage, is an OAuth authorization server, answering only on `auth.johnhooks.dev`;
  that address is its issuer, named in every token it signs. The HTTP API and MCP,
  answering only on `todos.johnhooks.dev`, accept only tokens from that issuer, issued
  for them, to the one allowed user. GitHub is the only way to sign in, and no
  passwords are held. Signing keys are secrets on the server, never in a database, so
  a copy of the data cannot forge a token. Building it is worth learning, and with its
  own address from the start, moving it into a separate server later, when another
  project needs it, changes nothing for clients.
- **No sync.** There is one database. Clients do not cache; each call reads the current
  data.
- **SQLite is enough.** Agents call the list now and then, not constantly; even ten of
  them stay far below what one SQLite writer handles.
- **The Worker is removed.** It was parked as a reference and a fallback, then fell
  behind the Go app and was removed; `git log -- worker` finds it.

## Roads not taken

- **Cloudflare Workers.** Built, then removed: see Why back to Go.
- **The Worker's TypeScript on Node.** A small port, but it would leave the command
  line in Go and two codebases.
- **A separate authorization server now (`../auth`).** It would serve other projects
  at once, but it is a second service to host and to have approved, and whoever runs
  it can issue tokens the list accepts. The package moves out when a second project
  needs it.
- **WorkOS for sign-in.** It would run the authorization server for us, free for one
  user, and stays the fallback if our own stalls. Our own was chosen to learn it.
- **Discord for sign-in.** It proves who someone is to an app but does not issue tokens
  for our server or let MCP clients register.
- **gRPC or another RPC layer** between the command line and the server. The HTTP API
  already carries every operation.
- **Interfaces and mocks in place of the database in tests.** The store's rules live in
  SQL; a mock would hide them. Tests run against real SQLite.

## What it changes

- The Cloudflare decisions in this plan's first version are replaced.
- The command line gains a remote mode; the store, its specs and the CLI stay.
- Out of scope today: sync, still true, and a mobile app; claude.ai on a phone reaches
  the MCP server like any other client.

## Noted, not decided

- **Where the server runs.** A server work owns or approves, or a personal one; asked of
  work before the first deploy. Its names follow from that: `auth.johnhooks.dev` and
  `todos.johnhooks.dev` if it is personal. Either way the WordPress site on
  `johnhooks.dev` is retired before anything is deployed under that domain. The notes
  are the most sensitive data the list holds: a manager's expectations of named people,
  kept out of Linear on purpose. That weighs on where the server may run as much as the
  tickets and tokens do.
- **Who refreshes links.** Agents, with the access they already have, so the app holds
  no work credentials; or the server too, with read-only GitHub and Linear tokens and
  our own clients. Decided with where the server runs; Slack stays with the agents
  either way.
- **The Go MCP SDK.** Younger than the TypeScript one; tried against Claude Code before
  the MCP change is planned.
- An agent can hold an item in its conversation for a while and write back over a
  newer change. A write could check it is changing the version the agent read. Worth
  considering when the write tools are planned.
