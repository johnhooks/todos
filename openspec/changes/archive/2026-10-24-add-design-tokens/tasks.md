## 1. Tokens

- [x] 1.1 List the type, spacing, size and border tokens in `internal/web/design.go` with their values and uses, and draw them in the design page's Tokens section, which holds the colour swatches too, each sample drawn by a `.design__sample--<token>` rule reading its token. Verify Every token in `design_test.go`, and that it fails when a token on `:root` has no sample, no rule reading it, or shows a value other than the stylesheet's

## 2. Layout

- [x] 2.1 Let the design page take the whole window: its canvas in place of the frame, the colours beside the other tokens and atoms beside molecules once each has `--column-width`, and organisms across the whole width with the panels one under another. Verify in headless Chrome at 800, 1024, 1280, 1600 and 400 px that the atoms and molecules share a row only from 1024 px, the panels keep their 720 px, and nothing scrolls sideways

## 3. Experiments

- [x] 3.1 Draw experiments with the design page's made-up data. Verify Experiments listed and served draws a count from it, and that it fails when the experiment is drawn without data
- [x] 3.2 Add four full-page concepts as experiments, each drawing real parts where they fit and showing its layout wide and in a phone frame through container queries. Check in headless Chrome, light and dark, at 1440 and 400 px, that each loads with nothing blocked and nothing scrolls the page sideways

## 4. Wrap up

- [x] 4.1 Update the design page section and the sizes in `docs/design-system.md`. Run `make check`, and check the design page in headless Chrome in light and dark, with every colour from its mode's roles
