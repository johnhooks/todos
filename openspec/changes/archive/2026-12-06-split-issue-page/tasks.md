## 1. The two parts

- [x] 1.1 Split `issueBody` into `issueProperties` and `issueMain`, the panel drawing `issueProperties` alone: no notes box, no sub-issue list but its count beside the parent, no comments box, and the notes-and-comments line linking to the issue page. Rewrite Everything about an issue and What does not apply in `TestIssuePanel`, and add the line's wording for notes alone and comments alone; verify they pass.
- [x] 1.2 Draw the issue page as `issueMain` and `issueProperties` side by side in `section#issue`, the properties without the id, title, line or Open link, and give the stylesheet the two-column grid and its one-column reflow. Rewrite Everything on its page in `TestIssuePage` to check each column's parts; verify it and Picked from its page and Done from its page pass.

- [x] 1.3 Give the issue page a header bar in the view header's classes holding a trail (Issues, the project, the id and title) and no actions, which stay the panel's; open the main column on the title at a new `--text-xl` with the notes as its body and the links under them, leaving the page's panel without links. Check the header, the main column's order and the panel in Everything on its page and the design example; verify they pass.

- [x] 1.4 Order each row as priority, id, status, a preview that selects into the side panel, and the title as a plain link to the issue's page, the id in a four-digit tabular column; let a modified or middle click on a preview reach the browser. Update the order check in `TestStatusMenus`, the selecting-link checks in `TestBoostedForms` and `TestSelectingAnIssue`, and the selected-row mark in `TestPanelToggle`; check A new tab from a preview, the alignment and both links by hand in a browser.

## 2. Tests that moved

- [x] 2.1 Move Notes on a row in `TestToday`, and the notes check in `TestWorkLists`, from the panel to the issue page, and point the selecting-link check in `TestBoostedForms` at the panel's parent link, as sub-issues no longer select; verify the web package passes.

## 3. Pages and documentation

- [x] 3.1 Update the design page's panels (the full one shows the line, not notes or comments) and add an issue page example from the made-up issue, both inert; extend `TestIssuePanelDesignExamples`; verify it passes. Check the panel, the page and the page at 360 CSS pixels in a browser, in light and dark.
- [x] 3.2 Update `docs/design-system.md` (the panel's contents, the issue page's two columns and reflow, the shared properties part) and `docs/roadmap.md`, and the `issue-panel` main spec's Purpose, which still speaks of the address and of everything about an issue. Hold no real task data.

## 4. Verification

- [x] 4.1 On a copy of the tree, break each guarded behaviour (notes back in the panel, comments in the panel, the line missing or linking elsewhere, the page without its properties column, the title repeated in the page's side panel) and confirm a test fails.
- [x] 4.2 Run `make check` with Go's test cache on (on a copy with the uncommitted MCP edits reverted if they are still there), `openspec validate split-issue-page --strict` and main-spec validation.
