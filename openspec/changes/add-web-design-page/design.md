## Context

See proposal.md for why. The current state:

- **Pages:** `internal/web` parses `layout.html` with `icons.html`, and each page is a clone of that set plus its own file, which defines `title` and `content`. `today.html`'s `content` is the whole Today panel, from `<main class="today">` down; `error.html`'s is the problem panel, `<main class="problem">`. A page is rendered whole into a buffer, then written with the policy header.
- **Data:** `today()` lists the picks, reads each one whole, and turns it into an `issueRow` with `newIssueRow`, which formats the details and links as the command line does. `problem` holds an error page's title and message.
- **Tests:** `newSite` serves the pages over a real store with a fixed clock, and `rows` finds each row by its id. The Today tests find the count, the empty message and the rows by class, never by the panel's element.
- **Style:** `docs/design-system.md` sets the rules, and `theme_test.go` holds the stylesheet to them. Text on the frame is not a checked pair: in light it is 3.7:1, below the 4.5:1 the rules ask.

## Goals / Non-Goals

**Goals:**
- The design page draws each panel with the very template its page uses, so a change to a block shows on the design page with nothing else to update.
- Its made-up issues go through the same `newIssueRow` as real picks, so details and links read as they would on Today.

**Non-Goals:**
- Colour swatches and the type scale. `docs/design-system.md` lists them, and the design page shows them in use.
- Controls on the page for changing the made-up data, as Storybook's arguments do.
- Light and dark side by side. The mode comes from the media query alone, and showing both would need a second dark block keyed on a class, which the rules forbid. The page follows the setting, and the Chrome check emulates each mode.
- A link to the design page from Today. There is no navigation yet; `add-web-list` brings more pages.

## Decisions

### The panels become named blocks

`templates/blocks/today.html` defines `today`, the Today panel, and `templates/blocks/problem.html` defines `problem`, the error panel. One file per block, as the stylesheet has one block per BEM name. They are parsed with the layout and the icons, so every page can draw them. `today.html` becomes `{{template "today" .}}` inside its `content`, and `error.html` becomes `{{template "problem" .}}`. The design page draws `today` twice and `problem` once.

- *Alternative: execute each page's `content` into a string and pass it to the design page as `template.HTML`.* Nothing moves, but it marks rendered markup as trusted, a pattern that turns into an injection the day someone passes stored text through it.
- *Alternative: parse `today.html` and `error.html` into the design page's set.* Both define `content` and `title`, so one would replace the other, depending on parse order.

### The layout holds the page's one `<main>`

A page may have one visible `<main>`, and the design page holds three panels. `layout.html` wraps `content` in `<main>`, and each block's root becomes a `<section>` with its block's class: `<section class="today">`, `<section class="problem">`. The stylesheet and the tests key on classes, so neither changes, and Today keeps a main landmark around its panel.

### The made-up issues

`design.go` builds them as `store.IssueDetail` values and passes each through `newIssueRow` with the server's today, so the carried-over pick, picked the day before, always shows its day. Links come from `links.Parse`, so a pull request's URL shows as `acme/repo#12`, as on Today. The page's data is the made-up Today panel, an empty one for the same day, and a `problem` saying nothing is at a made-up path.

The issues are realistic, so the page shows what a list looks like, and between them they cover each state the spec names:

- urgent, with a due date, two lines of notes, a web link and a file link;
- high, with a project and labels;
- medium, with a title long enough to wrap at the page's full width;
- low, carried over from the day before;
- no priority, waiting on a made-up person.

Their ids have one, two and three digits, so the ids' column shows how it handles widths. The names, links and paths are invented, as in the tests.

The handler never touches the service. `New` already holds it for Today, and the design page simply has no call to make.

### What the page adds around the panels

`templates/design.html` sets the title "Design system" and stacks, a gap apart:

1. an intro panel on the surface, in the text colour, naming the page and saying its issues are made up, so nobody mistakes them for their own;
2. the Today panel with the made-up issues;
3. the Today panel with nothing picked;
4. the error panel.

Its block, `design`, gets a few rules in `site.css` naming roles and sizes only. The panels need no labels: their headings, the empty message and the issues' titles say what each shows.

- *Alternative: a label above each panel.* It would sit on the frame, where text in light is 3.7:1.

### Always served

`GET /design` is a route in `New` beside `GET /today`, so it is served wherever the pages are, logged as `GET /design` like any page, and answers another method with 405, as the pages' miss handler already does.

- *Alternative: behind a flag on `todos serve`.* Chosen against when the change was proposed: the server only listens on a loopback address, and the page holds nothing of the owner's.

## Risks / Trade-offs

- [A new block or state never reaches the design page, and the page falls behind] → `docs/design-system.md` says to add each new block and state to the page, and the test pins the states that exist now.
- [The design page has an `<h1>` in each panel and one in the intro] → The panels must be drawn exactly as their pages draw them, headings included. It is a page of specimens, not a document.
- [Moving `<main>` into the layout changes each panel's element from `main` to `section`] → Nothing styles or finds a panel by its element. The Chrome check confirms Today and the error page look as before.
- [A made-up issue could be taken for a real one] → The intro says the issues are made up, and the page lives at its own path, apart from Today.

## Migration Plan

No data or schema change. Deploying is rebuilding and restarting `todos serve`. Rolling back is reverting the commit.

## Tests

Following `docs/testing.md`, in `internal/web`, through `ServeHTTP` as the other page tests are, in a new `design_test.go`:

- **Every state on one page:** `GET /design` answers 200 with HTML. Its first Today panel holds a row with each priority's modifier, a row with no priority, ids of one, two and three digits, a title of more than 120 characters, a carried-over pick's day, a person waited on, a due date, a project, labels, a web link, a file link and notes. A second Today panel holds the empty message, and an error panel follows. It checks only that each state is there; how each is drawn stays with the Today tests. It fails when a made-up issue is dropped or a panel is left out.
- **Nothing from the database:** the page served over a `store.Service` with nothing behind it, so any call panics and fails the test, answers 200 with the same body as over a real store at the same clock.
- **Unchanged:** the Today and Page errors tests prove the panels moved into blocks without changing what their pages show. Light otherwise and Dark preferred hold the design page's rules to roles, as they do every rule.
- **Not tested in Go:** the look. The headless Chrome check adds `/design` in both modes, with the colours outside the mode's roles listed, and confirms Today and the error page look as before.
