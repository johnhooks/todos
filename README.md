# todos

This is my todo list. I'm John Hooks, I manage a team of software engineers, and
this is where I keep track of my own thoughts and everything I owe other people.

![Today, with the issue panel open](docs/images/today-light.png)

## Why I built it

Most of my job is helping other people's work move. Someone's waiting on my code
review. A ticket's been sitting in QA's queue and somebody needs to go advocate
for it. A release is done, but it won't ship until someone pushes it out the
door. None of that shows up as my work in Linear or GitHub, but keeping the team
moving is my job. For a long time all of it lived in my head, in Slack threads I
meant to get back to, and in way too many browser tabs.

So I wanted a layer over Linear and GitHub just for me. My own thoughts, and the
things I owe on everyone else's work. Every item links back to where it came
from, whether that's a PR, a Linear issue, a Slack thread or a plan doc, and it
knows who I owe and who I'm waiting on.

The other half is agents. I spend all day in agent sessions now, so the list had
to be a first-class citizen there. If it were a separate app I had to remember
to open, I wouldn't. Claude reads and writes it over MCP, so when an agent
reviews a PR with me, digs through a Linear ticket or catches me up on a Slack
thread, it can add the follow-up, link it all together and note who it's waiting
on. I don't copy anything around. There's so much work in flight now with AI
programming, and leaning on agents to tie Linear, GitHub and Slack into one list
I actually track is what's kept me from drowning in it.

## How I built it

It's also an experiment. I wanted to see how far I could take a personal piece
of software if I focused on the outcomes I wanted instead of the code getting
generated. Every change started as an
[OpenSpec](https://github.com/Fission-AI/OpenSpec) proposal saying what it
should do and why, went through a design and a task list, and then an agent
built it against that spec. What I reviewed was behaviour: does the page do what
I wanted, and do the tests catch the things I'd care about breaking. I didn't
read every line.

For software with exactly one user, I think that's a totally fine trade. If you
want to know what it actually does, the specs in `openspec/specs` are the real
description.

The pages were a second experiment. My natural choice would have been a React
single-page app, and I almost went back to one. I wanted to see if
[htmx](https://htmx.org) could hold up in something like this, with lists, a
side panel and menus that change things in place, all rendered by the server. So
far it's kept up with everything I've needed.

## Where it runs

Right now it runs on my laptop: one SQLite file, the `todos` binary, and local
agent sessions talking to it over MCP. Someday I'd like to deploy it and hook it
up to all my agents, wherever they're running. Sign-in is the big missing piece
for that, and it's on the [roadmap](docs/roadmap.md).

It's built for one person, me. You might still find it useful, or at least
interesting to poke around in.

## What it is

It's my own weird blend of three things I like. From the Things app, the daily
rhythm: pick what you'll do today and set the rest aside for someday. From
Linear, the model of issues, sub-issues, projects and links. And it's dressed up
to look like Ableton Live, with flat grey panels, small dense type, and clip
colours for projects.

Under that there are labels, priorities, due dates, snoozing, comments, and
relations like "blocks" and "duplicate of". Links know what they point at, so a
GitHub PR, a Linear issue, a Slack thread or a file each show up as what they
are. People are real records with their GitHub, Linear and Slack ids, so an item
can wait on someone or be owed to them.

It's all one SQLite file behind a single Go store, and there are four ways in:

- the `todos` command line ([docs/cli.md](docs/cli.md))
- a JSON HTTP API ([docs/api.md](docs/api.md))
- an MCP server for agent sessions ([docs/mcp.md](docs/mcp.md))
- the web pages: Today, Backlog, Someday and Issues

![Backlog, grouped by project](docs/images/backlog-light.png)

![An issue's page](docs/images/issue-light.png)

The screenshots are a made-up list, for an engineering manager at a starship
yard whose teams keep [Helm](https://github.com/johnhooks/helm), a starship
operating system, and [RetroPress](https://github.com/johnhooks/retropress),
WordPress 1.2 brought back to life, running. Those are two of my other projects,
and the links in the screenshots point at their real repos.

## Trying it

[docs/getting-started.md](docs/getting-started.md) covers building it, hooking
it up to Claude Code and working on the code. The rest of the docs:

- [docs/cli.md](docs/cli.md): the command line.
- [docs/api.md](docs/api.md): the HTTP API, views and revisions.
- [docs/mcp.md](docs/mcp.md): the MCP tools and how agents use them.
- [docs/errors.md](docs/errors.md): error codes.
- [docs/roadmap.md](docs/roadmap.md): what comes next.

## License

MIT. See [LICENSE](LICENSE).
