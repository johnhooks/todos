## 1. Prototype the frame

- [x] 1.1 Create a focused application-shell experiment using the workspace experiment as reference and existing made-up list data. Verify Desktop shell, Stable list geometry and Narrow shell in light/dark at 360px, around the reflow breakpoint, 1280px and a wide desktop size before adopting the parts; include short, empty and scrolling lists, mixed priorities and long text. Keep capture, detail panes and unavailable destinations out of the experiment being adopted.

## 2. Compose the application pages

- [x] 2.1 Separate document layout from application-shell and standalone body composition; add the labelled menu, current destination and skip link with one main landmark. Extend `TestWorkLists` only for missing Navigate from a filtered list and Skip repeated navigation assertions, including filtered URLs, base-route links and the valid unique skip target. Reuse its history check and `TestPageErrors`/`TestServingThePages` for Standalone utility pages, errors, redirect and policy.
- [x] 2.2 Adopt the shell around Today, Backlog and Someday; make the main list fill the shell's content area using explicit component variants where needed, while keeping standalone panel examples intact. Verify Existing lists inside the shell using `TestToday`, `TestWorkLists`, `TestWorkListInputs`, `TestWorkListPaging`, `TestWorkListOptions` and `TestWorkListChangedAfterList`; do not duplicate their membership or transition tests in another layer.
- [x] 2.3 Promote responsive shell styles using design tokens, stable scrollbar space, normal document scrolling and narrow labelled navigation. Browser-verify Stable list geometry and Narrow shell with matching main boundaries across all three routes, long text, visible keyboard focus and usable GET filters/paging. Reuse `TestReadableText`; add a contrast pair only for a newly introduced foreground/background relationship.

- [x] 2.4 Restyle the menu as Live's browser (see design decision 4): a header bar that lines up with the view's bar, a section label and compact flat rows, using existing roles and sizes only and no new queries. Browser-verify Desktop shell and Narrow shell in light and dark, and that `TestWorkLists` and the design surface tests still pass.

## 3. Catalogue and document

- [x] 3.1 Add actual shell specimens to `/design` for menu states, populated/filtered/paged/empty lists and long text, without nested main landmarks or duplicate skip targets. Extend `TestWorkListDesign` or the existing design surface tests for Review the shell with no database access. Reuse `TestToday/Priority as an icon` and the design priority examples to verify the already approved dash and neutral badges remain intact; reconcile the delta's Priority icons wording when syncing specs.
- [x] 3.2 Update README, docs/design-system.md and docs/roadmap.md for the shell, its responsive behavior and its placement before browser actions. Verify the documents match the delta, distinguish the workspace mockup's future features from implemented controls, and document syncing the `add-backlog-and-someday` web delta before this change is archived.

## 4. Verify the integrated shell

- [x] 4.1 For each added or materially changed regression, break its guarded behavior in a temporary copy and confirm the targeted test fails; fix or remove ineffective assertions. Record the evidence under tmp/ and verify no mutation experiments or personal task data enter tracked fixtures.
- [x] 4.2 Run `make check` with Go's test cache enabled, strict change validation and main-spec validation. Browser-check Today, Backlog, Someday, `/design` and the shell experiment in both themes at desktop/narrow widths, covering keyboard skip/navigation, scroll/no-scroll geometry, filters, pagination, empty states, long text and badge contrast; verify no new mutations or unavailable controls are exposed.
