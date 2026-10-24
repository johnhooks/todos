## Why

Seeing how a block looks in a given state means having data in that state. The priority icon sitting off-centre beside a wrapped title showed up only after a long title was added by hand to a scratch database. Tools like Storybook render JavaScript components, not Go templates. A page that draws every block in every state, with the same templates the pages use, gives one place to check a change to a template or the stylesheet, in light and in dark.

## What Changes

- **A design page at `GET /design`.** It draws the blocks the pages are built from with made-up issues:
  - a Today panel holding an issue of each priority and one with none, a title long enough to wrap, a pick carried over from an earlier day, an issue waiting on someone, a due date, a project and labels, a web link, a file link and notes, with ids of one to three digits;
  - a Today panel with nothing picked;
  - an error panel.
- **Nothing from the database.** The page reads nothing and changes nothing, so it looks the same over any database, an empty one included.
- **Always served.** It is one more page beside Today, following the browser's light or dark setting like the rest. `todos serve` only listens on a loopback address, and the page holds nothing of the owner's.
- **The pages draw shared blocks.** Today's panel and the error panel move into named templates that their own page and the design page both draw, so the design page cannot drift from them. What Today and the error pages show does not change.
- **The design system says to use it.** `docs/design-system.md` says to add a new block, or a new state of one, to the design page, and to check a change there in both modes. `AGENTS.md` and `README.md` mention the page.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web`: a design page that draws every block in its states from made-up issues.

## Impact

- `internal/web`:
  - `design.go`, new: the page's handler and its made-up issues.
  - `templates/design.html`, new.
  - `templates/blocks/today.html` and `templates/blocks/problem.html`, new: the two panels as named templates, parsed with the layout. `today.html` and `error.html` draw them.
  - `layout.html` holds the page's one `<main>`, so a page drawing several panels stays valid HTML.
  - `web.go` parses the blocks and adds the route.
  - `site.css` gains the design page's block, naming roles and sizes only.
- A test of the design page in `internal/web`.
- `docs/design-system.md`, `AGENTS.md`, `README.md` and `docs/roadmap.md`.
- No new dependency, no script, no change to the Content-Security-Policy, and no change to the database.
