## 1. Parts by level

- [x] 1.1 Organise `internal/web/templates` by level: `layout.html`, holding the page's one `<main>` and an empty `head` block; `atoms/` with `icons.html`, `priority.html` (`priority`) and `display.html` (`display`, `display-date`); `molecules/` with `issue.html` (`issue`, drawing `priority`) and `bar.html` (`bar`, drawing the displays); `organisms/` with `today.html` (`today`, drawing `bar` from `todayData.Bar` and `issue` per row) and `problem.html` (`problem`), each rooted at a `<section>`; and `pages/` with `today.html`, `error.html` and `design.html`. Parse the layout and the three levels into one set in `web.go`, and each page from `pages/`. Verify that the Today tests and Page errors pass, with only the count's and the priority's class names changed in them
- [x] 1.2 Rename the classes so each part is its own block, `issue__priority*` to `priority*`, `today__date` and `today__count` to `display`, `today__header` and `today__heading` to `bar` and `bar__name`, and put `site.css`'s rules in sections by level. Verify Priority as an icon checks the `priority` block, and that Light otherwise and Dark preferred still pass

## 2. The design page

- [x] 2.1 Add `internal/web/design.go` with the made-up issues as `store.IssueDetail` values, links from `links.Parse`, each passed through `newIssueRow` with the server's today; one row per variation, titled with what it shows, and realistic picks for the Today panel; an empty Today for the same day; and a `problem` for a made-up path. Register `GET /design` in `New`
- [x] 2.2 Verify Nothing from the database in `design_test.go`: the page served over a `store.Service` with nothing behind it answers 200 with the same body as over a real store at the same clock. Check that it fails when the handler calls the service
- [x] 2.3 Add the palette: the colour roles with their uses in `design.go`, swatches on the page, and a `.design__swatch--<role>` rule per role. Verify Every colour in `design_test.go`, and that it fails when a role in `:root` has no swatch on the page or no swatch rule
- [x] 2.4 Group `/design` by level, Colours, Atoms (icons, priority, display), Molecules (bar, rows), Organisms (the three panels) and Experiments, each a section panel styled by roles and sizes only. Verify Every state on one page covers the atoms, the bar with and without displays, each row variation and the panels, and that it fails when an atom, a bar or a variation such as owed to is dropped

## 3. Experiments

- [x] 3.1 Find the files in `templates/experiments/` when the package starts, each parsed onto the pages' set with its title; serve them at `GET /design/experiments/{name}` with a policy that adds `'unsafe-inline'` to `style-src` and nothing else; and list them on `/design` by title. Verify Experiments listed and served and No such experiment in `design_test.go`, and that they fail when an experiment is left off the design page or served with the strict policy. Nothing from elsewhere still proves `/today` keeps the strict policy
- [x] 3.2 Add `templates/experiments/live-colours.html`: status colours for waiting, blocked, overdue and done, and Live's clip colours as project marks, in light and dark side by side, its styles inline. Verify it is listed and served by the test above, and check its contrast figures by hand
- [x] 3.3 Once its colours are roles, delete `live-colours.html`. Let `findExperiments` take a file system, so the experiments' test makes its own experiment, and have the design page say when there are none. Verify Experiments listed and served and No experiments yet, each failing when its behaviour breaks
- [x] 3.4 Lay the design page out as a neutral catalogue: a `--color-canvas` role in both modes, with Readable text rows and a swatch; plain section headings; and each group's parts on a stage of the background they sit on in the pages, panels on the frame. Verify Text on the canvas and Muted text on the canvas, Every colour, and that Every state on one page checks each group's stage, failing when the panels' stage is the view's
- [x] 3.5 Let the design page take the whole page, its sections flowing into columns at least the page's width and stacking on a narrow screen. Verify in headless Chrome at 1600 px that the sections sit in two columns, at 900 px in one, and at 400 px that nothing scrolls sideways

## 4. Live's colours applied

- [x] 4.1 Add migration `0003` with `projects.color`, filled in id order for existing projects; `store.ProjectColor` and `ProjectColors()`; `Project.Color` read with the project; and the assignment in `CreateProject`. Verify Next colour, Colours come round again, A deleted project's colour is free and Projects before colours in `internal/store`
- [x] 4.2 Carry `color` in the API's project JSON both ways, the command line's project JSON, and a Colour line in `todos project show`. Verify Colour in output in `internal/cli`, and `TestRecordsSurviveTheirJSON` with `Color` set
- [x] 4.3 Add the primitives and roles, `--color-waiting`, `--color-alert` and a `--color-project-<name>` per clip colour, in both modes, with Readable text rows Waiting on the view and Alert on the view; their entries in `palette`; and the `project-color` atom with a rule per colour. Verify Readable text, Light otherwise, Dark preferred and Every colour, and that Every colour fails when a project colour has no rule
- [x] 4.4 Give a row's details a kind and a project colour: waiting, an overdue due date and a new `blocked by` detail marked, the project drawn with its `project-color`, looked up once per project in `today()`. Verify Blocked, Overdue, Project colour and Waiting on someone in `today_test.go`, each failing when its mark is dropped
- [x] 4.5 Add each project colour to the design page's atoms, and a blocked row and an overdue row to its variations. Verify Every state on one page covers them, and that it fails when one is dropped

## 5. Docs

- [x] 5.1 Update the docs and verify they read correctly:
  - `docs/design-system.md`: the parts by level, each its own block in its level's directory; the design page, grouped the same way; under "Adding to it", a new role gets a swatch, a new part goes in its level and on the design page, and a new variation of a row gets a made-up row; and experiments: how to add one, that the rules do not apply, and how to promote one.
  - `AGENTS.md`: in "Pages", say to check a change on `/design` and to try a concept as an experiment.
  - `README.md`: in the paragraph on the pages, mention `/design` and its experiments.
  - `docs/roadmap.md`: add `add-web-design-page` to the web phase.
  - The new roles in the role table, the `project-color` atom, and a row's marks under the row, in `docs/design-system.md`; the project's colour in `README.md` where projects are described.

## 6. Wrap up

- [x] 6.1 Run `make check` and verify it passes. Then serve a scratch database, with `TODOS_DB` set inline, and drive headless Chrome over `/design`, the experiment, `/today` and `/nowhere` in light and then dark, with a scratch issue that is blocked, one overdue and one in a project. Confirm that `/design` shows every level, role and variation, that the design page and Today show only their mode's colours, that nothing renders unstyled, and that the error page is byte-identical to the screenshots taken before
