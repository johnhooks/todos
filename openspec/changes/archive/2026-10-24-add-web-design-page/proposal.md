## Why

Seeing how a block looks in a given state means having data in that state. The priority icon sitting off-centre beside a wrapped title showed up only after a long title was added by hand to a scratch database. Tools like Storybook render JavaScript components, not Go templates. A page that draws every part in every state, with the same templates the pages use, gives one place to check a change to a template or the stylesheet, in light and in dark, and a place beside it to try out concepts before they become parts.

## What Changes

- **The parts organised by atomic level.** The templates move into `atoms/`, `molecules/`, `organisms/` and `pages/` beside the layout, as in atomic design: the priority icon, a display box and the icons are atoms; a row and a panel's bar are molecules; the Today panel and the error panel are organisms. Each part is its own BEM block, so one drawn on its own keeps its look. What Today and the error pages show does not change.
- **A design page at `GET /design`,** grouped by level, drawing each part with the template its page uses, from made-up issues:
  - Colours: a swatch of each colour role, named, with what it is for;
  - Atoms: each icon, each priority, a display of a date and of a count;
  - Molecules: the bar, and rows on their own, one for each variation: each priority and none, each detail a row can carry, links, notes and a title long enough to wrap, with ids of one to three digits;
  - Organisms: a Today panel of realistic picks, a Today panel with nothing picked, and an error panel;
  - Experiments: a link to each.
- **Experiments at `/design/experiments/<name>`.** One self-contained file each, with its styles inline, for trying a concept before it becomes a part. An experiment may break the design system's rules; its page allows inline styles and still runs no script. The first, Live's colours for status and projects, was promoted to the pages and then deleted.
- **Live's colours on the pages,** promoted from the first experiment:
  - a waiting issue's waiting detail in a blue; an overdue due date in a red, and a new "blocked by" detail, which the command line already shows, in the same red;
  - each project in one of Live's 14 clip colours, as a mark beside its name on a row;
  - each colour a primitive and a role, with a swatch on the design page and text clearing 4.5:1 in both modes. Done's green waits for a page that shows finished issues, since a finished pick leaves Today.
- **A colour for every project.** A new project gets the clip colour the fewest live projects have, like a track in Live, and keeps it; existing projects get colours in the order they were made. The colour is shown with the project in the command line and the API, and is not settable yet.
- **Nothing from the database.** The design page and experiments read nothing and change nothing, so they look the same over any database, an empty one included.
- **Always served.** They are pages beside Today, following the browser's light or dark setting like the rest. `todos serve` only listens on a loopback address, and they hold nothing of the owner's.
- **The design system says to use it.** `docs/design-system.md` describes the levels, says to add a new part, variation or colour role to the design page and to check a change there in both modes, and how to add and promote an experiment. `AGENTS.md` and `README.md` mention the page.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web`: a design page showing the palette and every part by level, in each of its variations, from made-up issues; experiments beside it; the policy an experiment's page is served with; and Today's rows marking waiting, overdue and blocked issues and showing each project's colour.
- `projects`: every project has a colour, assigned when it is created.

## Impact

- `internal/web`:
  - `templates/` reorganised into `layout.html`, `atoms/`, `molecules/`, `organisms/`, `pages/` and `experiments/`; `layout.html` holds the page's one `<main>` and a `head` block for experiments.
  - `design.go`, new: the design page's handler, its palette and made-up issues, and the experiments.
  - `web.go` parses the levels, adds the routes and the experiments' policy.
  - `site.css`: the priority, display and bar classes renamed as blocks of their own, the rules in sections by level, and the design page's block with a swatch rule per colour role, naming roles and sizes only.
- `internal/store`: migration `0003`, a `color` column on projects, filled for existing ones; `Project.Color`, assigned on create.
- `internal/httpapi` and `internal/cli`: a project's `color` in the API's JSON and the command line's, and a Colour line in `todos project show`.
- Tests of the design page and experiments in `internal/web`; the Today tests find the count and priority by their new classes, and cover the new marks; store tests for the colour's assignment and the upgrade.
- `docs/design-system.md`, `AGENTS.md`, `README.md` and `docs/roadmap.md`.
- No new dependency and no script. The database gains one column. The Content-Security-Policy changes only on experiments' pages.
