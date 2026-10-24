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
- Controls that act, and states such as hover and selection; the page is read-only until `add-web-actions`.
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
| `--color-surface` | the panel and the header bar | `--grey-165` | `--grey-54` |
| `--color-view` | the list, where things are read | `--grey-198` | `--grey-62` |
| `--color-control` | display boxes | `--grey-207` | `--grey-30` |
| `--color-line` | one-pixel borders and separators | `--grey-79` | `--grey-17` |
| `--color-text` | text | `--grey-18` | `--grey-216` |
| `--color-muted` | secondary text, never on the surface | `--grey-79` | `--grey-170` |
| `--color-accent` | an urgent priority, and nothing else | `--amber-400` | `--amber-300` |
| `--color-on-accent` | text on the accent | `--grey-18` | `--grey-7` |
| `--color-focus` | the keyboard focus ring | `--cyan-700` | `--cyan-400` |

These are Live's values, with three departures, each made for contrast:

- **Muted text:** Live's TextDisabled reaches only 2.1:1 to 3.8:1 on its own surfaces. Muted text here uses `--grey-79` (`#4f4f4f`, Live's ControlContrastFrame) in light and `--grey-170` (`#aaaaaa`) in dark. Each clears 4.5:1 on the view, where all muted text sits; dark is the closer, at 4.6:1.
- **Dark text:** lifted from Live's Medium `#b5b5b5` to its High `#d8d8d8`. Muted text then still reads as a step below it.
- **Focus:** Live's cyan is 1.3:1 on the light view, so light mode uses a dark teal, `#006d7a`, at 3.5:1. Dark mode keeps Live's `#03c3d5`, at 5.0:1.

Muted text is never drawn on the surface. Live's light surface is mid-grey, `#a5a5a5`, and muted text dark enough to read on it is `#3a3a3a`, only 1.6:1 from body text, so light mode would have one text colour. The surface carries only the page's name and the displays. Everything set in muted text sits on the view. Light muted text is then 2.3:1 from body text.

The accent means urgent and nothing else: on these pages, an urgent priority. Lighting the page's name, as Live lights the view that is showing, was tried and turned down: the accent then showed every day and read as urgency.

- *Alternative: one tier, with a dark block writing values.* Each colour would be written twice and could drift. A role reassigned to a primitive also says which Live colour it follows.
- *Alternative: Live's own names (`SurfaceArea`, `ChosenDefault`).* They are precise but read as jargon to anyone who has not used Live, and the role names say what each colour is for on this page.

### The scale

The scale is set in pixels, as Live's interface is drawn, and browser zoom still scales it:

- `--font`, the system sans. Numerals are tabular wherever a number sits: ids, the date, the count.
- `--text-sm` 11 px for details, displays and notes; `--text-md` 12 px for titles; `--text-lg` 14 px for the heading; `--leading` 1.35.
- `--space-1` to `--space-4`, 4 to 16 px in steps of 4.
- `--control-height` 20 px, for display boxes, the page's name and the priority square, and `--row-height` 28 px, the least a row takes.
- `--radius-control` 2 px and `--radius-panel` 4 px.
- `--icon-size` 16 px.
- `--line` 1 px, `--focus-width` 2 px and `--page-width` 720 px.

There is no monospace font: Live has one typeface, and tabular numerals line up the numbers.

### The look

- **Frame and panel.** The body is `--color-frame`. `main` is a panel on `--color-surface`, with `--radius-panel` corners, inset by `--space-2`, the gap Live leaves between its views.
- **Header bar.** On the surface. It holds the page's name, then two display boxes: the date and the count. Each box is `--color-control` with a `--color-line` frame, `--control-height` tall, in the text colour and tabular numerals, like Live's tempo and position fields. The date moves out of the `<h1>` into its own `<time class="today__date">` beside it. The count keeps its markup.
- **Page name.** The `<h1>`, in the text colour at `--text-lg` on the bar. The bar is set in by `--space-3`, as the rows are, so the name lines up with the priority icons. It is not lit; see the accent above.
- **List.** On `--color-view`, with rows at least `--row-height` tall and separated by a `--color-line` rule. The priority icon comes first, then the id in bold as a prefix to the title, as Linear orders them. The icon, the id and the title's first line are centred in one `--control-height` line, so they stay level when a title wraps; centring the whole row would sink the icon to the middle of a wrapped title. The id is muted, and a row with no priority keeps the icon's room so the ids line up. The title is `--text-md`. Details and links are muted at `--text-sm`. With nothing picked, the empty message sits on the view where the list would be.
- **Priority icon.** A `--control-height` square holding the icon at `--icon-size`, in `--color-muted`. Low, medium and high are Lucide's `chart-no-axes-column-increasing`, three rising bars, with the bars above the level at 30% opacity, as Linear shows priority: one solid bar for low, two for medium, all three for high. The square's `issue__priority--<level>` modifier picks the faint bars, so one icon serves all three. An urgent priority's square is lit, as a Live button looks when it is on: `--color-accent` fill, holding the mark of `square-exclamation-point` in `--color-on-accent`, with the icon's own square hidden since the lit square stands in for it. The priority's name is in the square as visually hidden text, and in its `title` for hover.
- **Carried over.** The row is laid out as any other, and the day it was picked is a detail like the others. A box around the day, a darker row and an edge on its side were tried and turned down: a box clutters the line of details, a darker row reads as a pressed button against the row rules, and an edge shifts the row's content.
- **Links.** In the text colour, underlined. A file path is muted, since it links nowhere.
- **Notes.** The summary is a small muted label. The body is plain text on the row, keeping line breaks. A box in a field colour was tried and turned down as a card inside the row.
- **Focus.** `:focus-visible` draws a `--focus-width` ring in `--color-focus` on links and the notes summary, offset by `--line`. Nothing shows on a mouse click.
- **Error page.** A panel on the frame like Today's, but on `--color-view`, since its message is muted: the heading, the message muted, and the link to Today.
- **Flat.** No shadows, gradients or transitions.

### Icons are Lucide's, copied into a template

The pages use a few icons, so each is copied from Lucide (1.42.0, ISC) into `templates/icons.html` as a named template, named as Lucide names it, such as `icon-square-exclamation-point`, with Lucide's licence in a template comment. The file is parsed with the layout, so every page can use them. Each is inline SVG drawn in `currentColor`, so it takes the colour role of its element and follows the mode, and it is `aria-hidden`, since the text beside it carries the meaning. The SVG is copied as Lucide draws it, with a class `icon icon--<name>` added; the stylesheet sizes it with `--icon-size`, 16 px, where Lucide's 24 px grid still reads, and draws its stroke at 3, which is 2 px at that size, since Lucide's own 2 is too faint to scan.

- *Alternative: SVG files under `/assets/`, painted with `mask-image` in a role.* They would cache across pages, but need `img-src 'self'` in the policy for a handful of small icons.
- *Alternative: `<img>` of an SVG file.* An image cannot take the page's colour, so its colours would be written in the file, outside the palette.
- *Alternative: an icon font.* Blurry at these sizes, and it needs a font in the policy.
- *Alternative: glyphs drawn for this project.* Turned down in favour of Lucide's.
- *Alternative: Lucide's signal meter, one icon per level.* Its five thin bars were faint at 16 px, and the levels were hard to tell apart, since a bar above the level was simply missing.
- *Alternative: urgent as `square-exclamation-point` filled solid, as Linear draws it.* Filled in the text colour it drops the accent; filled in the accent, the mark knocked out of it would be the view's colour, nearly the accent's lightness in light.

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
- the elements above: panel, bar, page name, display, icon, row, notes and focus;
- how icons are added: copied from Lucide into `icons.html`, drawn in `currentColor`, hidden from a screen reader, with their meaning in text beside them;
- the rules:
  - rules name roles only;
  - a colour value goes only on a primitive;
  - a mode assigns every role;
  - text clears 4.5:1 on every surface and the focus ring 3:1 on the view;
  - muted text sits on the view, never on the surface;
  - the accent means urgent, and nothing else;
  - the look stays flat: no shadows, gradients or transitions;
  - class names are BEM;
- how to add a role or a block.

`AGENTS.md` says to read it before changing a template or the stylesheet, as it does for errors.

## Risks / Trade-offs

- [Live's light mode is a mid-grey, darker than most pages read in daylight] → Rows sit on the lighter view, `#c6c6c6`, and only the frame and bar are mid-grey. A lighter tone is a later role reassignment.
- [Muted text is close to body text, 2.3:1 between them in light and 1.6:1 in dark] → The hierarchy also comes from size and place: details are smaller and sit on their own line.
- [A rule could set muted text on the surface, and the contrast test would not see it, since it checks pairs rather than rules] → The rule is written in `docs/design-system.md`, and only the heading and the displays sit on the surface.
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
  - `--color-text` on each of surface, view and control, and `--color-muted` on the view, at 4.5:1. One row is **Muted text in dark**.
  - `--color-on-accent` on `--color-accent`, at 4.5:1.
  - `--color-focus` on `--color-view`, at 3:1, the row named **Focus on a link**.
  - It fails when dark muted text is set to Live's `#757575`.
- **Priority as an icon** (`today_test.go`): picks of each priority and one with none; each row with a priority holds one icon, `icon--square-exclamation-point` for urgent and `icon--chart-no-axes-column-increasing` for the rest, in a square carrying its level's modifier, hidden from a screen reader, with the priority's name as text, and the row with none holds no icon. It fails when the template swaps the two icons, drops the level's modifier or drops the name.
- **Carried over** (`today_test.go`) no longer checks the row's `issue--carried` modifier, which is dropped, and still checks the day as a detail.
- **Unchanged:** Stylesheet served, and the other Today tests that find rows and the count by class.
- **Not tested in Go:** how the browser applies the media query and `:focus-visible`, since that is the browser's behaviour, which bars the stylesheet makes faint, and the look itself. These are checked by hand in headless Chrome, emulating each mode.
