## Why

The design page shows every colour role but none of the other tokens, so the spacing, borders, type and sizes every part is built from can only be read in the stylesheet. Its layout also left the catalogue as a card on the frame and its sections in one long column.

## What Changes

- **Tokens on the design page.** The Colours section becomes Tokens, with a group each for Colours, Type, Spacing, Sizes and Borders. Each token other than a colour gets a sample drawn with the token itself (text at each size, a bar as wide as each space, a box at each height, a line at the line's weight, a box at each radius, a box with the focus ring), named, with its value and what it is for. A test holds the page to the stylesheet: every token on `:root` has a sample, and the value shown is the stylesheet's.
- **The design page takes the whole window.** Its canvas fills the page in place of the frame. The colours sit beside the other tokens, and atoms beside molecules, once each has `--column-width`, a new size of 400 px, stacking on a narrow screen; organisms run the whole width, the panels one under another at the width they have in the pages.

- **Experiments get the design page's made-up data,** so a concept can draw the real Today panel and rows. Four concepts for a full, Ableton-inspired app are added as experiments: Workspace (Live's control bar, browser, detail and info views as the app shell), Timeline (Live's arrangement over two weeks), Day roll (a piano roll for planning today) and Mixer (the people you wait on and owe, with solo, mute and arm). Each shows its layout wide and in a phone frame, reflowing by container queries.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web`: the design page shows every token, and takes the whole window.

## Impact

- `internal/web`: `design.go` lists the tokens with their values and uses; `pages/design.html` draws the Tokens section and pairs atoms and molecules; `site.css` gains `--column-width`, a sample rule per token, and the page's layout.
- `design_test.go`: Every token.
- `docs/design-system.md`: the design page section and the sizes.
- No new dependency, no script, no change to the database or the policy.
