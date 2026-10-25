## Why

The pages are now built from atoms, molecules and organisms, and `html/template` is starting to fight that. A part takes one argument and is called by a fixed name, so the priority atom picks its icon with an `if`, and markup cannot be passed into a part, so the design page repeats its stage wrapper six times. Every part also shares one namespace, where a later definition with the same name silently replaces an earlier one. `add-web-actions` brings fragments, rows that vary, and later a palette inside a dialog, so the port only gets harder: about a dozen small templates now.

## What Changes

- **The templates become templ components.** Each part is a Go function with typed parameters, checked by `go build`: a wrong field or argument fails the build instead of a render. A part that wraps markup takes children, so the design page's stage is one component. A part chosen by value, such as a priority's icon, is chosen in Go.
- **One package, levels by file name.** The `.templ` files stay in `internal/web`, named by level (`atom_priority.templ`, `molecule_issue.templ`, `organism_today.templ`, `page_today.templ`, `experiment_day_roll.templ`), since a Go package is one directory. Two parts with one name are a compile error.
- **Experiments are listed in code.** Each experiment is a `.templ` file and an entry in one slice in `design.go`, in place of a file found at start.
- **The templ tool is pinned in `go.mod` as a Go tool,** run as `go tool templ`, so the generator and the runtime library are always one version. The generated `_templ.go` files are committed, so `go build` and `go install` need no step first. `make check` fails when a `.templ` file is unformatted or its generated code is out of date; `make dev` regenerates before each build.
- **The pages do not change.** The same routes, status codes, headers and policies, and the same markup: every BEM class, the escaping of stored text, and links refused an unsafe scheme. No inline script and no `templ.Raw`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The pages' behaviour is unchanged, so no spec changes; the change opts out of specs.

## Impact

- `internal/web`: `templates/` is replaced by `.templ` files and their generated code beside `web.go`; `render` and `fail` render a component; `design.go` lists the experiments; `findExperiments` goes.
- Tests: the page tests stay and are the check that the markup did not change. Two change where they read a template's source or build an experiment from a file: Every state on one page finds the icons from the component map, and Experiments listed and served builds its experiment in Go.
- Dependencies: `github.com/a-h/templ` as a module and a tool.
- Build: `Makefile` (`generate`, and `check` runs `templ fmt -fail` and the stale-code check), `.air.toml` (watches `.templ`, ignores `_templ.go`, generates before building).
- Docs: `docs/design-system.md` (parts by level, icons, experiments, adding to it), `AGENTS.md` (Pages), `docs/roadmap.md` (a row for this change).
- No change to the database, the API, MCP, the command line or the stylesheet.
