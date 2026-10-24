## 1. Palette

- [x] 1.1 Rewrite the head of `internal/web/assets/site.css` in the design's layout: one `:root` holding the scale, the primitives, the light roles and `color-scheme: light dark`, then one `@media (prefers-color-scheme: dark)` block whose one `:root` assigns every role. Add `<meta name="color-scheme" content="light dark">` to `layout.html`. Verify Light otherwise, Dark preferred and Both schemes declared in `internal/web/theme_test.go`. Light otherwise fails when a rule writes `#fff`, and Dark preferred when the dark block drops `--color-muted`. The test fails naming the block when it cannot find the `:root` or the dark block
- [x] 1.2 Add Readable text to `theme_test.go`. It resolves each role to its value in each mode and checks text on surface, view and control, and muted text on the view, at 4.5:1, text on the accent at 4.5:1, and focus on the view at 3:1, with rows named Muted text in dark and Focus on a link. Verify it fails when dark muted text is set to Live's `#757575`, and when light focus is set to Live's `#00eeff`

## 2. The look

- [x] 2.1 Style the frame, the panel and the header bar as the design describes, with the page's name as plain text on the bar. Move the date out of the `<h1>` into its own display box beside the count, and leave the count's markup as it is. Verify that What today holds and Nothing picked still pass in `today_test.go`, since they find the count and the empty message by class, and that Stylesheet served still passes in `web_test.go`
- [x] 2.2 Style, with roles and scale properties only:
  - the rows, and the empty message on the view;
  - priority chips, with an urgent one lit in the accent;
  - the carried-over pick's day, as a detail like the others;
  - links, and the muted file path;
  - the notes, as plain text;
  - `:focus-visible` on links and the notes summary;
  - the `problem` page, on the view.

  Verify Light otherwise still passes, so no rule writes a colour value, and that no rule sets muted text on an element whose background is the surface
- [x] 2.3 With every rule restyled, delete each property on `:root` that no rule reads, such as `--font-mono`. Verify that a search for each remaining property finds a rule that reads it
- [x] 2.4 Copy Lucide's `chart-no-axes-column-increasing` and `square-exclamation-point` (1.42.0) into `internal/web/templates/icons.html` as named templates with Lucide's ISC licence in a template comment, and parse it with the layout. Show priority as the design's priority icon, with the name as visually hidden text and in `title`, replacing the priority chip. Verify Priority as an icon in `today_test.go`, and that it fails when the template swaps the two icons, drops the level's modifier or drops the name

## 3. Docs

- [x] 3.1 Write `docs/design-system.md` as the design's "One page on the design system" lays it out, describing patterns rather than naming any project consulted while designing. Add a "Pages" section to `AGENTS.md`, beside "Errors", saying to read it before changing a template or the stylesheet. Verify that its role table and scale match `site.css`
- [x] 3.2 Update `README.md` and `docs/roadmap.md`, and verify they read correctly:
  - In `README.md`, in the paragraph on the Today page in "Serving the API", say that the pages follow the system's light or dark setting.
  - In `docs/roadmap.md`, add `add-web-theme` to the web phase.
  - In the roadmap's "Later", replace "Theming and a considered visual design" with a light and dark switch on the page, and Live's warm and cool tones and high contrast.
- [x] 3.3 Add the priority icon and an Icons section to `docs/design-system.md`: icons are Lucide's, copied into `icons.html`, drawn in `currentColor`, hidden from a screen reader with their meaning in text beside them; add `--icon-size` to its sizes. Verify the doc's roles and sizes still match `site.css`

## 4. Wrap up

- [x] 4.1 Run `make check` and verify it passes. Then check the pages in headless Chrome:
  - Serve a scratch database, with `TODOS_DB` set inline.
  - Pick issues covering:
    - an urgent and a high priority;
    - a carried-over pick;
    - a pick waiting on someone;
    - a web link and a file link;
    - two lines of notes.
  - Drive headless Chrome over `/today` and `/nowhere`, emulating `prefers-color-scheme` light and then dark.
  - Screenshot each with the notes open, and Tab to the link to see the focus ring.
  - Confirm that each mode shows only its own colours, that each priority shows its icon, with the bars above its level faint and an urgent one lit, that the accent shows only on an urgent priority, that nothing renders unstyled, and that a mouse click draws no ring.
