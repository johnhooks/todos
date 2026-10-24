# Design system

How the pages `todos serve` serves look, and the rules a page and the stylesheet
follow. Read this before changing a template or `internal/web/assets/site.css`.
`internal/web/theme_test.go` holds the stylesheet to the rules it can check.

## The look

The pages are modelled on Ableton Live: flat, dense, grey panels on a darker frame,
one warm colour kept for what is urgent, and a light and a dark mode built from the
same relationships. A page is a panel with a header bar holding the page's name and
small display boxes for numbers such as the date and the count. Below the bar, rows
sit on a lighter view, one pixel apart. Type is one small system sans with
tabular numerals. There are no shadows, gradients or transitions.

The mode follows the browser's or the system's light or dark setting. Nothing on the
page switches it, and nothing is stored.

## Colours

Colours come in two tiers.

**Primitives** are the only place a colour value is written. Greys are named by
their channel value, so `--grey-165` is `#a5a5a5` and they sort from black to white;
other hues are named by hue and weight, such as `--amber-400`.

**Roles** say what a colour is for. A rule names roles, never primitives, and a mode
is a list of role assignments: `:root` assigns the light ones, and the dark block
reassigns every role to another primitive.

| Role | For | Light | Dark | Live's colour |
|---|---|---|---|---|
| `--color-frame` | behind the panels | `--grey-110` | `--grey-36` | SurfaceArea |
| `--color-surface` | the panel and the header bar | `--grey-165` | `--grey-54` | SurfaceBackground |
| `--color-view` | the list, where things are read | `--grey-198` | `--grey-62` | DetailViewBackground |
| `--color-control` | displays | `--grey-207` | `--grey-30` | ControlBackground |
| `--color-line` | one-pixel borders and separators | `--grey-79` | `--grey-17` | ControlContrastFrame |
| `--color-text` | text | `--grey-18` | `--grey-216` | ControlForeground |
| `--color-muted` | secondary text | `--grey-79` | `--grey-170` | none, see below |
| `--color-accent` | an urgent priority, and nothing else | `--amber-400` | `--amber-300` | ChosenDefault |
| `--color-on-accent` | text on the accent | `--grey-18` | `--grey-7` | ControlOnForeground |
| `--color-focus` | the keyboard focus ring | `--cyan-700` | `--cyan-400` | RangeDefault |

The values are Live 12's Default Neutral Medium themes, with three departures for
contrast:

- Live's secondary text, TextDisabled, is too faint to read a list by, so muted text
  is darker in light and lighter in dark.
- Dark text is Live's High contrast value, `#d8d8d8`, so muted text still reads as a
  step below it.
- Live's cyan is too pale for a focus ring on the light view, so light mode uses a
  dark teal.

## Sizes

Sizes are in pixels, as Live's interface is drawn; browser zoom still scales them.

- `--font`: the system sans. Numbers sit in tabular numerals: ids, the date, the
  count and the details.
- `--text-sm` 11 px for details, displays and notes; `--text-md` 12 px for
  titles; `--text-lg` 14 px for a page's name; `--leading` 1.35.
- `--space-1` to `--space-4`: 4 to 16 px in steps of 4.
- `--control-height` 20 px for displays, the page's name and an icon's square;
  `--row-height` 28 px, the least a row takes.
- `--icon-size` 16 px.
- `--radius-control` 2 px and `--radius-panel` 4 px.
- `--line` 1 px and `--focus-width` 2 px.
- `--page-width` 720 px.

## Elements

- **Panel:** a page's `main`, on the surface, with panel corners, inset from the
  frame by `--space-2`.
- **Bar:** the panel's header, on the surface. It holds the page's name and the
  displays, and nothing in muted text.
- **Page name:** the `<h1>`, in the text colour on the bar, lined up with the rows.
  It is never lit: the accent would show every day and read as urgent.
- **Display:** a number in a box, such as the date or the count: the control colour,
  a line frame, control height, text colour and tabular numerals.
- **Icon:** a value shown as a picture, such as a priority, in a square of control
  height so the rows line up, in muted text's colour. An urgent priority sits in a lit
  square, the one place the accent shows.
- **Row:** on the view, at least a row high, separated by a line. Its priority icon,
  its id in bold, as a prefix to the title, and the title share a first line a
  control high, so they sit level even when the title wraps. A row with no priority
  keeps the icon's room, so the ids line up. A row's state is said in its details,
  never by changing the row's own background or edges, which reads as a pressed
  button, or by boxing a detail, which clutters the line.
- **Notes:** text a person wrote, plain on the row and keeping its line breaks. No
  box or background, which would make a card inside the row.
- **Focus:** a strong ring in the focus colour, offset by a line, on keyboard focus
  only. A mouse click draws nothing.

## Icons

Icons are Lucide's, copied into `internal/web/templates/icons.html` as templates
named as Lucide names them, such as `icon-square-exclamation-point`, with Lucide's
licence in a template comment that never reaches a page. The file is parsed with the
layout, so every page can use them. A page draws them inline, so they load nothing,
and the policy needs no change.

- Copy an icon as Lucide draws it, adding only `class="icon icon--<name>"` and
  `aria-hidden="true"`. The stylesheet draws every icon at a stroke of 3, 2 px at
  `--icon-size`, since Lucide's own 2 is too faint to scan.
- Strokes are `currentColor`, so an icon takes its element's colour role and follows
  the mode. Never write a colour in an icon.
- The meaning goes in text beside the icon, visually hidden if need be, and in a
  `title` for hover. An icon is never the only way something is said.
- Priority is Lucide's `chart-no-axes-column-increasing`, three rising bars, with
  those above the level faint: one solid for low, two for medium, three for high.
  Urgent is the lit square holding the mark of `square-exclamation-point`, whose own
  square is hidden, since the lit square stands in for it.

## Rules

- A rule names roles and sizes, never a primitive and never a colour value.
- A colour value (`#`, `rgb()`, `hsl()`) is written only on a primitive, on `:root`.
- A mode assigns every role, and nothing else.
- Text clears 4.5:1 against every background it sits on, and the focus ring 3:1
  against the view.
- Muted text sits on the view, never on the surface. Live's surface is mid-grey in
  light, and muted text dark enough to read on it would be barely lighter than body
  text.
- The accent means urgent, and is used for nothing else. A page's name, decoration or
  emphasis in the accent would read as urgent too.
- The look stays flat: no shadows, gradients or transitions.
- An icon is drawn in `currentColor`, hidden from a screen reader, with its meaning in
  text beside it.
- Class names are BEM: a block, `block__element` and `block--modifier`.
- `site.css` keeps one order, which the test relies on: one `:root` with the
  primitives, the light roles, the sizes and `color-scheme`; then one
  `@media (prefers-color-scheme: dark)` block holding one `:root` that assigns roles
  only; then the rules.

## Adding to it

**A role:** add the property to `:root`, naming a primitive, and to the dark block,
naming another. Add a primitive first if neither mode's colour exists yet. If text
will sit on it or be drawn in it, add the pairs to the Readable text table in
`theme_test.go`. Add a row to the table above.

**A block:** a new page or a new kind of thing on one is a new BEM block. Use the
elements above before inventing one, and name only roles and sizes. Check where its
muted text sits.

**A size:** add it to `:root` only when a rule reads it, and list it above.
