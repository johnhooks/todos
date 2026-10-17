# MCP server

What the MCP phase of `docs/roadmap.md` became and why, as worked out on 2026-10-17.
It grew past MCP: the app moves to Cloudflare. How it is built belongs to the OpenSpec
changes that follow.

## What we want

Agents in any repo, on any device, can add to the list and read it back, and so can
its owner, from any device. Every device and agent reaches the same list.

## Why the roadmap's stdio plan no longer fits

The roadmap says MCP runs over stdio: each Claude session starts `todos mcp` itself.
That came from an early proposal, chosen so nothing had to run in the background, and
listed then as unconfirmed. It went into the roadmap without being revisited. The
original design had one long-running server instead.

Stdio only works when the agent and the database are on the same machine. It cannot
serve another device. Reaching the list from several devices means a hosted server.

## Why Cloudflare

Hosting the Go binary was the first option: a small server with a persistent disk,
HTTPS through a proxy, backups, and an OAuth provider (WorkOS) for sign-in. It would
work, but every one of those is something to run.

Cloudflare covers them: deploys, HTTPS and uptime, plus libraries for MCP servers and
the OAuth that MCP clients need, including registering themselves. The cost is a
rewrite in TypeScript, which is acceptable: phases 1 and 2 took a few days, and the
OpenSpec specs, which hold the behaviour, carry over. JavaScript also has the official
GitHub, Linear and Slack clients; Go lacks official Linear and Slack ones.

## Decisions

- **Cloudflare Workers, in TypeScript.** One Worker serves MCP over HTTPS, and the web
  page later.
- **SQLite in a Durable Object, not D1.** One Durable Object holds the whole list. It
  runs SQLite with real transactions, and every request goes through it, so there is
  one writer, as there is now. D1 has no interactive transactions, which writes that
  read before they write, such as the relation loop checks and history, depend on.
  Neither has custom SQL functions, so the case-folded copies used for names and
  search are written by the app, as `name_key` already is.
- **OAuth through Cloudflare's provider library.** This replaces the static token and
  WorkOS plans. Nothing is reachable without signing in.
- **No sync.** There is one database. MCP clients do not cache; each tool call reads
  the current data.
- **The CLI becomes a client of the Worker.** It no longer opens a database file.
- **The server holds read-only tokens for GitHub and Linear** and refreshes those links
  itself, so refresh no longer needs a Claude session and can run on a schedule. This
  reverses the roadmap decision that the app holds no service credentials. It still
  never writes to them.
- **Slack stays with the agents.** A read-only Slack token is not practical to manage,
  so an agent refreshes Slack links through its own Slack MCP and records the result
  through ours.
- **SQLite is enough.** Agents call the list now and then, not constantly; even ten of
  them stay far below what one SQLite writer handles.

## Roads not taken

- **Hosting the Go binary.** Workable, but a server, a proxy, backups and an auth
  provider to run.
- **D1.** Missing the transactions the store depends on.
- **Discord for sign-in.** It proves who someone is to an app but does not issue tokens
  for our server or let MCP clients register, so using it directly would mean building
  an authorization server.
- **Interfaces and mocks in place of the database in tests.** The store's rules live in
  SQL; a mock would hide them. Tests run against real SQLite.

## What it changes

- The roadmap's decisions on Go, a local SQLite file, stdio MCP and holding no service
  credentials are replaced by this plan.
- Every phase after the CLI changes, and the CLI itself becomes a client.
- Out of scope today: sync (still true) and mobile (connecting from claude.ai mobile
  would now work).

## Noted, not decided

- An agent can hold an item in its conversation for a while and write back over a
  newer change. A write could check it is changing the version the agent read. Worth
  considering when the write tools are planned.
- Whether the CLI is rewritten in TypeScript or the Go CLI stays as a thin client.
- What happens to the Go code: kept as the reference until the port matches the
  specs, or removed sooner.
- Whether `import-todo-md`, still next on the roadmap, waits for the new app.
