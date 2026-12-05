## Context

The pages have one modal, the failure notice: a `dialog.notice` that `swap.js` (soon the `todos` extension, `add-htmx-extension`) clones from a `<template>` the layout holds and fills with fixed text. It works because its words never depend on anything. The status change needs a dialog whose heading names an issue, whose form posts to that issue's route and whose later forms list people from the database; only the server can write that.

Read in the vendored htmx 2.0.11: an unknown `hx-swap` value is offered to each active extension's `handleSwap(swapStyle, target, fragment, settleInfo)`, which returns the inserted nodes (htmx then runs `[autofocus]` and `htmx:load` on them) or a falsy value to fall through; extensions are found from the element that made the request through `hx-ext`, which the body carries. `isInlineSwap` is for styles that replace the target itself and is not needed here, because the dock stays.

This change builds on `add-htmx-extension`, which must be archived first: it adds to the extension, to the panel fragments' trailing markup and to the capability that change creates. A decision made in this session governs it: script is required for dialogs, and the no-script rule written into earlier specs is dropped for new work.

## Goals / Non-Goals

**Goals:**
- Open a server-rendered dialog as a modal with one attribute pair and no per-dialog script.
- One part for confirmations, flat like the notice, which the status change fills in.
- A real, read-only use of the mechanism in the tree, so it is tried in a browser before anything depends on it.

**Non-Goals:**
- The status menu or any write; the waiting dialog; stacking the notice over a dialog that holds a posting form (checked with the status change, which has the first such form).
- Rewriting the older specs' "without script" scenarios.

## Decisions

### A swap style, not a listener

`hx-swap="modal"` with `hx-target="#modal"` is handled by `handleSwap("modal", target, fragment, settleInfo)` in the `todos` extension: return `false` for any other style; otherwise replace the target's children with the fragment's, find the `dialog`, call `showModal()`, add a one-shot `close` listener that removes it, and return the inserted nodes so htmx processes them (for any htmx attribute inside) and focuses an `autofocus` control. `showModal()` itself focuses the first control otherwise and remembers the previously focused element, so Escape and Cancel return focus to the opener without code of ours. Because the fragment holds only a dialog, an answer with none changes nothing. The extension does not evaluate script in the answer; `allowScriptTags` is already off. Rejected: an `htmx:afterSwap` listener that finds a dock and opens it (what the extension was meant to avoid), and a dialog per row in the page (markup per row, and no per-issue content).

### The dock is cleared by the panel

The dock is one empty `div#modal` outside any panel, in the layout where `#swap-status` is. A confirmed action posts, is redirected, and the panel fragment replaces the list; a trailing out-of-band empty `div#modal` in every fragment replaces the dock and so removes the dialog that confirmed it, with no code. A refused action shows the error section in place of the panel, which clears the dock too, as a pick's error replaces the list. The page behind a modal is inert, so no unrelated fragment can arrive while one is open. The dock is not inside the panel, because the swap replaces the panel and would take a dialog that is still showing with it before the response finishes.

### The confirm part

`confirmData{Title, Message, CommentLabel, Action, Fields, Target, ConfirmLabel, Inert, Open}` and a `confirm` component in `organism_confirm.templ`, as `notice` is an organism. One form holds the hidden fields, a `textarea name="comment"` with its label when `CommentLabel` is set, and two buttons; Cancel is `formmethod="dialog"` with `formnovalidate`, which closes the dialog without a request and needs no second form. The live form carries the pick forms' attributes with `hx-target` set to the caller's `Target` (the panel is outside the dialog, so `closest section` no longer finds it), and `hx-sync` is left to the status change, which knows what else is in flight. The styles are the notice's flat rules written for `.confirm`, not shared with it: the two are separate parts that happen to look alike, and a shared selector would tie one's change to the other. An inert confirm, drawn for made-up data, has `method="dialog"` and no `action`, so it cannot post whatever its fields hold, and its confirm button is disabled. It is tried first as `experiment_confirm.templ`, which draws it open like the notice experiment (an experiment runs no script, so the modal itself is checked in a browser).

### A read-only use on the design page

`GET /design/confirm` answers the inert confirm alone, as a fragment, from made-up data and nothing from the database, and the design page has a button with `hx-get="/design/confirm"`, `hx-target="#modal"` and `hx-swap="modal"`. The route answers the fragment to any request; with script required there is no page to fall back to. It gives the mechanism a real consumer and the browser check something to open, and it writes nothing. Rejected: a consumer-less change checked only by calling `htmx.ajax` from a test script.

### A failure that is not a form post

The request that loads a dialog is a GET from a button, so the notice's wording ("the change was not sent", "the issue may not have been updated") would be false, and its Retry, `form.requestSubmit()`, would not exist. The extension reads the failed request's verb (`evt.detail.requestConfig.verb`) and, for anything but a post, titles the notice "The server did not answer", says nothing was changed, and Retry activates the control that made the request (`evt.detail.elt.click()`); Close and Escape focus that control. The form-post wording and behaviour are untouched.

## Risks / Trade-offs

- The part has no real consumer until the status change; the design page's read-only dialog is the stand-in, and the live form's boosted attributes are tested by rendering it, not by posting.
- The dialog removes itself on close; a dialog removed by the dock's out-of-band swap while open fires no `close` event, which is fine because it is gone, but focus then falls to the body until the new panel's `autofocus` takes it, which it does.
- `handleSwap` is htmx's extension API; if a later htmx changes it the one file is rewritten, as for the rest of the extension.
- The notice stacked over a confirm that holds a post (server down at confirm time) is unverified until the status change has one; the design page's confirm cannot post.

## Migration Plan

None. Apply after `add-htmx-extension` is archived; the dock, the swap style, the part and the design route ship together.

## Tests

Per docs/testing.md:

- Through the handler: every page that draws issues and the design page hold one empty `div#modal` outside any section; a panel fragment of each list and an error end with the empty out-of-band `#modal`, a full page has no out-of-band element; `GET /design/confirm` answers a `dialog.confirm` alone with its confirm button disabled, no posting form, over a store that cannot be read; the design page draws an open inert confirm and the opener button with `hx-get`, `hx-target` and `hx-swap`.
- The part, rendered as `renderNotice` renders the notice: one markup contract (heading, message, one form, hidden fields, `textarea name="comment"` with its label only when asked, Cancel and confirm, the boosting attributes with the caller's target), the inert variant, text escaped.
- The stylesheet: the confirm rules declare no shadow or transition, name colours only through roles and never the alert role (the existing Flat and role tests cover shadow, transition and colour values for the whole sheet; add the alert-role check for `.confirm`).
- Not tested by a program, checked in a browser with a scratch database, light and dark: the design page's button opens the dialog as a modal with the page inert and focus inside, Escape and Cancel close it with focus back on the button, a second open replaces the first, a panel swapped while a dialog is open (opened with `htmx.ajax` on a work page and then a real pick) removes it, the notice opens with its own wording when the dialog cannot load, Retry loads it, no policy violation.
