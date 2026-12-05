## Context

A row has a priority button that opens a popover menu of forms (`add-priority-popover`), pick and unpick forms, and copy context. The store's update takes a status and a comment in one write; setting doing picks the issue, done and dropped close it and clear the pick, a doing issue cannot be unpicked or snoozed, entering someday clears the pick, the snooze and who it waits on, a someday issue cannot be picked explicitly, and an empty comment is refused. `add-modal-swap` added the modal dock, the `modal` swap style and the `confirm` part, which has no real use yet. The lists show open (Backlog), picked (Today, any of open, doing, waiting) and someday (Someday); a waiting issue that is not picked is on no web list until a status filter exists, which is why waiting is not offered here.

## Goals / Non-Goals

**Goals:**
- Finish an issue from the web: done and dropped with an optional comment, and stop or start work with open and doing.
- Show the status on every row in a form that does not rely on colour.
- Use the modal and confirm parts for real, so what `add-modal-swap` could not test is tried.

**Non-Goals:**
- Waiting, which needs people and its own dialog; reopening done or dropped issues, which needs the Logbook; filters; snooze.
- A shared helper for the status and priority menus. They are two parts that look alike.

## Decisions

### One route, five statuses, a strict field

`POST /issues/{id}/status` mirrors the priority route: the store decides what is allowed, the handler rejects only a missing, repeated or unavailable field. `status` is required exactly once, so an absent or empty field is never read as a status. `waiting` is refused by the handler with its own message, not left to the store: the store would refuse it with a message about `waiting_on`, which means nothing on a row. `comment` is optional and at most once; the store refuses an empty comment, so the handler drops a blank one rather than turn a confirmed "Mark done" with nothing typed into an error. A store refusal is shown as the error section with its field and message, as for priority. Rejected: one route per status.

### Done and dropped load a server-rendered confirm

`GET /issues/{id}/confirm?status=done|dropped&next=` answers the `confirm` of `add-modal-swap` filled in with the issue's id and title, a comment field, and a form that posts to the status route with hidden `status` and `next`. It is a GET that reads and writes nothing, so a failed load can be repeated and a stale page cannot change anything by asking. The `next` passes through `returnPath` twice, once to build the dialog and once when posted, so the open-redirect rule holds. Rejected: a dialog per row in the page (title and routes per row, and markup nobody asked for), and a client-built dialog (the reason `add-modal-swap` exists). A missing issue answers the pages' not-found section; with no dialog in it, the modal swap changes nothing, so a click on a stale row appears to do nothing once and the next panel swap shows the truth. That is accepted rather than adding a notice for it.

### The menu's two kinds of choice

Open, doing and someday are forms like the priority menu's, boosted the same way, so a plain post works without script. Done and dropped are plain buttons with `hx-get`, `hx-target="#modal"` and `hx-swap="modal"`, not forms, because they load a dialog rather than write. Each also carries `popovertarget` naming the menu with `popovertargetaction="hide"`, so the platform closes the menu when the dialog opens and returns focus as it does for any popover; no script closes it. This is the one place the two platform features meet and is checked in a browser: that the dialog still opens, that the menu is closed behind it, and that Cancel and Escape leave focus on the row's status button. If a browser puts focus elsewhere, the fallback is for the extension's `modal` swap to hide an open popover and return focus to its invoker on close; that is a change to the extension, not the menu.

### The panel gets an id

The confirm's form sits in the dock, outside the panel, so `hx-target="closest section"` finds nothing. The panel `section` on Today, Backlog and Someday takes `id="list"`, in the page and in the fragment alike (so the "Panel only" comparison still holds), and the confirm names `#list`. The confirm part also takes the pick forms' `hx-sync`, which `add-modal-swap` left to this change: `#list:replace`, so a second submit replaces the first in flight. The part derives it from its target, so a caller cannot forget it.

### The glyph and its colour

A row's status is a circle glyph in the slot after the priority button: an empty circle for open, a half-filled one for doing, a circle with a pause for waiting, a dashed circle for someday. The shape names the status; colour only reinforces it, as the palette's rule for state is a mark that survives colour blindness. A circle was chosen over a letter because a letter next to a priority icon, an id and a title is more to read than a shape is. Open, waiting and someday are muted, so the default state does not draw the eye; doing needs a role of its own, since the accent is for urgent priority "and nothing else" and the alert colour is for overdue and blocked. The new role is a purple, the stylesheet's lavender: a new darker primitive in the light palette and the existing one in the dark, chosen so the glyph contrasts at least 4.5:1 with the control and the view behind it, which `theme_test.go` measures for other pairs and gains two: doing on a control and on the view. The dashed circle is the stylesheet's mark for a state that is not committed. The glyphs are Lucide's circle family, with one drawn on the same grid, so the icon set gains six. The glyph is hidden from assistive technology's name by the visually hidden "Status: {name}, change", as the priority icon is.

### The menu lists a glyph and a word

The menu lists Open, Doing, Someday, Done and Dropped, each its glyph and its name as text, so the glyph is never the only meaning. Done and dropped have a glyph in the menu only, since a closed issue is on no list. Waiting is added with its dialog, when a choice for it exists. The current choice has the dashed edge and `aria-current`, as in the priority menu; a waiting issue has none because waiting is not a choice yet. Someday is offered on every row: the store clears a pick and ends a doing stretch when an issue becomes someday, so one fixed menu is enough and the handler does nothing special for it.

### The row gets a status and whether it is picked

`issueRow` gains `Status`, set in `newIssueRow` from the issue it already reads, so the glyph mirrors the status the store holds. The row takes one more square for the glyph. The design page's made-up rows set `Inert` as they do for the priority badge, and the design data gains a someday row, since doing and waiting rows already exist.

## Risks / Trade-offs

- A popover hide and a modal open from the same click is the least certain part → checked in a browser first, with a stated fallback in the extension.
- A row's glyph adds a square of width on narrow screens → checked at the page's narrowest reflow; the glyph is the priority button's size beside it.
- The confirm is opened with `hx-get`, so a click on a stale row does nothing visible once → accepted; the next swap corrects it, and a notice would be wrong because the server did answer.
- The notice stacked over a confirm that holds a real post is first exercised here → covered in the browser check, since the design page's confirm cannot post.
- The route and the glyphs assume the store's rules do not change; the handler repeats none of them, so a change in the store changes what is refused, not what the handler does.

## Migration Plan

None. Apply after `add-modal-swap` (already archived); the routes, the panel id, the glyph and menu, and the colour role ship together.

## Open Questions

- The glyphs' size and the purple's exact value were settled by looking at the experiment, in light and dark.

## Tests

Per `docs/testing.md`, each behaviour once, in the layer that owns it:

- Through the handler, over real SQLite: the status route's scenarios (set, doing picks, done with and without a comment, same status, a bad field, the store's refusal, no such issue), the confirm route's scenarios, the panel id in page and fragment, and a row moving between lists after a post and a fragment request. The command line and the API do not test these again.
- The rows' markup through the handler: the glyph and its name for each status, the menu's choices and order, no someday on a picked or doing row, the current choice marked and none for waiting, the boosting attributes, and the `hx-` allowance in `htmx_test.go`.
- The confirm part's own rendering test gains `hx-sync`; its design is otherwise tested in `add-modal-swap`.
- The stylesheet: flat, no alert colour, dashed marks, the doing role as a lavender in both palettes and the two contrast pairs in `theme_test.go`.
- The design page: a row for each glyph, inert, and the open static menu. These extend the existing "Every state on one page" and inert checks.
- Not by a program, in a browser with a scratch database, light and dark: the menu opens beside the button; open, doing and someday update the panel in place; done opens the dialog as a modal with focus in the comment field, the menu closed behind it, Cancel and Escape returning focus to the status button, confirming removing the row and recording the comment; the notice over the dialog with the server stopped, Retry and Close; no policy violation.
