## 1. Palette

- [ ] 1.1 Rewrite the head of `internal/web/assets/site.css` in the design's layout: one `:root` holding the scale, the primitives, the light roles and `color-scheme: light dark`, then one `@media (prefers-color-scheme: dark)` block whose one `:root` assigns every role. Add `<meta name="color-scheme" content="light dark">` to `layout.html`. Verify Light otherwise, Dark preferred and Both schemes declared in `internal/web/theme_test.go`. Light otherwise fails when a rule writes `#fff`, and Dark preferred when the dark block drops `--color-muted`. The test fails naming the block when it cannot find the `:root` or the dark block
- [ ] 1.2 Add Readable text to `theme_test.go`. It resolves each role to its value in each mode and checks text and muted text on surface, view, control and field at 4.5:1, text on the accent at 4.5:1, and focus on the view at 3:1, with rows named Muted text in dark and Focus on a link. Verify it fails when dark muted text is set to Live's `#757575`, and when light focus is set to Live's `#00eeff`

## 2. The look

- [ ] 2.1 Style the frame, the panel and the header bar as the design describes. Move the date out of the `<h1>` into its own display box beside the count, and leave the count's markup as it is. Verify that What today holds and Nothing picked still pass in `today_test.go`, since they find the count and the empty message by class, and that Stylesheet served still passes in `web_test.go`
- [ ] 2.2 Style, with roles and scale properties only:
  - the rows;
  - priority chips, with an urgent one lit in the accent;
  - the carried-over row, on the surface;
  - links, and the muted file path;
  - the notes field;
  - `:focus-visible` on links and the notes summary;
  - the `problem` page.

  Verify Light otherwise still passes, so no rule writes a colour value
- [ ] 2.3 With every rule restyled, delete each property on `:root` that no rule reads, such as `--font-mono`. Verify that a search for each remaining property finds a rule that reads it

## 3. Docs

- [ ] 3.1 Write `docs/design-system.md` as the design's "One page on the design system" lays it out, describing patterns rather than naming any project consulted while designing. Add a "Pages" section to `AGENTS.md`, beside "Errors", saying to read it before changing a template or the stylesheet. Verify that its role table and scale match `site.css`
- [ ] 3.2 Update `README.md` and `docs/roadmap.md`, and verify they read correctly:
  - In `README.md`, in the paragraph on the Today page in "Serving the API", say that the pages follow the system's light or dark setting.
  - In `docs/roadmap.md`, add `add-web-theme` to the web phase.
  - In the roadmap's "Later", replace "Theming and a considered visual design" with a light and dark switch on the page, and Live's warm and cool tones and high contrast.

## 4. Wrap up

- [ ] 4.1 Run `make check` and verify it passes. Then check the pages in headless Chrome:
  - Serve a scratch database, with `TODOS_DB` set inline.
  - Pick issues covering:
    - an urgent and a high priority;
    - a carried-over pick;
    - a pick waiting on someone;
    - a web link and a file link;
    - two lines of notes.
  - Drive headless Chrome over `/today` and `/nowhere`, emulating `prefers-color-scheme` light and then dark.
  - Screenshot each with the notes open, and Tab to the link to see the focus ring.
  - Confirm that each mode shows only its own colours, that nothing renders unstyled, and that a mouse click draws no ring.
