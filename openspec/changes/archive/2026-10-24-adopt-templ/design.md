## Context

See proposal.md for why. The relevant code today:

- **Templates:** `internal/web/templates/` holds `layout.html`, the parts by level (`atoms/`, `molecules/`, `organisms/`), `pages/` and `experiments/`, embedded with the stylesheet. `web.go` parses the layout and every part into one set at package start, and clones it per page. `render` executes a page into a buffer and writes it only once it rendered; `fail` renders the error page the same way.
- **Data:** each part takes one value. Atoms take a string or a store value (`priority`, `display`, `display-date`, `project-color`); molecules and organisms take a view struct (`bar`, `issueRow`, `todayData`, `problem`). `todayData.Bar()` builds Today's bar.
- **Icons:** `atoms/icons.html` holds each Lucide icon as a template named `icon-<name>`, with Lucide's licence in a template comment. `priority` chooses between two with `if eq . "urgent"`.
- **Experiments:** `findExperiments` globs `templates/experiments/*.html` at start, parses each onto the parts and reads its `title` block. Each defines `title`, `head` (an inline `<style>`) and `content`, and gets the design page's made-up data. Each defines a sub-template of its own (`dr-app`, `mx-app`, `ws-app`, `tl-app`, and `tl-days` within it), to draw its layout twice.
- **Tests that read sources:** Every state on one page reads `atoms/icons.html` for the icon names; Experiments listed and served builds an experiment from a template string through `findExperiments` and an in-memory file system. Every other page test checks rendered markup through `ServeHTTP`, by substrings on BEM classes.
- **Build:** `make check` runs the `gofmt` check, golangci-lint and the tests; `.air.toml` rebuilds on `go`, `html` and `css`.

## Goals / Non-Goals

**Goals:**
- Byte-for-byte the same pages where a test reads them, and the same look everywhere: the port is checked by the page tests passing unchanged, and by the design page in light and dark.
- Parts that take what they need as typed parameters, take children where they wrap markup, and are found by the compiler.

**Non-Goals:**
- Any new part, page, route or behaviour. Fragments and htmx are `add-web-actions`.
- templ's CSS components and script templates. The stylesheet stays one file under the policy, and scripts stay files.
- Restyling, renaming BEM classes, or changing the stylesheet.

## Decisions

### templ, not `html/template` with helpers

The parts become templ components: Go functions with typed parameters, generated from `.templ` files.

- *Alternative: keep `html/template` and add a `dict` helper.* It answers several arguments, but not slots, choosing a part by value, or the shared namespace, and leaves every mistake to a render.
- *Alternative: gomponents (HTML as Go function calls).* No generation step, but markup written as calls reads far from the HTML it makes, and the experiments are mostly markup and styles.

### One package, levels by file name

The `.templ` files sit in `internal/web` beside the handlers, prefixed by level: `layout.templ`, `atom_*.templ`, `molecule_*.templ`, `organism_*.templ`, `page_*.templ`, `experiment_*.templ`. Sorted by name, a level's files sit together, and two parts with one name fail to compile.

A component is named for its BEM block (`priority`, `display`, `displayDate`, `projectColor`, `bar`, `issue`, `today`, `problem`). A view type that would share the name takes `Data`, as `todayData` does: `bar` becomes `barData` and `problem` becomes `problemData`. Pages are `todayPage`, `errorPage` and `designPage`, in place of the template variables of those names.

- *Alternative: a package per level.* Every part and view type would be exported, molecules would import atoms and organisms molecules, and the view types would need a package of their own.
- *Alternative: one `view` package for every component.* Fewer files beside the handlers, but every component and view type exported for them to call.

### Components and their parameters

- `layout(title string, head templ.Component)`, with the page's content as children. `head` is nil except for an experiment.
- Each atom takes its value, each molecule and organism its view type, as today. `today(d todayData)` draws its bar from `d.Bar()`.
- A part that wraps markup takes children. The design page's stage becomes `stage(background string)`, used for each group in place of the repeated wrapper.
- `render` takes a `templ.Component` and renders it into the buffer; `fail` renders `errorPage`. Both render with the request's context less its cancellation: every generated part checks its context before drawing, and a client gone during a render into a buffer is no failure to log. Writing to a buffer cannot fail, so the error page still cannot.

### Icons in a map

Each icon is a component (`iconSquareExclamationPoint`), and `icons` maps its Lucide name to it. `priority` chooses its icon in Go, urgent or not, rather than in the markup. The design page draws every icon in `icons` in name order, so a new icon cannot be left off it. Lucide's licence sits in a Go comment in `atom_icons.templ`, which never reaches a page.

### Experiments listed in code

An experiment is `{Name, Title string; head templ.Component; page func(designData) templ.Component}`. `experiments` in `design.go` lists them in name order; each is one `experiment_<name>.templ` holding its style component and its page component. A layout an experiment draws twice is a component of its own in that file, as its sub-template was. The design page and the experiment route read the slice as they read the found files.

Adding an experiment is a file and one line in the slice, instead of the file alone.

### Generated code committed, the tool pinned

- `go get -tool github.com/a-h/templ/cmd/templ@v0.3.1070` puts the tool in `go.mod`, and `go tool templ` runs it. The generator and the runtime library are one module version, so generated code always matches the library it calls.
- The generated `_templ.go` files are committed, as templ recommends, so `go build`, `go install` and `go test` work with no step first.
- `make generate` runs `go tool templ generate -path internal/web`; `make build` runs it first.
- `make check` runs `templ fmt -fail`, then `templ generate -check`, which fails naming each generated file that is out of date without rewriting it; it only deletes a generated file whose `.templ` is gone. `git diff --exit-code` after generating, as templ's docs suggest for CI, would fail on any uncommitted edit.
- `templ fmt` runs with prettier turned off. It formats `<style>` blocks with prettier whenever one is on the PATH, so the same check would pass on one machine and rewrite the experiments' CSS on another.
- `.air.toml` watches `templ` in place of `html`, ignores `_templ.go`, and builds through `make build`, which generates.

### Markup the same as before

- **Whitespace.** templ renders a line break between inline content as one space, and none around block elements or between two parts. Inline content that the old templates trimmed with `{{-` stays on one line in the `.templ` source. The page tests match exact markup, such as `<li class="issue__detail issue__detail--waiting">waiting</li>`, so a stray space fails them. Two traps:
  - A part followed by text on the next line gets a space, and on the same line the text is read as part of the call (`@projectColor(c)Launch`, or `@projectColor(c){ name }` as its children). Text after a part goes through `text`, a part that writes a string, as a row's project colour and name do.
  - templ collapses the whitespace in static text, line breaks included. Static text whose breaks show, under `white-space: pre-wrap`, is a string expression; stored notes already are.
- **Escaping.** templ escapes every string it renders, as `html/template` did, which keeps stored text text. A string in `href` is sanitized: an unsafe scheme renders `about:invalid#TemplFailedSanitizationURL` instead of `#ZgotmplZ`, which still covers a row stored before links were checked.
- **Not used in the pages:** `templ.Raw`, `templ.SafeURL`, `templ.SafeCSS`, script templates and CSS components. templ writes a `<style>` element's contents as written, which only experiments use, under the policy that allows inline styles.

## Risks / Trade-offs

- [templ's output differs from the old templates somewhere a test does not read] → The design page draws every part in every variation; check it in light and dark against the current page before and after, as AGENTS.md asks of any template change.
- [An experiment's `<style>` block, full of braces, does not survive templ's parser] → The first task ports one experiment and checks its page before the rest move.
- [Generated code out of date with its `.templ` file] → `make check` fails naming it, and `make dev` and `make build` generate first.
- [A deleted or renamed `.templ` leaves its generated file behind] → `templ generate` removes a generated file whose `.templ` is gone, so `make generate` cleans it up.
- [`go.mod` grows by the templ tool's dependencies] → Tool dependencies are not linked into `todos`; only the runtime library is.
- [Experiments are no longer one dropped-in file] → One line in a slice.
- [A templ upgrade changes every generated file] → The version is pinned; an upgrade regenerates everything in its own commit.

## Migration Plan

No data or API change. Deploying is rebuilding. Rolling back is reverting the commit.

## Tests

Following `docs/testing.md`: no behaviour changes, so no test is added, and the page tests in `internal/web`, through `ServeHTTP`, are what prove the markup did not change. They run unchanged except where they read a source the port removes.

- **Unchanged, and the proof:** Today's subtests (rows, details, links in a new tab, notes, priority icons, markup in a title, nothing picked, a pick gone before it is read), Serving the pages, Page errors, Stylesheet, Light and dark (each page declares both schemes), and the design page's Every state on one page, which covers each part in each variation and each stage's background.
- **Changed:** Every state on one page takes the icon names from `icons` instead of matching `{{define "icon-...` in the source. Experiments listed and served builds its experiment in Go, with a style component and a page that draws a real atom and reads the made-up data, and sets it on the pages as now; `findExperiments` is gone.
- **Each test can still fail:** after the port, break a component in the ways the tests guard (drop `target="_blank"` from a link, drop a detail's modifier, put a line break before a detail's text, give a stage the wrong background) and check the matching test fails.
- **The stale-code check** is a build rule, not a test: edit a `.templ` file without generating, run `make check`, and see it fail naming the file.
