## Context

See proposal.md for why. The current state, from `add-web-today`:

- **Stylesheet:** `internal/web/assets/site.css`, one file served at `/assets/site.css`. Every literal value is a custom property on `:root` (`--color-bg`, `--color-surface`, `--color-text`, `--color-muted`, `--color-line`, `--color-accent`, two fonts, three text sizes, four spaces, a row height, a radius, a line width and a page width), and the rules use only those. One light palette.
- **Markup:** BEM blocks `today`, `issue` and `problem`. The heading holds the date in a `<time>`. Tests find rows and the count by their classes, including `<p class="today__count">1 picked</p>`.
- **Policy:** `default-src 'none'; style-src 'self'`, so the pages load no font and run no script.
- **Live's themes:** Live 12 ships each theme in light and dark, in neutral, warm and cool tones, at medium or high contrast, and can follow the system's light or dark setting. A theme is a set of about 290 named colours. The ones this change draws on, from Default Light Neutral Medium and Default Dark Neutral Medium:

| Live colour | What Live uses it for | Light | Dark |
|---|---|---|---|
| SurfaceArea | the frame behind the views | `#6e6e6e` | `#242424` |
| SurfaceBackground | view and dialog bodies | `#a5a5a5` | `#363636` |
| DetailViewBackground | the detail view | `#c6c6c6` | `#3e3e3e` |
| ControlBackground | buttons and fields | `#cfcfcf` | `#1e1e1e` |
| ControlTextBack | text fields | `#dfdfdf` | `#242424` |
| ControlContrastFrame | a control's one-pixel border | `#4f4f4f` | `#111111` |
| ControlForeground | text | `#121212` | `#b5b5b5` |
| TextDisabled | disabled and secondary text | `#6e6e6e` | `#757575` |
| ChosenDefault | a control that is on | `#ffb901` | `#ffad56` |
| ControlOnForeground | text on a control that is on | `#121212` | `#070707` |
| RangeDefault | ranges and sends | `#00eeff` | `#03c3d5` |

## Goals / Non-Goals

**Goals:**
- A palette and scale small enough to hold in one's head, which every later page uses unchanged.
- Dark mode as a reassignment of roles, so a new rule is themed by using roles and nothing else.
- Rules that a test enforces, so a page cannot drift from them unnoticed.

**Non-Goals:**
- A switch on the page between light and dark, Live's warm and cool tones, and its high-contrast themes. The browser's or the system's setting is the switch for now. A later change could map `prefers-contrast: more` to Live's High themes.
- Live's typeface. Ableton Sans is not ours to ship, and the policy loads no font.
- Icons, controls that act, and states such as hover and selection; the page is read-only until `add-web-actions`.
- Keeping long titles from crowding the details; it stays under "Later".

## Decisions

### The mode follows the browser, in CSS alone

The light roles sit on `:root`, and `@media (prefers-color-scheme: dark) { :root { ... } }` reassigns them. `:root` sets `color-scheme: light dark`, and `layout.html` adds `<meta name="color-scheme" content="light dark">`, so the browser paints the page's first frame, its scrollbars and its own controls in the same mode before the stylesheet arrives.

- *Alternative: a switch remembered in a cookie, rendered as `data-theme` by the server.* A route, a cookie and a choice to keep, for something the system already decides. Turned down when the change was proposed. The palette's shape leaves room for it, since a `[data-theme="dark"]` block would reassign the same roles.

### A palette in two tiers

**Primitives** are the only place a colour value is written, and nothing but roles refers to them:

- greys named by their channel value, `--grey-165` for `#a5a5a5`, so they sort from black to white and never collide;
- other hues by name and weight: `--amber-400` (`#ffb901`), `--amber-300` (`#ffad56`), `--cyan-700` (`#006d7a`), `--cyan-400` (`#03c3d5`).

**Roles** say what a colour is for. Every rule names roles, never primitives, so a mode is a list of role assignments:

| Role | For | Light | Dark |
|---|---|---|---|
| `--color-frame` | behind the panels | `--grey-110` | `--grey-36` |
| `--color-surface` | panels, the header bar, a recessed row | `--grey-165` | `--grey-54` |
| `--color-view` | the list, where things are read | `--grey-198` | `--grey-62` |
| `--color-control` | chips and display boxes | `--grey-207` | `--grey-30` |
| `--color-field` | text fields, such as notes | `--grey-223` | `--grey-36` |
| `--color-line` | one-pixel borders and separators | `--grey-79` | `--grey-17` |
| `--color-text` | text | `--grey-18` | `--grey-216` |
| `--color-muted` | secondary text | `--grey-58` | `--grey-170` |
| `--color-accent` | the one thing that is on | `--amber-400` | `--amber-300` |
| `--color-on-accent` | text on the accent | `--grey-18` | `--grey-7` |
| `--color-focus` | the keyboard focus ring | `--cyan-700` | `--cyan-400` |

These are Live's values, with three departures, each made for contrast:

- **Muted text:** Live's TextDisabled reaches only 2.1:1 to 3.8:1 on its own surfaces. `--grey-58` (`#3a3a3a`) and `--grey-170` (`#aaaaaa`) clear 4.5:1 on every surface. The worst pairs are 4.6:1, light muted on the surface and dark muted on the view.
- **Dark text:** lifted from Live's Medium `#b5b5b5` to its High `#d8d8d8`. Muted text then still reads as a step below it.
- **Focus:** Live's cyan is 1.3:1 on the light view, so light mode uses a dark teal, `#006d7a`, at 3.5:1. Dark mode keeps Live's `#03c3d5`, at 5.0:1.

The accent means "on" and nothing else. On this page that is an urgent priority.

- *Alternative: one tier, with a dark block writing values.* Each colour would be written twice and could drift. A role reassigned to a primitive also says which Live colour it follows.
- *Alternative: Live's own names (`SurfaceArea`, `ChosenDefault`).* They are precise but read as jargon to anyone who has not used Live, and the role names say what each colour is for on this page.

### The scale

The scale is set in pixels, as Live's interface is drawn, and browser zoom still scales it:

- `--font`, the system sans. Numerals are tabular wherever a number sits: ids, the date, the count.
- `--text-sm` 11 px for details, chips, displays and notes; `--text-md` 12 px for titles; `--text-lg` 14 px for the heading; `--leading` 1.35.
- `--space-1` to `--space-4`, 4 to 16 px in steps of 4.
- `--control-height` 20 px, for chips and display boxes, and `--row-height` 28 px, the least a row takes.
- `--radius-control` 2 px and `--radius-panel` 4 px.
- `--line` 1 px, `--focus-width` 2 px and `--page-width` 720 px.

There is no monospace font: Live has one typeface, and tabular numerals line up the numbers.

### The look

- **Frame and panel.** The body is `--color-frame`. `main` is a panel on `--color-surface`, with `--radius-panel` corners, inset by `--space-2`, the gap Live leaves between its views.
- **Header bar.** On the surface. It holds the heading, then two display boxes: the date and the count. Each box is `--color-control` with a `--color-line` frame, `--control-height` tall and set in tabular numerals, like Live's tempo and position fields. The date moves out of the `<h1>` into its own `<time class="today__date">` beside it. The count keeps its markup.
- **List.** On `--color-view`, with rows at least `--row-height` tall and separated by a `--color-line` rule. The id is muted. The title is `--text-md`. Details and links are muted at `--text-sm`.
- **Priority chip.** Chips are `--color-control` with a `--color-line` frame and muted text. An urgent chip is lit: `--color-accent` fill and `--color-on-accent` text, as a Live button looks when it is on.
- **Carried over.** The row sits on `--color-surface`, a step recessed from the view. The text still says since when.
- **Links.** In the text colour, underlined. A file path is muted, since it links nowhere.
- **Notes.** The summary is a small muted label. The body is a `--color-field` box with a `--color-line` frame, keeping line breaks.
- **Focus.** `:focus-visible` draws a `--focus-width` ring in `--color-focus` on links and the notes summary, offset by `--line`. Nothing shows on a mouse click.
- **Error page.** The same panel on the frame, with the heading, the message muted, and the link to Today.
- **Flat.** No shadows, gradients or transitions.

### The stylesheet's layout, which the tests rely on

`site.css` keeps one order:

1. one `:root` block with the scale, the primitives, the light roles and `color-scheme`;
2. one `@media (prefers-color-scheme: dark)` block with one `:root` inside, assigning roles only;
3. the base rules and the blocks.

A colour value (`#`, `rgb()`, `hsl()`) is written only on a primitive.

### One page on the design system

`docs/design-system.md` covers:

- the look in a paragraph;
- the role table, with what each role is for and the Live colour it follows;
- the scale;
- the elements above: panel, bar, display, chip, field and focus;
- the rules:
  - rules name roles only;
  - a colour value goes only on a primitive;
  - a mode assigns every role;
  - text clears 4.5:1 on every surface and the focus ring 3:1 on the view;
  - the accent means "on";
  - the look stays flat: no shadows, gradients or transitions;
  - class names are BEM;
- how to add a role or a block.

`AGENTS.md` says to read it before changing a template or the stylesheet, as it does for errors.

## Risks / Trade-offs

- [Live's light mode is a mid-grey, darker than most pages read in daylight] → Rows sit on the lighter view, `#c6c6c6`, and only the frame and bar are mid-grey. A reader who wants lighter can set the system to dark or to light; a lighter tone is a later role reassignment.
- [Muted text is close to body text, 1.6:1 between them] → The hierarchy also comes from size and place: details are smaller and sit on their own line.
- [Pixel sizes ignore a browser's default font size] → Browser zoom still scales them, and Live's density depends on fixed sizes.
- [The test reads the stylesheet with simple patterns, so it is strict about its layout] → The layout is written down in `docs/design-system.md`. When the test cannot find a block it expects, it fails naming that block, so a change to the layout fails loudly rather than passing unchecked.
- [Colours come from Live's stock themes] → Only individual colour values are used. No theme file, font or other asset is shipped.
- [The system font varies by platform] → Live's own is not available. The scale and the tabular numerals carry the look.

## Migration Plan

No data or schema change. Deploying is rebuilding and restarting `todos serve`, and a browser picks up the stylesheet on reload. Rolling back is reverting the commit. Build after `add-web-today` is archived, since this change adds to the `web` capability it creates.

## Tests

Following `docs/testing.md`, in `internal/web`, which owns the stylesheet and the layout:

- **Palette** (`theme_test.go`), reading the embedded stylesheet:
  - **Light otherwise:** no rule outside a primitive writes a colour value, and every role on `:root` names a primitive that exists. It fails when a rule writes `#fff`.
  - **Dark preferred:** the dark block assigns every colour role that `:root` assigns, each to a primitive that exists, and assigns nothing else. It fails when the dark block drops `--color-muted`.
  - **Both schemes declared:** `GET /today` holds `<meta name="color-scheme" content="light dark">`, and `:root` sets `color-scheme: light dark`.
- **Readable text** (`theme_test.go`): resolves each role to its value in each mode and checks the pairs.
  - `--color-text` and `--color-muted` on each of surface, view, control and field, at 4.5:1. One row is **Muted text in dark**.
  - `--color-on-accent` on `--color-accent`, at 4.5:1.
  - `--color-focus` on `--color-view`, at 3:1, the row named **Focus on a link**.
  - It fails when dark muted text is set to Live's `#757575`.
- **Unchanged:** Stylesheet served, and the Today tests that find rows and the count by class.
- **Not tested in Go:** how the browser applies the media query and `:focus-visible`, since that is the browser's behaviour, and the look itself. Both are checked by hand in headless Chrome, emulating each mode.
