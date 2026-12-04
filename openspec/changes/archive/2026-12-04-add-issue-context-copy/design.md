## Context

See proposal.md for why. What this builds on:

- `store.GetIssue` already returns an `IssueDetail` with the parent, sub-issues, links, comments (live only) and relations; `get_todo` is the same read. The context text needs no new store read.
- Pages are served by `internal/web` with a Content-Security-Policy that forbids scripts, set in `web.go`. Experiments use their own stricter policy. No page runs script today.
- `/assets/{name}` already serves files from `internal/web/assets`.
- The work pages list issues; there is no issue page. The issue molecule (`molecule_issue.templ`) is the one place an issue is drawn.

## Goals / Non-Goals

**Goals:**
- One click on a small icon puts everything needed to talk about an issue on the clipboard, readable by a person and an agent alike.
- A place on the row where later actions can sit, without building those actions now.
- The control still does something useful when script is off or the clipboard is refused.
- The script rule stays tight: one file from the server, no inline code.

**Non-Goals:**
- Inlining what links point to, or the history trail.
- A command line or MCP form of the text. The renderer is a pure function over `IssueDetail`, so either can reuse it later.
- Deciding the htmx versus single-page-app question; this change needs neither.

## Decisions

### The text comes from a server route, not from the page

The page does not carry the text. The control links to `/issues/{id}/context` and the script fetches it. The text is therefore current when clicked, rows stay small, and the route doubles as the no-script fallback and a thing to `curl`.

Alternative: embed the text in a `data-` attribute on each row. Rejected: it multiplies page size by every issue's comments and links, goes stale on a long-open tab, and has no fallback.

Alternative: a route under `/api/`. Rejected: the API speaks JSON with strict shapes; this is a page-side rendering for a person's paste, and `web` owns the pages' paths and their error pages.

### Plain-text markdown, one renderer over `IssueDetail`

A pure function in `internal/web/context.go` takes an `IssueDetail` and returns the text. Headings are `##` lines and lists are `-` lines, so it pastes cleanly into any agent thread. Dates are absolute days, never "3 days ago", since the paste outlives the click. The closing line gives the id and revision and names `get_todo` and `update_todo`, so an agent with the todos server connected can reread and write, and one without simply ignores it.

Alternative: JSON. Rejected: agents read prose and markdown well, people can read and edit it before sending, and JSON is what `get_todo` already is.

### One script, allowed by `script-src 'self'`

The policy gains `script-src 'self'` and `connect-src 'self'`, the second because `fetch` falls under `default-src 'none'` otherwise; nothing else is loosened. `assets/copy.js` is about thirty lines: on click of a `[data-copy]` link, fetch its `href`, `navigator.clipboard.writeText`, add a class that shows the check icon and the "Copied" announcement for 1.5 seconds. The handler calls `preventDefault` first so the page stays put; if the fetch or the write fails, it sets `location` to the link's address, so the text is shown instead.

Clipboard writes need a secure context; `127.0.0.1` and `localhost` qualify, and the server listens there. Served on another host over plain HTTP, the write fails and the fallback shows the text, which is acceptable.


Alternative: a no-script copy (a `<textarea>` the owner selects). Rejected: it is not one click, and the owner asked for a button.

Alternative: inline script with a nonce or hash. Rejected: a static file keeps the "no inline script" rule checkable by a test and needs no per-response nonce.

Experiments keep `default-src 'none'` plus inline styles, so they stay script-free.

### A trailing actions area holding icon actions

The row gets an `issue__actions` area at its end. Its entries are icon-only and share one `issue__action` look, so a link (copy context) and, later, a button in a POST form (done, snooze) can sit side by side. Only copy context exists in this change, and the spec says nothing about other actions.

The icons are quiet at rest (muted colour) and stronger on hover and focus, but always visible, so touch and the 360px layout lose nothing. An icon-only control has no visible label, so each carries visually hidden text ("Copy context") and a `title`, as the design system's icon rule requires, and the button is flat: a thin outline, the row's own background, a control high, with the icon at three quarters of the icon size. Its touch area is a row tall, reached by an invisible extension past the outline. Feedback is an icon swap: the markup holds Lucide's `copy` and `check` icons, copied into `atom_icons.templ` and added to the `icons` map as the design system describes, and the script toggles a class on the control to show the check for a moment; a visually hidden live-region text, "Copied", is announced at the same time. The words come from `data-` attributes in the markup, not from the script.

The row is already dense (details, links, notes), so placement is settled in an experiment page first, as the design system asks; the area is the last element of the row's first line unless the experiment shows otherwise.

Alternative: a visible text button on each row. Rejected by the owner: too heavy to repeat on every row.

Alternative: actions revealed on hover. Rejected: invisible on touch and to keyboard users until focus.

### Bring a single-page app no closer

This is the first script in the pages. It is progressive enhancement of a link, which is the shape htmx pages are meant to stay in. If the pages later need more script than one file of this kind, that is the moment to revisit the SPA question with real friction in hand.

## Risks / Trade-offs

- [The first script weakens the "no script" guarantee that made stored-text escaping the only XSS line] → Stored text is still escaped by templ and never becomes markup; the policy allows only `'self'`; a test asserts no inline script or handler attribute appears on any page, so a later change cannot add one quietly.
- [The pasted text holds the owner's notes, people and links, and may go into a hosted agent] → The owner clicks it and pastes it; nothing is sent by the app. The route sits behind the same local request protection as every page.
- [A very long issue makes a very long paste] → Not truncated, since a silently cut context is worse; comments are the part that grows, and the owner can edit before sending.
- [The text format becomes something agents depend on] → It is documented only by the spec's order of parts, not by exact wording, and the closing line is the one stable anchor.

## Tests

Per docs/testing.md, one layer owns each behaviour:

- Route and renderer, through the pages handler over a real store: A full issue, A bare issue, Stored text is not altered, Deleted comment, Unknown issue, Deleted issue, Malformed id, Reading changes nothing. The renderer has no test of its own; every part is reached through the route.
- Pages: Actions on every issue, Nothing from elsewhere and No inline script, over the rendered pages. The no-inline-script check scans every page the design test already enumerates.
- Not tested by a program: Copying and Works without script need a browser, and the project has no browser tests. They are checked by hand on `/design`, in light and dark, once with script blocked, and the icon's contrast and touch size are checked the same way. The script holds no logic worth a unit test.
