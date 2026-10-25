## 1. Tool and build

- [x] 1.1 Before porting, capture `/today` (with a few picks on a scratch database), `/design`, an error page and each experiment in headless Chrome, light and dark, as the before screenshots for 5.2. Verify a screenshot exists for each page in each mode
- [x] 1.2 Add templ with `go get -tool github.com/a-h/templ/cmd/templ@v0.3.1070` and the runtime library at the same version. Verify `go tool templ version` prints v0.3.1070 and `go.mod` lists it under `tool`
- [x] 1.3 Add `make generate` (`go tool templ generate -path internal/web`), run it before `make build`, add `go tool templ fmt internal/web` to `make fmt`, and add to `make check` `go tool templ fmt -fail internal/web` and `go tool templ generate -check`, with prettier kept off so formatting is the same on every machine. Verify by editing a `.templ` file without generating: `make check` fails naming its `_templ.go`, and passes once regenerated
- [x] 1.4 Point `.air.toml` at `templ` in place of `html`, ignore `_templ\.go$`, and keep building through `make build`. Verify `make dev` rebuilds on a `.templ` edit and does not loop on its generated file

## 2. Parts

- [x] 2.1 Port one experiment first, `day-roll`, with its `<style>` block, as `experiment_day_roll.templ`, with `layout` and the parts it draws. Verify, before porting the rest, that templ parses it and its generated code writes the `<style>` block exactly as the old file holds it, braces and all; headless Chrome checks its page with the others in 5.2
- [x] 2.2 Port the atoms to `atom_*.templ`: `display`, `displayDate`, `projectColor`, `priority`, and each icon as a component in `icons`, with Lucide's licence in a Go comment; `priority` chooses its icon in Go. Verify Priority as an icon in `today_test.go` passes unchanged
- [x] 2.3 Port the molecules (`bar`, `issue`) and organisms (`today`, `problem`), renaming the view types `bar` and `problem` to `barData` and `problemData`, with inline content kept on one line where the old templates trimmed it. Verify the Today subtests and Page errors pass unchanged
- [x] 2.4 Port `layout` with `title`, `head` and children, and the pages `todayPage`, `errorPage` and `designPage`, with the design page's stage as `stage(background)` taking children and the icons drawn from `icons` in name order. Point `render` and `fail` at components and delete `templates/` and the template variables. Verify Serving the pages, Light and dark and Stylesheet pass unchanged
- [x] 2.5 Port the other three experiments, each draw-twice layout as a component in its file. Verify each is linked from `/design` and answers 200 with the experiment policy

## 3. Tests that read sources

- [x] 3.1 Every state on one page: take the icon names from `icons` in place of the template source. Verify it fails when the design page stops drawing the icons
- [x] 3.2 Experiments listed and served: build its experiment in Go, a style component and a page drawing the urgent priority and the count of made-up picks, set on the pages as now; delete `findExperiments`. Verify it fails when the experiment's head is not rendered, and when the page is drawn without the made-up data
- [x] 3.3 Break the components the ways the tests guard: drop `target="_blank"` from a web link, drop a detail's modifier, put a detail's text on its own line after its project's colour, give a stage the wrong background. Verify Links on a row, Waiting on someone, Overdue, Project colour and Every state on one page each fail, then restore

## 4. Docs

- [x] 4.1 Rewrite the template parts of `docs/design-system.md` (parts by level as files by prefix, the naming rule for components and view types, icons and their map, experiments as a file and a line, adding a part or an experiment) and the Pages section of `AGENTS.md`. Verify no doc outside `openspec/` still names `templates/` or `html/template` for the pages
- [x] 4.2 Add `adopt-templ` to the Web phase in `docs/roadmap.md`. Verify the row reads as the others do

## 5. Wrap up

- [x] 5.1 Run `make check`, and confirm `gofmt -l` passes over the generated files, which golangci-lint skips
- [x] 5.2 Capture the same pages as 1.1 in light and dark, and compare: the same look on every page, with no shifted spacing from a stray space
