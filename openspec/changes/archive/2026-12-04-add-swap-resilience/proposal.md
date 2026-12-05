## Why

The boosted pick and unpick forms (`add-htmx`) update a list in place, and three things were left rough. After a swap the clicked button is gone and focus drops to the page, so a keyboard user must tab from the top and a screen reader hears nothing change. Two quick clicks can send two requests whose answers arrive out of order, so an older panel can overwrite a newer one, and a second click on the same row can post twice. And when the request gets no answer at all (the server stopped, the network failed, it timed out) nothing happens: the button looks dead.

The last one needs somewhere to say what happened. A message that interrupts the page and must be answered is a dialog, and the pages have none. The server will want the same part (a refused or failed action, shown the same way), so it is one part with two ways to make it, drawn identically.

## What Changes

- After a boosted pick or unpick, focus moves to the swapped panel and a polite status region says what the list now holds (its name and count), so a keyboard or screen-reader user keeps their place.
- While a pick or unpick is in flight its button is disabled, and it is released when the request ends however it ends (answered, refused, no answer, timed out), so a second click cannot post twice.
- The boosted forms are synchronised per panel: a newer request replaces an older one's response, so a stale panel never overwrites a newer one.
- A boosted request that gets no response shows a notice, a modal dialog: a title, a message, Retry and Close. Retry resubmits the failed form; Close, Escape and the return of focus are the native dialog's.
- The notice is one part, `notice`, with one markup contract. The server renders it (a templ component, used on the design page and for the one template every page with rows carries), and script makes one by cloning that template, so both look the same. It is flat, thin-lined and in the design system's roles, dashed to mark a failure, never alert red, in light and dark.
- A request timeout is set in the htmx config so a hung request ends as a failure.
- One new script, `/assets/swap.js`, from the server: focus, announce, and the notice. No inline script, and the policy does not change.
- `docs/design-system.md` and the design page gain the part; it is tried first as an experiment.

Not included: changing how a refused pick (a response with an error status) is shown, which stays the error section in place of the panel; offline queueing; React islands; drag to reorder; notices for anything but a failed boosted request.

## Capabilities

### New Capabilities
- `notice`: the modal notice part, its markup contract, its server and script forms, and what a failed boosted request does with it.

### Modified Capabilities
- `web`: the pages' scripts now include `/assets/swap.js`, the htmx config sets a timeout, and the design page shows the notice.
- `pick-actions`: the boosted forms disable their button while in flight and synchronise per panel, and an in-place update moves focus and announces.

## Impact

- `internal/web`: `assets/swap.js`, `assets/site.css` (notice, status region, panel focus ring), a `notice` templ component and the template in `layout.templ`, `tabindex="-1"` on the panels, the status region in the shell, `hx-disabled-elt` and `hx-sync` on the pick forms, `timeout` in `htmxConfig`, a design page example and an experiment.
- `docs/design-system.md` (Notices, the scripts rule), `docs/roadmap.md`.
- No store, API, MCP, CSP or schema change.
- Depends on `add-htmx`, which this change's deltas are written over; archive it first.
