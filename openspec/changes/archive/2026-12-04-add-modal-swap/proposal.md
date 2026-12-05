## Why

The status menu needs a confirmation before an issue is marked done or dropped, with an optional comment, and later dialogs (waiting on someone) will be the same shape: a small form the server fills in with the issue's own title, action and options. The only modal the pages have is the failure notice, which script clones from a template and cannot know any of that. A modal loaded from the server on demand, and the part it draws, are a mechanism with their own rules, so they land before the status change that uses them.

## What Changes

- Add a custom htmx swap style, `modal`, to the `todos` extension: `hx-swap="modal"` with `hx-target="#modal"` puts the dialog the server answered into a dock the pages carry, opens it as a modal, and removes it when it closes. Focus is in the dialog while it is open and returns to the control that opened it.
- Add a `#modal` dock to every page that draws issues, outside any panel, and make every panel fragment end with an empty out-of-band `#modal`, so a panel swapped by a confirmed action closes the dialog that confirmed it.
- Add the `confirm` part: a flat `dialog.confirm` with a heading, a message, an optional labelled comment field, Cancel and a confirm button, and a form that posts to an action the caller names, boosted like the other forms. It is drawn in the design system's roles, light and dark, tried first as an experiment.
- Add `GET /design/confirm`, which answers a made-up confirm dialog as a fragment, and a button on the design page that opens it as a modal, so the mechanism has a real use that writes nothing. The design page also draws the part open and not modal, with its controls inert.
- A failed request that is not a form post, such as the request that loads a dialog, shows the notice with its own wording and a Retry that repeats the request.
- Script is required for dialogs. The no-script rule that earlier changes wrote down is dropped for new work: this change adds nothing that falls back to a plain page. Existing pick, unpick and priority forms are unchanged.

Not included: the status menu and its route, the waiting dialog, any real write, stacking behaviour of the notice over a confirm that holds a form (checked with the status change), moving the older specs' "without script" wording.

## Capabilities

### New Capabilities
- `confirm-dialog`: the confirm part, its markup contract, look and inert variant.

### Modified Capabilities
- `htmx-extension`: the modal dock, the `modal` swap style, a panel fragment closing the modal, and the failure of a request that is not a form post. These are added requirements; they merge once `add-htmx-extension` has created the capability.
- `notice`: a failure notice is no longer drawn with a dashed outline; the look is the same as any other notice.
- `web`: the design page draws a confirm dialog, open and inert, and a button that opens one from the server.

## Impact

- `internal/web`: `organism_confirm.templ`, an experiment, `assets/htmx-todos.js` (the swap style and the failure wording), `assets/site.css`, `layout.templ` (the dock), the panel fragments from `add-htmx-extension`, a design route and handler, `design.go` and the design page, tests.
- `docs/design-system.md` (Confirm dialogs, the scripts policy), `docs/roadmap.md`.
- No store, HTTP API, MCP, CSP or schema change; the vendored htmx is unchanged.
- Depends on `add-htmx-extension` being applied and archived first: it adds to the extension and to its fragment markup.
