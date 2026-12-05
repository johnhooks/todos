## Why

`swap.js` is the app's own behaviour around htmx, written as document listeners that find their targets by class (`.issue__form`, `.bar__name`, `section[tabindex='-1']`), so a new kind of boosted form works only if it copies the right class, and most of what it does htmx can do itself: it focuses `[autofocus]` in swapped content and it swaps out-of-band content named by the response. More app behaviour is coming (the status menu's server-rendered confirm modal), and it needs one home that is the platform's own packaging for this, an htmx extension, not a growing pile of listeners.

## What Changes

- Add one htmx extension named `todos`, served as `/assets/htmx-todos.js` and switched on by `hx-ext="todos"` on the body of a page that draws issues. It replaces `/assets/swap.js`, which is removed.
- The extension holds the failure notice: on a request that gets no answer, whether the connection failed or the request timed out, it opens the notice from the page's template, with Retry and Close, and returns focus as `notice` already says. Behaviour is unchanged.
- A panel answered to a request htmx made now carries `autofocus`, so htmx moves focus to the new panel itself, and is followed by an out-of-band update of the page's status region (`#swap-status`) that says the panel's name and count, written by the server. The script that focused the panel and built the announcement is gone. A full page carries neither, so a page load still starts where it always did.
- Nothing in the extension finds an element by a styling class.
- The list-fragment answer is no longer verbatim the full page's panel: it adds `autofocus`, and the out-of-band element.

Not included: the status menu and its modal, a custom swap style for the modal (that belongs with the status change), moving `copy.js` into the extension, and any change to what a pick, unpick or priority choice does.

## Capabilities

### New Capabilities
- `htmx-extension`: the `todos` extension, what it does and how a page switches it on, and what a panel answered to htmx carries so focus and announcement need no script.

### Modified Capabilities
- `web`: the page scripts are htmx, the copy script and the extension, and the body carries `hx-ext`; the only other `hx-` elements are the boosted forms; a list fragment is the panel with `autofocus` and its status update, not verbatim the page's panel.

## Impact

- `internal/web`: `assets/htmx-todos.js` replaces `assets/swap.js`; `layout.templ` (the script list, `hx-ext` on the body); the panel components and their two handlers (`today.go`, `work_lists.go`) and the problem fragment in `web.go` for `autofocus` and the status update; `htmx_test.go` and the other tests that match panel markup.
- `docs/design-system.md` (The scripts, Fragments, Notices), `docs/roadmap.md`.
- No store, HTTP API, MCP, CSP or schema change. The vendored htmx is unchanged.
- Assumption: the extension is the home for the status change's modal swap style, which this change does not add.
