## Context

See proposal.md for why. The current state:

- **Pages:** `internal/web` parses `layout.html` with `icons.html`, and each page is a clone of that set plus its own file, which defines `title` and `content`. `today.html`'s `content` is the whole Today panel, from `<main class="today">` down, its header, rows and priority icons included; `error.html`'s is the problem panel, `<main class="problem">`. A page is rendered whole into a buffer, then written with the policy header.
- **Classes:** BEM blocks `today`, `issue` and `problem`. The header and its date and count boxes are elements of `today`, and the priority icon is an element of `issue`, so neither can appear outside its block.
- **Policy:** `default-src 'none'; style-src 'self'; ...` on every page, so a page can carry no inline `<style>` or `style` attribute.
- **Data:** `today()` lists the picks, reads each one whole, and turns it into an `issueRow` with `newIssueRow`, which formats the details and links as the command line does. `problem` holds an error page's title and message.
- **Tests:** `newSite` serves the pages over a real store with a fixed clock, and `rows` finds each row by its id. The Today tests find the count and the empty message by class. `theme_test.go` reads the stylesheet's roles from `:root`.
- **Style:** `docs/design-system.md` sets the rules, and `theme_test.go` holds the stylesheet to them. A rule names roles, never primitives. Text on the frame is not a checked pair: in light it is 3.7:1, below the 4.5:1 the rules ask.

## Goals / Non-Goals

**Goals:**
- The parts are organised by atomic level, and the design page shows them by level, each drawn with the very template its page uses.
- Its made-up issues go through the same `newIssueRow` as real picks, so details and links read as they would on Today.
- Every colour role has a swatch, and a test keeps the swatches in step with the stylesheet's roles.
- Concepts can be tried as experiments, one self-contained file each, before they become parts under the rules and tests.

**Non-Goals:**
- Swatches of the primitives. Rules never name a primitive, so a swatch of one would need an exception to that rule. The roles, seen in light and then dark, show every colour in use.
- The type scale and spacing as specimens. `docs/design-system.md` lists them, and every part shows them in use.
- The focus ring and open notes. They show on keyboard focus and on a click; showing them still would need a script or a template switch that only the design page uses.
- Controls on the page for changing the made-up data, as Storybook's arguments do.
- Light and dark side by side for the parts. The mode comes from the media query alone, and showing both would need a second dark block keyed on a class, which the rules forbid. An experiment, outside the rules, may.
- Setting a project's colour by hand. It is assigned on create and shown; a flag and a field to change it can come when someone wants to recolour one.
- Done's green. A finished pick leaves Today, so nothing on the pages shows a finished issue yet; the colour waits for the page that does, by the rule that a colour comes in with its first use.
- A link to the design page from Today. There is no navigation yet; `add-web-list` brings more pages.

## Decisions

### Templates by atomic level

The templates follow atomic design: tokens, atoms, molecules, organisms, pages.

```
templates/
  layout.html      the document every page fills: head, stylesheet, the page's one <main>
  atoms/           the smallest parts: icons.html, priority.html, display.html
  molecules/       parts built from atoms: issue.html (a row), bar.html (a panel's header)
  organisms/       sections of a page: today.html (the Today panel), problem.html (the error panel)
  pages/           one per route: today.html, error.html, design.html
  experiments/     concepts tried out, outside the rules
```

- **Tokens** are the colours and sizes on `:root`, the level below atoms.
- **Atoms:** `icon-*`, the Lucide icons; `priority`, a priority's icon square, taking the priority; `display`, a value in a box, and `display-date`, a date in a box.
- **Molecules:** `issue`, one row, taking an `issueRow` and drawing `priority`; `bar`, a panel's header, taking a name, an optional day and an optional count, drawing `display-date` and `display`. A row is also the smallest part the pages will swap once they act on an issue, so a molecule is the floor for a fragment.
- **Organisms:** `today`, the bar and then the rows or the empty message; `problem`, the error panel.
- **Pages** set `title` and `content`, drawing organisms.

The layout, atoms, molecules and organisms are parsed once into one set, so every page and experiment can draw any part, and each page is a clone of that set plus its file. Names stay unique across levels, so a template is drawn by its name alone.

`todayData` gains a `Bar` method that returns the bar's data, its name, day and `N picked`, so `today` draws `{{template "bar" .Bar}}` and the count is worked out where the rows are.

- *Alternative: execute each page's `content` into a string and pass it to the design page as `template.HTML`.* Nothing moves, but it marks rendered markup as trusted, a pattern that turns into an injection the day someone passes stored text through it. It also could not show a single row or icon.
- *Alternative: one flat `blocks/` directory.* It works for four parts, but says nothing about what a part may contain, and the design page would have no order to show them in.

### Every part is its own BEM block

A part drawn on its own cannot be an element of another block, so:

| Was | Becomes |
|---|---|
| `issue__priority`, `issue__priority--<level>`, `issue__priority-name` | `priority`, `priority--<level>`, `priority__name` |
| `today__date`, `today__count` | `display` |
| `today__header`, `today__heading` | `bar`, `bar__name` |

The declarations do not change, so the pages look exactly as before. `site.css` keeps its one order, with the rules in sections by level: base, atoms, molecules, organisms, pages.

### The layout holds the page's one `<main>`

A page may have one visible `<main>`, and the design page holds several panels. `layout.html` wraps `content` in `<main>`, and each organism's root is a `<section>` with its block's class. Nothing styles or finds a panel by its element, and Today keeps a main landmark around its panel. The layout also gains an empty `head` block, which only experiments fill.

### The made-up issues

`design.go` builds them as `store.IssueDetail` values and passes each through `newIssueRow` with the server's today, so a pick carried over from the day before always shows its day. Links come from `links.Parse`, so a pull request's URL shows as `acme/repo#12`, as on Today. The names, links and paths are invented, as in the tests. There are two sets:

- **One row per variation,** for the rows, each titled with what it shows ("Owed to someone", "Picked on an earlier day"). The wrapping title has a priority, so it also shows the icon and the id level with its first line. Their ids have one, two and three digits.
- **Realistic picks,** for the Today panel: an urgent issue in a project, with a due date, notes and two links; a high one in a project with labels; a medium one whose title wraps, blocked by another; a low one overdue and carried over; and one with no priority, waiting on someone. Their projects take made-up colours, as the store would have assigned them.

The handler never touches the service. `New` already holds it for Today, and the design page simply has no call to make.

### The palette

`design.go` lists the colour roles with what each is for, in the stylesheet's order, and the page draws a swatch of each: a box filled by its role, with a line frame so a swatch the colour of the view still shows, the role's name, and its use. Each swatch's fill is a rule naming its role, `.design__swatch--frame { background: var(--color-frame); }`, so the swatches follow the mode like everything else.

The list repeats the roles that `site.css` defines, so a test reads the roles from the stylesheet, as `theme_test.go` does, and fails when one has no swatch on the page or no swatch rule.

- *Alternative: read the roles from the stylesheet when the page is served.* Nothing to keep in step, but the server would parse CSS to draw a page, for a list that changes when a role is added.

### The design page, by level, as a neutral catalogue

`pages/design.html` sets the title "Design system". The page is a catalogue, so its own layout borrows no part's look: it lies on a canvas of its own, `--color-canvas`, a background no part uses (`--grey-223` in light, `--grey-17` in dark), with the page's name, a line saying the issues are made up, and a section per level: Colours, Atoms, Molecules, Organisms and Experiments. Each section is a plain heading with a line under it. Within a level, a muted label names each group (Icons, Priority, Display and Project colour; Bar and Row), and the group's parts sit on a stage: a framed box in the background they sit on in the pages.

| Stage | Background | Holds |
|---|---|---|
| `design__stage--view` | the list's, `--color-view` | swatches, icons, priorities, project colours, rows |
| `design__stage--surface` | a panel's, `--color-surface` | displays, each bar |
| `design__stage--frame` | the frame, `--color-frame` | whole panels |

The catalogue takes the whole page: its sections flow into as many columns as fit, each at least the page's width so a panel keeps its own, and stack into one on a narrow screen. That is the start of the layouts a later change brings to the app, columns that come and go with the width rather than at fixed breakpoints. So a part is never drawn on a background it would not have, and the error panel, whose own background is the list's, stands clear of the frame around it. Text on the canvas, the headings, labels and the intro, clears 4.5:1 in both modes, and the canvas gets Readable text rows and a swatch like any role. The `design` block's rules name roles and sizes only.

- *Alternative: each level as a panel, a heading bar on the surface over a body on the view.* The first version did this. It made the catalogue look like the parts it shows, and the error panel vanished into a body the colour of its own background.
- *Alternative: the catalogue straight on the frame.* No new role, but text on the frame in light is 3.7:1.

### Experiments

An experiment is one file in `templates/experiments/`, parsed onto the same set as the pages, so it gets the layout, the stylesheet's roles and every part, and can draw an atom with a literal, as `{{template "priority" "urgent"}}`. It sets `title`, `content` and, for its own styles, `head`, which holds an inline `<style>`. It takes no data. It may break any rule: hard-coded colours, light and dark side by side, values no role has. The palette tests read only `site.css`, so they never see it. Promoting an experiment means moving its part into its level's directory and its rules into `site.css`, where the rules and tests apply.

Experiments are found when the package starts, by the files in the directory, and served at `GET /design/experiments/{name}`, the file's name without `.html`. Each is listed on the design page by its title. An unknown name answers the pages' 404.

The policy blocks inline styles, so an experiment's page is written with a policy that adds `'unsafe-inline'` to `style-src` and changes nothing else: still no script, nothing from another address, no framing. Only experiments get it; every other page keeps the strict policy. Inline styles are a risk where stored text could reach a page, and an experiment shows no stored text.

- *Alternative: a stylesheet file per experiment under `/assets/`.* No policy change, but an experiment would be two files, and the point is a concept in one place.
- *Alternative: the looser policy on every page.* It would make inline styles possible where stored text is shown.

### The first experiment: Live's colours

`templates/experiments/live-colours.html` tries the colours chosen to explore after the palette was found thin, in light and dark side by side, with their values written in:

- **Status:** waiting in a blue, blocked and an overdue due date in a red, done in a green, each tuned to clear 4.5:1 on the view in its mode.
- **Projects:** Live's clip colours, one per project, as a mark beside the project's name on a row.
The status and project colours were liked as applied there, and this change promotes them; see below. Once they were roles, the experiment was deleted: the design page shows them in use, and an answered experiment is only something to keep in step. The experiments directory is then empty, so the design page says there are none, and the experiments' test makes its own experiment.

- *Turned down: a meter in Today's bar.* The experiment tried two, progress through the day as issues are closed, and how full the day is, rising through Live's meter colours; neither was wanted, and both were taken out.

### Live's colours, applied

**Palette.** Each colour is a primitive named by hue and weight, and a role named for what it means:

| Role | For | Light | Dark |
|---|---|---|---|
| `--color-waiting` | a waiting issue's waiting detail | `--blue-800` `#1f4f9a`, 4.65:1 on the view | `--blue-300` `#7fb2ee`, 4.84:1 |
| `--color-alert` | an overdue due date, and what blocks an issue | `--red-800` `#9e1f12`, 4.62:1 | `--red-300` `#ff8a7a`, 4.67:1 |
| `--color-project-<name>` | a project's mark, one per clip colour | the same primitive in both modes | |

The clip colours are `--rose-300` `#ff94a6`, `--orange-400` `#ffa529`, `--ochre-500` `#cc9927`, `--yellow-200` `#f7f47c`, `--lime-400` `#bffb00`, `--green-400` `#1aff2f`, `--mint-400` `#25ffa8`, `--aqua-300` `#5cffe8`, `--sky-300` `#8bc5ff`, `--blue-500` `#5480e4`, `--lavender-300` `#92a7ff`, `--violet-400` `#d86ce4`, `--magenta-500` `#e553a0`, and white, `--grey-255`. Live keeps a clip's colour in both themes, so each project role names the same primitive in light and dark, which the dark block still assigns, as it assigns every role. Waiting and alert get Readable text rows; a project's mark is not text, and is framed by a line so the paler colours still show on the view. Red is not the accent: the accent stays the one lit square of an urgent priority, and red text marks a detail, not the row.

**Project colours in the store.** Migration `0003` adds `projects.color`, not null, and gives existing projects colours in the order of their ids, coming round after the fourteenth. `store.ProjectColor` names the fourteen, and `ProjectColors()` lists them in order. `CreateProject` counts the live projects per colour inside its transaction and takes the colour with the fewest, the earliest on a tie. It is part of `projectRow`, so the project's history records it when the project is created, as the history records every column; no patch field reaches it, so nothing changes it after. `Project.Color` is read with the project, mapped to `color` in the API's project JSON both ways, so the remote command line keeps it, and in the command line's project JSON, and printed as `Colour:` by `todos project show`.

- *Alternative: the colour picked from the name.* No column, but a rename changes it and two projects can share one, which the choice of stored colours ruled out.
- *Alternative: the colour on `store.Issue`, read by the issue join.* One query fewer for Today, but every issue's JSON, in the API and over MCP, would then have to carry it, as the API carries every field of a record.

**On a row.** `today()` reads each pick's project once, with `GetProject`, and gives `newIssueRow` its colour; a project purged since the list gives no colour. A row's details become `detail` values: the text, a kind, `waiting` or `alert`, drawn as the modifier `issue__detail--<kind>`, and for the project, its colour, drawn by the `project-color` atom before the name. `blocked by` joins the details, after labels, as the command line orders them. A due date before today is an alert.

### Always served

`GET /design` and its experiments are routes in `New` beside `GET /today`, so they are served wherever the pages are, logged by their route like any page, and answer another method with 405, as the pages' miss handler already does.

- *Alternative: behind a flag on `todos serve`.* Chosen against when the change was proposed: the server only listens on a loopback address, and the page holds nothing of the owner's.

## Risks / Trade-offs

- [A new part or variation never reaches the design page, and the page falls behind] → `docs/design-system.md` says to add each new part and variation to the page, and the test pins those that exist now. A new role fails the test until it has a swatch.
- [Inline styles on experiments] → Only experiments get the looser policy, an experiment shows no stored text, and scripts stay blocked.
- [An experiment outlives its question] → It is a single file, listed on the design page, and deleting it removes its route.
- [The design page has an `<h1>` in each panel and bar, and one in the intro] → The parts must be drawn exactly as their pages draw them, headings included. It is a page of specimens, not a document.
- [Renaming classes and moving templates could change a page] → The declarations are unchanged, and the Chrome check compares Today and the error page with screenshots taken before.
- [A made-up issue could be taken for a real one] → The intro says the issues are made up, and the page lives at its own path, apart from Today.

## Migration Plan

No data or schema change. Deploying is rebuilding and restarting `todos serve`. Rolling back is reverting the commit.

## Tests

Following `docs/testing.md`, in `internal/web`, through `ServeHTTP` as the other page tests are, in a new `design_test.go`:

- **Every colour:** for each role `theme_test.go`'s reading of `:root` finds, the page holds its swatch and the stylesheet a rule filling the swatch with that role. It fails when a role is added without a swatch.
- **Every state on one page:** `GET /design` answers 200 with HTML. Atoms holds each icon, each priority and a display of a date and of a count. Molecules holds a bar with a name alone and one with displays, and rows with each priority's modifier, a row with no priority, ids of one, two and three digits, a title of more than 120 characters, each detail (waiting, waiting on, owed to, due, picked, project, labels), a web link, a file link and notes. Organisms holds a Today panel with rows, one with the empty message and an error panel. It checks only that each part and variation is there; how each is drawn stays with the Today tests. It fails when a variation is dropped or a panel is left out.
- **Nothing from the database:** the page served over a `store.Service` with nothing behind it, so any call panics and fails the test, answers 200 with the same body as over a real store at the same clock.
- **Experiments listed and served:** the pages built with an experiment the test makes in a `fstest.MapFS`, through `findExperiments`, which takes the file system so the tree needs none: the design page links it by title, and it answers 200 with the experiments' policy, its inline style and an atom drawn with a literal. It fails when an experiment is left off the design page, served with the strict policy, or loses its `head`. **No experiments yet:** with none, the design page says so. **No such experiment** answers the pages' 404.
- **Changed:** the Today tests find the count as a `display` and the priority as `priority`; Priority as an icon checks the `priority` block. Nothing from elsewhere still proves `/today` keeps the strict policy. Waiting on someone checks the waiting mark.
- **Today's new marks** (`today_test.go`): Blocked, Overdue and Project colour, each through a real store, the blocker by a relation and the project made by `CreateProject`.
- **Every colour** also checks that each `store.ProjectColor` has a `project-color` rule filling it with its role, and Every state on one page that the atoms hold each project colour and the rows a blocked and an overdue one.
- **Readable text:** Waiting on the view and Alert on the view, at 4.5:1 in each mode.
- **Project colour** (`internal/store`): Next colour, Colours come round again and A deleted project's colour is free through `CreateProject`; Projects before colours by opening a database made with the first two migrations and holding two projects, then the rest.
- **Colour in output:** the command line's project show test reads the Colour line and the JSON's `color`, and `TestRecordsSurviveTheirJSON` gains `Color`, so the API's JSON keeps it both ways.
- **Unchanged:** Page errors, and Light otherwise and Dark preferred, which hold every rule, the design page's included, to roles.
- **Not tested in Go:** the look, and the experiment's content. The headless Chrome check adds `/design` and the experiment in both modes, and confirms Today and the error page look exactly as before.
