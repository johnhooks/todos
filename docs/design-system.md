# Design system

How the pages `todos serve` serves look, and the rules a page and the stylesheet
follow. Read this before changing a template or `internal/web/assets/site.css`.
`internal/web/theme_test.go` holds the stylesheet to the rules it can check, and
`/design` shows the palette and every part, by level, in each of its variations,
from made-up issues, with experiments beside it.

## The look

The pages are modelled on Ableton Live: flat, dense, grey panels on a darker frame,
one warm colour kept for what is urgent, a few colours for what a row's details say
(waiting, needing attention, and each project's clip colour), and a light and a dark
mode built from the same relationships. A page is a panel with a header bar holding the page's name and
small display boxes for numbers such as the date and the count. Below the bar, rows
sit on a lighter view, one pixel apart. Type is one small system sans with
tabular numerals. There are no shadows, gradients or transitions.

The mode follows the browser's or the system's light or dark setting. Nothing on the
page switches it, and nothing is stored.

## Colours

Colours come in two tiers.

**Primitives** are the only place a colour value is written. Greys are named by
their channel value, so `--grey-165` is `#a5a5a5` and they sort from black to white;
other hues are named by hue and weight, such as `--amber-400`.

**Roles** say what a colour is for. A rule names roles, never primitives, and a mode
is a list of role assignments: `:root` assigns the light ones, and the dark block
reassigns every role to another primitive.

| Role | For | Light | Dark | Live's colour |
|---|---|---|---|---|
| `--color-frame` | behind the panels | `--grey-110` | `--grey-36` | SurfaceArea |
| `--color-surface` | the panel and the header bar | `--grey-165` | `--grey-54` | SurfaceBackground |
| `--color-view` | the list, where things are read | `--grey-198` | `--grey-62` | DetailViewBackground |
| `--color-control` | displays | `--grey-207` | `--grey-30` | ControlBackground |
| `--color-selected` | the row whose issue the issue panel holds | `--grey-223` | `--grey-36` | none |
| `--color-line` | one-pixel borders and separators | `--grey-79` | `--grey-17` | ControlContrastFrame |
| `--color-text` | text | `--grey-18` | `--grey-216` | ControlForeground |
| `--color-muted` | secondary text | `--grey-79` | `--grey-170` | none, see below |
| `--color-accent` | an urgent priority, and nothing else | `--amber-400` | `--amber-300` | ChosenDefault |
| `--color-on-accent` | text on the accent | `--grey-18` | `--grey-7` | ControlOnForeground |
| `--color-focus` | the keyboard focus ring | `--cyan-800` | `--cyan-400` | RangeDefault |
| `--color-waiting` | a waiting issue's waiting detail | `--blue-800` | `--blue-300` | none |
| `--color-doing` | the glyph of an issue that is doing | `--lavender-800` | `--lavender-300` | none |
| `--color-alert` | an overdue due date, and what blocks an issue | `--red-800` | `--red-300` | none |
| `--color-canvas` | the design page's own background, which no part uses | `--grey-223` | `--grey-17` | none |
| `--color-project-<name>` | a project's colour, one role per name | the same primitive in both modes | | the clip colours |

Each project has one of Live's fourteen clip colours: `rose`, `orange`, `ochre`,
`yellow`, `lime`, `green`, `mint`, `aqua`, `sky`, `blue`, `lavender`, `violet`,
`magenta` and `white`. Live keeps a clip's colour in both themes, so each project
role names the same primitive in light and dark; the dark block still assigns it, as
it assigns every role. A project gets its colour when it is created, the one the
fewest live projects have.

The values are Live 12's Default Neutral Medium themes, with three departures for
contrast:

- Live's secondary text, TextDisabled, is too faint to read a list by, so muted text
  is darker in light and lighter in dark.
- Dark text is Live's High contrast value, `#d8d8d8`, so muted text still reads as a
  step below it.
- Live's cyan is too pale for a focus ring on the light view, so light mode uses a
  dark teal.

Waiting and alert are not Live's: they were tried as an experiment and kept. Each
clears 4.5:1 on the view in both modes, since they colour text.

## Sizes

Sizes are in pixels, as Live's interface is drawn; browser zoom still scales them.

- `--font`: the system sans. Numbers sit in tabular numerals: ids, the date, the
  count and the details.
- `--text-sm` 11 px for details, displays and notes; `--text-md` 12 px for
  titles; `--text-lg` 14 px for a page's name; `--text-xl` 18 px for an issue page's
  title, the one place a title is read on its own; `--leading` 1.35.
- `--space-1` to `--space-4`: 4 to 16 px in steps of 4.
- `--control-height` 20 px for displays, the page's name and an icon's square;
  `--row-height` 28 px, the least a row takes.
- `--icon-size` 16 px.
- `--radius-control` 2 px and `--radius-panel` 4 px.
- `--line` 1 px and `--focus-width` 2 px.
- `--page-width` 720 px for standalone panels, and `--column-width` 400 px, the
  narrowest a catalogue column gets, and the narrowest the list gets beside the
  issue panel. `--menu-width` 208 px sizes the desktop menu, and `--panel-width`
  340 px the issue panel.

## Parts, by level

The parts follow atomic design. Each is a templ component in `internal/web` and its
own BEM block, so it looks the same wherever it is drawn. A Go package is one
directory, so a part's level is its file's prefix. Every part is a function in the
one package, so any page can draw any part, and two parts with one name fail to
build.

```
internal/web/
  layout.templ        the document every page fills, holding the page's one <main>
  atom_*.templ        the smallest parts
  molecule_*.templ    parts built from atoms
  organism_*.templ    sections of a page
  page_*.templ        one per route
  experiment_*.templ  concepts tried out, outside the rules
```

- A component is named for its BEM block in camel case, and takes what it draws as
  typed parameters: a value for an atom, a view type for a molecule or an organism.
  A view type that would share a component's name ends in `Data`, as `todayData`
  and `barData` do.
- A part that wraps other markup takes it as children, as the design page's
  `stage` does.
- `make generate` writes each file's `_templ.go` beside it. Both are committed, and
  `make check` fails when they disagree or a `.templ` file is not formatted.
- templ renders a line break between inline content as one space, but none after a
  part that another part follows. Keep inline content that must touch on one line,
  and put text that follows a part through `text`, as a row's project colour and
  project name do. Static text loses its line breaks, so text whose breaks show is
  a string expression.

**Tokens** are the colours and sizes above, the level below atoms.

**Atoms:**

- **Icon** (`icon<Name>`, `atom_icons.templ`): see Icons below.
- **Priority** (`priority`): a priority's icon in a square of control height, so the
  rows line up, in muted text's colour on a neutral control background. An urgent
  priority's square is lit amber, the one
  place the accent shows. No priority uses a muted minus icon, labelled No priority
  for hover and screen readers.
- **Status** (`status`, `statusMark`): a circle glyph of control height, after the
  priority and before the id: an empty circle for open, a half-filled one for doing, a
  circle with a pause for waiting, a dashed one for someday. The shape names the status
  and colour only reinforces it, so it reads without colour. Open, waiting and someday
  are muted; doing has its own role, a purple (the accent is for urgency, the alert
  colour for what is overdue or blocked). A circle with a check and one with a cross
  are drawn for done and dropped in the menu only. Its name is read out as hidden
  text. A made-up row keeps the plain glyph, outside any button.
- **Display** (`display`, `displayDate`): a value in a box, such as the date or the
  count: the control colour, a line frame, control height, text colour and tabular
  numerals.
- **Project colour** (`projectColor`): a small square in a project's colour, framed
  by a line so the paler colours still show on the view, drawn before the project's
  name. It is hidden from a screen reader; the name says which project.

**Molecules:**

- **Bar** (`bar`): a header on the surface. It holds a name when given, an `<h1>`
  in the text colour lined up with the rows, then a date and a count when given, and
  nothing in muted text. The view header's bar holds the view's name and Today's
  day; the panel's holds only the count. The name is never lit: the accent would show
  every day and read as urgent.
- **Row** (`issue`): on the view, at least a row high, separated by a line. Its
  priority, its id in bold, its status, a preview and the title share a first
  line a control high, so they sit level even when the title wraps. The id takes a
  column four digits wide, its digits one width and right-aligned, so the status and
  title line up for ids up to 9999. The title opens the issue's page; the preview, a
  small eye named "Preview issue 7" just before it, shows the issue in the side panel
  instead, and carries the selected row's `aria-current`. A click on the preview with
  a modifier key or the middle button opens the page in a new tab, as any link would. A row with no
  priority shows a muted dash in the same square, so the ids stay aligned. A row's state is said in
  its details, never by changing the row's own background or edges, which reads as
  a pressed button, or by boxing a detail, which clutters the line. The one
  exception is the row whose issue the issue panel holds, filled with the selected
  colour, as a selected row in Linear is: it is a selection, not a state of the issue, and a
  fill moves nothing, where bold would widen the title and rewrap it. Waiting and the
  people waited on are in the waiting colour; an overdue due date and what blocks
  the issue are in the alert colour; the project carries its colour. The title is a
  link to the issue's page; the row's preview selects the issue in the issue panel
  instead; the selected issue's row takes the
  selected colour (`issue--opened`, see above) and its preview carries `aria-current`. A row shows only the
  properties in effect, short by default (see Display); everything else about the
  issue is in its panel. A doing
  issue's details start with since when it has been doing, in plain text, as the
  Doing heading already says what it is. The row ends its first line with an
  actions area (see Actions below). Notes, text a
  person wrote, are plain on the row and keep their line breaks; no box or
  background, which would make a card inside the row.
- **Shell menu** (`shellMenu`): the application's navigation, modelled on Live's
  browser. It is a panel on the surface with a header bar holding the name, as high
  as a view's bar so the two lines meet; a section label in small capitals; then one
  row per destination, a row high, flush to the panel's edges, with no box or
  separator. The current destination is bold on the view's colour, the one place the
  menu uses it. The section label is text colour, not muted, since muted text does
  not read on the surface. It holds only destinations that exist: no counts, glyphs,
  project or person sections until there is data and a page for each.

**Organisms:**

- **Panel** (`today`, `problem`): a `<section>` on the surface with panel corners,
  inset from the frame by `--space-2`. Today is its bar, then its rows on the view or
  a muted message saying nothing is picked; the error panel sits on the view, since
  its message is muted. When any pick is doing, Today's rows fall into two groups,
  Doing and Next, each under a heading on the surface, in the text colour since muted
  text does not read there; with nothing doing there are no headings. A group is one
  shared part (`groupOfIssues`, the `issue-group` block): a heading and its rows, the
  heading carrying a count in normal weight on a grouped work list and none on Today. Under the picks,
  what was done or dropped today, picked or not, is a fold (`doneToday`, a native
  `details`) headed "Done and dropped" and its count, folded when drawn: one line an
  issue, its status glyph as a mark, its id and its title, muted on the view, with
  nothing to act on. It is a record of the day, not a list to work from.

- **Issue panel** (`issuePanel`): an issue's properties, an `<aside>` named by its heading,
  under the view header on the list's right, level with the list's top. It is always
  there unless hidden: it holds the issue selected on the page, else, on a page load,
  the view's remembered selection or the list's first issue (`issue-panel--auto`, its
  row marked), else says there is no issue to show. The bar holds an Open link to the
  issue's page. It
  is flat: the view's background, a thin line, panel
  corners, no shadow and no transition. A bar on the surface holds Close, which hides
  the panel as the header's toggle does; then a head
  with the priority and status buttons, the id in bold and the title as the heading;
  the row's actions; the properties as a list of muted labels and values, every one in
  a fixed order whatever the row shows, a value the issue lacks saying so in muted text
  ("No project", "Not snoozed"), and never status, priority or the pick, which the
  head and the actions already say (a pick carried over from an earlier day says its
  day beside unpick); then boxes, each under a small-capitals heading, for
  links, the parent, how many sub-issues are closed, and the relations (a blocker in
  the alert colour); then, when the issue has notes or comments, a line naming them
  ("Notes and 2 comments") that links to the issue page, which holds them. Its notes,
  sub-issue list and comments are the page's, not the panel's, so it stays short
  beside a list. Parent and relations select that issue, as a row's preview does. The
  panel's content is `issueProperties`, the part the issue page draws beside its main
  column too. The boxes are `div`s, so the
  list panel stays the page's one `section`. The actions' menus have ids of their own
  (`priority-menu-7-panel`), so they never share one with the row's, and their forms
  swap `#list`, as no section holds them. Hidden, the page draws an empty, `hidden`
  slot, so a selection has a target. A missing or deleted issue's panel
  says so and shows nothing else. Made-up panels draw their actions disabled and their
  issues and links as text.

**Pages** fill the layout with a title and their content, drawing organisms.

**Focus** belongs to no part: a strong ring in the focus colour, offset by a line, on
keyboard focus only. A mouse click draws nothing.

## Icons

Icons are Lucide's, copied into `internal/web/atom_icons.templ` as components named
for Lucide's names, such as `iconSquareExclamationPoint` for
`square-exclamation-point`, with Lucide's licence in a Go comment that never reaches
a page. `icons` maps each Lucide name to its component, and the design page draws
every icon in it, so a new icon is a component and a line there. A page draws them
inline, so they load nothing and the policy needs no change.

- Copy an icon as Lucide draws it, adding only `class="icon icon--<name>"` and
  `aria-hidden="true"`. The stylesheet draws every icon at a stroke of 3, 2 px at
  `--icon-size`, since Lucide's own 2 is too faint to scan.
- Strokes are `currentColor`, so an icon takes its element's colour role and follows
  the mode. Never write a colour in an icon.
- The meaning goes in text beside the icon, visually hidden if need be, and in a
  `title` for hover. An icon is never the only way something is said.
- Priority is Lucide's `chart-no-axes-column-increasing`, three rising bars, with
  those above the level faint: one solid for low, two for medium, three for high.
  Urgent is the lit square holding the mark of `square-exclamation-point`, whose own
  square is hidden, since the lit square stands in for it.

## Actions

A row's actions are icon-only links or buttons in `issue__actions`, at the end of the
row's first line. An action is a flat button a control high: a thin line outline, the
row's own background (no fill), and an icon at three quarters of `--icon-size`. Its
touch area is a row tall, reached by an invisible extension past the outline, so the
row does not grow. It is muted, and the text colour with a stronger outline on hover
and keyboard focus; it is always drawn, never revealed by hover, so touch and narrow
screens lose nothing. Its name is visually hidden text beside the
icon, and a `title`, as the icon rule requires.

Copy context is a link to `/issues/<id>/context`, the issue as plain text for a
thread with an agent. With script it copies that text and shows Lucide's `check`
for a moment, saying "Copied" through a status region; without script it is the
link.

Pick and unpick are the pages' first writes. Each is a form (`issue__form`) holding
one action button, posting to `/issues/<id>/pick` or `/unpick` with a hidden `next`
naming the page, and answered by a redirect back, so it works without script; with
script htmx boosts the form and swaps only the list panel (see Fragments). The
button is disabled while the request is in flight and released however it ends, and
a newer request replaces an older one's answer. After the swap focus is on the new
panel and a status region says its name and count. Pick
(Lucide's `calendar-plus`) is on an open or waiting issue not picked, as on Backlog;
unpick (`calendar-minus`) is on a picked issue that is not doing, as on Today; a
someday or doing row has neither, since the store refuses both. They come before copy
context. A row of the design page or an experiment draws them as a disabled button
in no form, with a dashed outline, because its ids are made up and can equal real
ones: a part that writes must never be live there.

**Priority menu.** On a live row the priority badge is a button (`priority--button`)
that opens the row's menu, so the priority can be changed where it is read. It keeps
the badge's look and size, is named "Priority: high, change" by hidden text and a
`title`, and has a row-tall touch area like an action. The menu is the platform's
popover: the button carries `popovertarget` and the menu is `div.priority-menu[popover]`
with the issue's id in its own, so opening, light dismiss, Escape and returning focus
need no script and work with scripts blocked. It lists the five priorities in the
order none, urgent, high, medium, low, each its own boosted `issue__form` posting
`priority` to `/issues/<id>/priority` with the page as `next`, so a choice swaps the
list panel exactly as a pick does (see Fragments); a row moves because lists sort by
priority, so the panel is swapped and the row never edited in place. A choice is the
icon and its name as text, so the icon is never the only meaning, at least a row tall;
the current one carries a thin dashed edge and `aria-current`, the state mark used
elsewhere, never the alert colour. The menu is flat: a thin line, the view's
background, no shadow, no motion. The policy forbids an inline `style`, so the menu is
placed in the stylesheet by the button's implicit anchor (`position-anchor: auto`,
which this needs to resolve, then `top: anchor(bottom)` and `left: anchor(left)`),
flipping above the button where there is no room below; where anchor positioning is
missing the menu is centred in the window, which still works. The design page draws it
once, open in the flow, with disabled choices in no form (`priority-menu--static`),
and a row there keeps the plain badge for the same reason a pick is disabled.

**Status menu.** On a live row the status glyph is a button (`status--button`) that
opens the row's menu, built as the priority menu is: a popover (`div.status-menu`) with
the issue's id in its own, anchored under the button, flat, the current choice with a
thin dashed edge and `aria-current`. It lists Open, Doing, Someday, Done and Dropped, each its
glyph and its name as text. Waiting is not offered, since it needs a person to wait on; a waiting row
marks no choice. Someday is offered on every row. Open, doing and someday are boosted
`issue__form`s posting `status` to `/issues/<id>/status` with the page as `next`, so
the list panel is swapped as a pick does; the Today and work-list panels carry
`id="list"` for that. Done and dropped are buttons that load the confirm dialog from
`/issues/<id>/confirm` into the modal dock (`hx-swap="modal"`) and hide the menu
(`popovertargetaction="hide"`), so the dialog's optional comment is recorded with the
change. The design page draws the menu once, open and disabled (`status-menu--static`).

**The scripts.** The pages that draw rows run three scripts from the server:
`/assets/htmx.min.js`, then `/assets/copy.js` and `/assets/htmx-todos.js`, the app's
own htmx extension, switched on by `hx-ext="todos"` on the body. The app's behaviour
around htmx goes in that one extension (its `onEvent` and its `modal` swap style), not
in listeners on `document`, and it finds nothing by a styling class. Script is expected:
a dialog comes from the server through that swap style and nothing falls back to a plain
page for it; the pick, unpick and priority forms still post as plain forms, and a new
part keeps such a fallback only where it costs nothing, never as a requirement. The policy allows
scripts and `fetch` from the server itself and nothing else; no page holds inline
code or an event-handler attribute, and the error page and an experiment's page load
no script at all, so their actions are plain links. htmx is configured by a
`htmx-config` meta tag, with no eval, no script tags in swapped content, no indicator
styles, no history cache, only same-origin requests, and a 15 second timeout so a
hung request ends as a failure. Only the pick, unpick, priority and status forms, a status menu's done and dropped buttons, the body's
`hx-ext`, a confirm dialog's form and the design page's opener button carry `hx-`
attributes (`hx-boost`, `hx-target="closest section"`, `hx-swap="outerHTML"`,
`hx-push-url="false"`, `hx-disabled-elt="find button"`,
`hx-sync="closest section:replace"`): a new boosted part is a design decision, not a
habit. The view header's filter values, chip remove links, Reset link, ordering links
(the fields and the arrow), switches, property chips and the display's Reset are the
one boosted part that
pushes its address (`hx-target="#list"`, `hx-push-url="true"`,
`hx-sync="#list:replace"`): a filter is a place, not an action, so it goes into history
and Back returns to the list as it was. An ordering is a place too. They also carry
`hx-headers` with `Todos-View-Choice: true`, which marks the request as a choice made on
the page: the server saves the view's state, without its search or page, as the view's
preference. A page load of the view's bare path redirects to that state, so a view opens
the way it was last left, while any address with a query shows exactly what it names
and saves nothing, nor does an action's redirect back to the view.

**Selecting an issue.** The selected issue is page state, never in the address. A
row's preview and the panel's issue links are links to the issue's page (`/issues/7`),
so a page without script opens it, carrying `hx-get` to the panel's route
(`/issues/7/panel`), `hx-target="#issue-panel"`, `hx-sync="#issue-panel:replace"`, no
push, `Todos-View-Choice`, and `data-select` with the id. The route answers the panel
alone and the status text ("Issue 7, Draft the plan"), its heading taking focus; its
actions return to the page it was asked from (`HX-Current-URL`). The address, the
history, the list and the header do not move. A choice made on a view's page is
remembered for that view (the preference `selected:/backlog`), so a page load comes back
on it while it exists, even once it has left the list. The `todos` extension marks the
chosen row at once from `data-select` and puts the mark back if no answer comes, marks
the panel `data-waiting` if the answer is still out after 150 ms, which the stylesheet
dims without motion, and sends the selected issue as `Todos-Issue` with every request.
The live panel names it in `data-selected` only when it was selected on the page, so
after a page load nothing is sent, and a list fragment draws its panel on the issue the
header names.

The issue panel's toggle, in the header beside Filter and Display and as the panel's
Close, is a form (`panel-toggle`) posting `state` and `next` to `POST /panel`, as
an action does, since it writes: hidden or shown is one preference for every view. It
swaps `#list` and the answer brings the header and the panel out of band. An issue
selected on the page stays shown while hidden; a page load draws no panel. The toggle
is marked (`tool--on`, the
outline and icon in full) while the panel shows, and named by what it does.

**Fragments.** A list panel is one component (`todayPanel`, `workListPanel`), a single
`section` that the page embeds, with `tabindex="-1"` so it can take focus. A request
with `HX-Request` to `/today`, `/backlog` or `/someday` is answered with that panel
alone, and an error to such a request with the `problem` section alone, with the same
status; every answer carries `Vary: HX-Request, HX-Target`. Keep a panel one `section`: the swap
replaces the form's closest one. Paging past the last page redirects to the last, so a
pick that empties it lands on the page before.

A fragment (`todayFragment`, `workListFragment`, `problemFragment`) is the panel with
`autofocus`, which htmx moves focus to when it is swapped in, then, for a list, the
view header with `hx-swap-oob="true"`, so the chips, the filter menu's marks and the
Display button's mark follow every swap, and then
`<p id="swap-status" hx-swap-oob="innerHTML">` with the bar's name and count ("Backlog,
31 found") or the error's title, which htmx puts into the layout's `role="status"`
region. The page's own panel carries neither, or a load would focus the panel and skip
the menu. So a fragment is the page's panel plus `autofocus` and those elements; no
script focuses the panel or writes the announcement. htmx focuses without `preventScroll`,
and the browser scrolls a panel taller than the window up to its top, which would
push the view header off screen; the `todos` extension notes the scroll before a swap
and, from its `onEvent`, gives the swapped panel a one-time focus listener that puts it
back, in the same task as the focus, so the page does not move. It also notes which
of the header's popovers were open, and the choice that had focus, and opens them again
as soon as the new header is in, before the next paint, each anchored to its button,
with focus back on the choice once the swap settles; this is the
one place our script moves focus after a swap. Each button is focused just before its
popover opens, so Escape returns focus to it, and a reopened popover puts focus on its
button when it closes with focus inside it. Today's fold, opened, is kept open the same
way: the extension notes it by its id before the swap and opens the new one in the same
task, so a pick does not fold it. The same words twice (a priority change
leaves the count alone) may not be read again. A fragment ends with one more element,
an empty `<div id="modal" hx-swap-oob="true">` (`clearModal`), that replaces the
page's modal dock, so a panel swapped in by a confirmed action takes the dialog that
confirmed it away.

**Notices.** A notice is a modal `dialog.notice`: a heading, a message and a
`method="dialog"` form of named buttons (Retry where a retry makes sense, Close). It
is for a request that got no answer at all; an error status is an answer and stays
the `problem` section in place of the panel. It is made two ways from one markup: the
server renders the `notice` component (the design page draws it open and not modal;
the layout renders it once into `<template id="notice-template">`), and the
`todos` extension clones that template, sets the title and message as text and calls
`showModal()`, so
the page behind is inert, focus stays inside, Escape closes it and focus returns. A
server-rendered `dialog[open]` without script is not modal, which is all the platform
gives. Draw it flat: a thin line, the view's background, no shadow or motion, never
the alert colour, buttons that are named, not icons, and
a backdrop from the frame role. Retry resubmits the form, so a retried action must be
safe to send twice; pick and unpick are, because picking a picked issue changes
nothing. Show one at a time, and add a use only for a reason a status message cannot
carry.

**Confirm dialogs.** A confirm is a modal `dialog.confirm` that asks before an action
on one issue: a heading, a message, an optional comment field (labelled, named
`comment`), Cancel and a confirm button named for the action. The server draws it
(`confirm`, from `confirmData`) because only the server knows the issue's title and
route. A control opens one with `hx-get`, `hx-target="#modal"` and `hx-swap="modal"`:
the `todos` extension puts the dialog into the empty `div#modal` dock the layout
carries outside every panel, calls `showModal()` and removes it when it closes, so the
page behind is inert, focus is in the dialog, and Escape, Cancel or a click outside
(`closedby="any"`, which the extension does itself where a browser lacks it) closes it
with focus back on the opener. An answer with no dialog changes nothing, and the extension runs no
script from an answer. The form posts to the caller's action, boosted like a pick form
but with `hx-target` naming the list, which is outside the dialog; the swapped panel
clears the dock. Cancel submits an empty `method="dialog"` form of its own (`form=`),
so it makes no request: htmx cancels every submit of the boosted form, so
`formmethod="dialog"` on it would do nothing. An inert
confirm, drawn for made-up data, has `method="dialog"` and a disabled confirm button,
so it posts nothing. Draw it flat like the notice and written separately, never in the
alert colour. A modal stands out by dimming the page (the backdrop is the frame role at
70%) and a brighter line while it is modal, never a shadow. If the request that loads a dialog gets no answer, the notice says the
server did not answer and nothing was changed, and its Retry repeats the request.
`/design/confirm` answers an inert one, and a button on the design page opens it.

**Vendoring htmx.** The file is vendored unchanged from the pinned npm release; its
version, source, hash and licence are in `internal/web/htmx.go`. To upgrade: download
the tarball into an empty directory, check it against the registry's integrity hash,
copy `dist/htmx.min.js` over the asset, update the two constants, and check each key of
the config is still one the release reads.

## The design page

`/design` shows the tokens (colours, type, spacing, sizes and borders), each drawn
with its own value, then each level in turn, every part drawn by its own component
from made-up data in `internal/web/design.go`, and links to the experiments. It is a
catalogue, so its own layout borrows no part's look: it lies on the canvas, a
background no part uses, which fills the whole page in place of the frame. The
colours sit beside the other tokens, and atoms beside molecules, once each has
`--column-width`; organisms take the whole width, the panels one under another on
their stage at the width they have in the pages. It has plain headings, and each
group of parts sits on a stage, a framed box in the background the parts have in the
pages. Rows, icons, priorities, project colours and swatches stand on the view;
displays and bars on the surface; whole panels on the frame. Its swatches follow the
mode, so switch the system's light or dark setting to see the other. Check a change
to a template or the stylesheet there, in light and in dark. Its organisms include an
open inert confirm and a button that loads one from the server into the modal dock,
so the mechanism can be tried; both write nothing. They also include a full issue
panel and an empty one, side by side at `--panel-width`, unstuck so each shows whole.
The Row group's variations show every property, so every state a row can be in is
drawn; Today's made-up list shows Today's defaults.

## Experiments

An experiment tries a concept before it becomes a part: a colour, a new detail, a
new row. It is an `experiment_<name>.templ` file and a line in `experiments` in
`internal/web/design.go`, served at `/design/experiments/<name>` and listed on the
design page by its title.

- Its file holds a head component, an inline `<style>`, and its content, which
  takes the design page's made-up data; the line gives its name, its title and
  both. Its page alone allows inline styles; it runs no script, so the actions on
  its rows are plain links.
- It may break any rule here: hard-coded colours, light and dark side by side, values
  no role has. The tests read only `site.css`, so they never check it.
- It can draw any part, and an atom with a literal, as `@priority("urgent")`. The
  made-up data lets `@today(d.Picked)` draw the real Today panel, and `d.Rows` holds
  every row's variation. A layout it draws twice, wide and in a phone frame, is a
  component of its own in its file.
- Promote one by moving its part into a file of its level and its rules into
  `site.css`, naming roles and sizes, where the rules and tests apply. Delete it
  once its question is answered.

## Rules

- A rule names roles and sizes, never a primitive and never a colour value.
- A colour value (`#`, `rgb()`, `hsl()`) is written only on a primitive, on `:root`.
- A mode assigns every role, and nothing else.
- Text clears 4.5:1 against every background it sits on, and the focus ring 3:1
  against the view.
- Muted text sits on the view, control or design page's canvas, never on the surface.
  Live's surface is mid-grey in light, and muted text dark enough to read on it would
  be barely lighter than body text.
- The accent means urgent, and is used for nothing else. A page's name, decoration or
  emphasis in the accent would read as urgent too. The alert colour marks a detail's
  text, never a row or a square, so it does not read as the accent.
- The look stays flat: no shadows, gradients or transitions.
- An icon is drawn in `currentColor`, hidden from a screen reader, with its meaning in
  text beside it.
- Class names are BEM: a block, `block__element` and `block--modifier`. Every part is
  its own block, and no part uses another block's elements.
- `site.css` keeps one order, which the test relies on: one `:root` with the
  primitives, the light roles, the sizes and `color-scheme`; then one
  `@media (prefers-color-scheme: dark)` block holding one `:root` that assigns roles
  only; then the rules, in sections by level: base, atoms, molecules, organisms,
  pages.

## Adding to it

**A role:** add the property to `:root`, naming a primitive, and to the dark block,
naming another. Add a primitive first if neither mode's colour exists yet. If text
will sit on it or be drawn in it, add the pairs to the Readable text table in
`theme_test.go`. Add a row to the table above. Give it a swatch on the design page:
an entry in `palette` in `internal/web/design.go` and a `.design__swatch--<role>`
rule. The design page's test fails until both exist.

**A part:** use the parts above before inventing one, and try a new one as an
experiment first. A new part goes in a file of its level as a templ component and
its own BEM block, with its rules in its level's section of `site.css`, naming only
roles and sizes. Check where its muted text sits. Draw it on the design page in each
of its variations, in `page_design.templ`, on a `stage` of the background it
has in the pages, and add a line for it to `design_test.go`. A new variation of a row, such as a new detail, gets a made-up row
in `variations`, titled with what it shows.

**An experiment:** add an `experiment_<name>.templ` file and its line in
`experiments`; the design page lists it and the test checks it is served.

**A size:** add it to `:root` only when a rule reads it, and list it above. Give it a
sample on the design page: an entry in `tokens` in `internal/web/design.go` and a
`.design__sample--<name>` rule that reads it. The design page's test fails until
both exist and the value shown is the stylesheet's.

## Work lists

The standalone work-list examples use `workNav`; application pages use the shell
menu. Both use ordinary links with `aria-current` on the active page.
`workPaging` keeps every other parameter in its links and offers a route to the first
page.

**View header.** Every view has a header above its panel (`viewHeader`, with the id
`view-header`): a bar with the view's name, and Today's day, that lines up with the
menu's header bar, and a tools row that stays even when nothing is filtered, holding
the search box, the chips and Reset on the left and the Filter and Display buttons
on the right, all a control high. The buttons are drawn as the issue actions: a thin line,
a muted icon at their size that turns to the text colour when pointed at, and a row's
height to touch; a chip's remove link is muted the same way. The buttons are inline, so
a menu the design page draws open in the flow goes below both. A choice in a popover
leaves it open, so several can be made in a row.

Today is a view set up in advance (its definition's `NoSearch` and `Bare`): its tools
row has no search box, the browser's own find being enough on a list this short, its
Filter popover offers Person alone, and its Display popover Ordering and Display
properties, without the switches. Doing and Next already split it by status.
The panel keeps the count, the rows and the paging. The search box is a GET form that
carries the other parameters as hidden fields and starts again at page 1.

**Filters.** The Filter button opens a popover of the fields the view offers
(`views.go`); each field opens its submenu, a second popover nested in the first so
opening it keeps the menu open, anchored beside its field and below it where there is
no room. Every value is a link that toggles itself, built by `filters.go` from the
request's parameters with `page` dropped and keys sorted; the values in effect carry
`aria-current`, a check and the thin dashed edge, never colour alone. A chip reads
"Priority is urgent, high" with an x that removes it, or, for a view's default, sets
`all`; Reset drops every filter and the search. The URL keeps one readable parameter
per field, values comma-separated (`?priority=urgent,high&label=review`); a value is
unescaped before it is split, since a form sends a comma escaped, so a label whose
name holds a comma cannot be filtered on. Made-up headers draw their controls disabled
and their values and chips as text, never links.

**The issue panel in a list fragment.** Every list fragment carries the panel out of
band, so a pick, a status or priority change or a filter refreshes it with the list, on
the issue `Todos-Issue` names.

**The issue page.** `GET /issues/7` is the issue whole at an address of its own, the
one to share, where it is read in full: the shell with no view current, and a
`section#issue`. A header bar in the view header's classes comes first, a trail
(Issues, the project, the id and title, the last marked current) and no actions, so
they appear once, in the panel. Under it the main column (`issueMain`, on the view's
background with a thin line) opens on the title at `--text-xl` as the page's `h1`, the
notes read under it as the body, the links under them, then the sub-issues with how
many are closed and the comments under the panel's box headings. Beside it on the
right, `--panel-width` wide and level with its top, is the properties part as a list's
panel draws it (`issueProperties`), actions and all, without the links, the id and
title, Close, the toggle, the Open link or the notes line, sticky as the column
scrolls. At shell widths of 1000px or less the header, the properties and the
column stack in that order. It is all one section, so an action's answer refreshes
it.
Its actions are a third placement of a row's: menus named for the page
(`priority-menu-7-page`), forms targeting `#issue`, and `next` the page's address, which
`returnPath` accepts (an issue page and nothing more under `/issues/`). A request htmx
made answers the section alone, focused and announced, as a list fragment is; the
confirm dialog targets `#issue` when it returns to an issue page. Its parent,
sub-issues and relations link to their pages.

**Display.** The Display button opens a popover of labelled rows, the label muted
on the left and its controls on the right, in sections divided by a thin line:
Grouping and Ordering, the toggles, and Display properties. On Backlog and Someday a
Grouping row comes first: a field button naming the grouping in effect ("No grouping",
Priority, Project, Label, Owed to, Due date, from `grouping.go`) that opens its list as
Ordering's does, each choice a link setting `group` or leaving it out. There is no
Waiting on grouping, as neither view lists a waiting issue. The Ordering row holds an arrow link, up for `asc` and
down for `desc`, that reverses the direction, and a field button naming the field in
effect that opens the list of fields (`display.go`), a popover nested in the Display
popover and drawn as a filter's submenu, below its button. A field links to its own
direction; the field in effect has `aria-current`, a check and the dashed edge. The
arrow's visually hidden name and title say the directions in words ("Soonest first;
show latest first"). A link drops `page`, leaves `dir` out for the field's own
direction and `order` out for priority, the default field, so the plain choice is the
plain address (`?order=due`, `?dir=desc`).

The toggles, Show sub-issues and Show snoozed (on the views with a snoozed default),
are switches: links drawn as a track and knob, the knob's side and the name ("Show
snoozed: off") saying the state. They are `subissues` and `snoozed`, `show` or `hide`,
left out at the view's default. Display properties is a chip per row property in
`display.go`'s table: a shown one has a solid edge, a hidden one a dashed edge and muted
text, and its visually hidden name says which ("Labels, shown"). A chip links to the
properties in effect with its own added or taken out, as `props` in the table's order,
`none` for the empty set, left out at the view's defaults. The defaults are short:
ID, Status, Priority, Due date, Waiting on and Project on every view, and Doing since
on Today as well; the rest is in the issue panel and a chip away. A row draws only the
properties in effect (`newIssueRow` takes them); the details rows have always shown keep
their order and the others follow. The title and the actions always show.

While anything in the popover differs from the view's defaults the button carries a
dot, a shape and not only a colour, and its name says what ("Display, ordered by Due
date, soonest first, sub-issues hidden"), and the popover ends with a Reset link that
drops them all and keeps the filters and search, as the filters' Reset keeps the
display. Filter, chip, Reset, ordering, toggle, property, paging and search links keep
every one of these parameters.
These molecules use text on surface, controls on control, and the existing focus
ring. They wrap on narrow screens and require no script. Same-origin GET forms
are allowed by the page policy; framing remains forbidden, and the only scripts are
the three in Actions above.

The `workListPanel` organism uses the existing issue row. Notes, links and what an
issue blocks are in its issue panel, and on its row while their properties are shown;
Someday offers no mutation or cascade controls. Backlog membership is live,
open, unsnoozed and unpicked. The pages show 30 matches at a time; Today still
shows every pick with Doing and Next grouping. Grouped, Backlog and Someday list every
match at once under their groups and offer no paging, so `page` beside `group` is
refused; groups come in a fixed order per field (priorities urgent to none, names
alphabetically then none, due as Overdue, Today, This week, Later, No due date), a
group with nothing in it is left out, and the ordering in effect holds within each. An
issue with two labels, or owed to two people, is listed under each, a copy whose menus
have ids of their own (`priority-menu-7-2`); the total counts it once. The issue
panel's default is the first row of the first group.

The work-lists experiment tried these controls before adoption. It remains as a
review fixture for this change, alongside `/design` examples drawn with the actual
parts: Backlog, filtered/paged Someday with dependencies, and an empty list.
All examples are made up and read no database. Browser actions and scheduling
are separate future changes.

## Application shell

Today, Backlog, Someday and Issues use the same `shell` organism: the `shellMenu`
molecule on the left and the selected view beside it. The menu lists the views in
`views.go`, in their order, so a new view is one definition and no template edit. The document owns metadata;
the application layout supplies one main landmark outside the menu. A Skip to
issues link is visible on keyboard focus and targets that main region. The light
focus cyan is dark enough to read on the menu surface as well as rows and controls.

The shell owns outer spacing, a stable document scrollbar gutter and a 208px menu,
drawn as Live's browser: a header bar with the name, a "Views" label and dense,
flat rows (see Shell menu above). The menu shows no counts: actions swap only the
list panel, so a count beside a view would go stale until the next full load.
The `today--wide` and `work-list--wide` variants fill its main area. A view's page
puts its header, the issue panel and its list panel in a `view` grid: the header across
it, then the list and, while the panel shows, a second column `--panel-width` wide
holding the panel level with the list's top, sticky so it stays in sight as the list
scrolls and scrolling on its own when taller than the window. The list keeps
`--column-width` at least. At shell widths of 1000px or less a selected issue's panel
takes the width between the header and the list, Close first, and scrolls with the
page; the list's first issue (`issue-panel--auto`) is not drawn there, so the list
stays at the top, and neither is the header's toggle, which would have nothing to
hide. Standalone
panel specimens retain the 720px cap. At container widths of 768px or less, the
same labelled menu wraps above the list, with its section label hidden. There is one document scrollbar, no
hidden menu toggle, client state or script. Base-route menu links switch lists;
filters and paging continue to use their existing GET URLs.

`/design` and the shell experiment show the adopted frame with Today, Backlog,
filtered/paged Someday, empty results, long text and mixed priorities. Specimens
use a plain content container rather than nested main landmarks or repeated skip
target IDs. The workspace experiment's capture, project navigation and detail
pane remain future ideas. Error pages and the catalogue stay standalone.

The shell change builds on `add-backlog-and-someday`. Sync that change's web delta
before syncing or archiving `add-application-shell`; the latter also records the
approved No priority badge behavior in the main contract.
