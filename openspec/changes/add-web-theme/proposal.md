## Why

`add-web-today` gave the pages one light palette and a look that was a placeholder: no design, one theme, and colours chosen ad hoc. Before more pages arrive, the pages need a small design system they can all draw from, and a dark mode, since the list is read at all hours. Ableton Live's interface is the model: flat, dense, mid-grey panels on a darker frame, one warm "on" colour, and a light and a dark theme built from the same relationships.

## What Changes

- **Light and dark.** The pages follow the browser's light or dark setting, as Live 12 can follow the system's. No script, no switch, nothing stored. Form controls and scrollbars follow too, and the page paints in the right mode before the stylesheet loads.
- **A palette in two tiers.** Primitives are the only place a colour value is written: greys named by their channel value, and a hue and a weight for the rest. Roles say what a colour is for (frame, surface, view, control, field, line, text, muted text, accent, text on the accent, focus). The light roles are the default, and dark mode reassigns the roles to other primitives without writing a value. Live's stock Neutral Medium themes supply the surfaces and the accent.
- **Readable in both modes.** Text and muted text contrast with every surface by at least 4.5:1. Live's own muted text falls short of that, so it is the one place the palette departs from Live. The keyboard focus ring contrasts with the list by at least 3:1.
- **The look.**
  - The page is a panel on a darker frame, with a header bar holding the heading and two small display boxes for the date and the count.
  - Rows are dense, with one-pixel separators.
  - Priority is a chip. An urgent one is lit in the accent, like a Live button turned on.
  - A carried-over row sits a step recessed.
  - Notes open into a text field.
  - Type is one small system sans with tabular numerals, the scale and spacing are in pixels, and there are no shadows or gradients.
- **One page on the design system,** `docs/design-system.md`, saying what each role and size is for and the rules a page follows. Tests hold the palette to those rules.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web` (introduced by `add-web-today`, which is archived first): the pages follow the browser's light or dark setting, and text on them stays readable in both.

## Impact

- `internal/web/assets/site.css`: rewritten as primitives, light roles, dark roles, then the blocks.
- `internal/web/templates/layout.html`: declares both colour schemes. `today.html`: the date moves out of the heading into its own display box, and the count's markup is unchanged.
- `internal/web`: a test of the palette's structure and of contrast in each mode.
- `docs/design-system.md`, new. `AGENTS.md` points to it, `README.md` mentions dark mode, and `docs/roadmap.md` gains the change and moves theming out of "Later".
- No new dependency, no script, no font file, and no change to the Content-Security-Policy.
