## 1. Store

- [x] 1.1 Add `0007_preferences.sql` with the `preferences` table. Verify Upgrade keeps the data by `TestOlderDatabase` in `internal/store/store_test.go`, which upgrades through the real migrations and already proves every existing record survives, extended to check the new table is empty.
- [x] 1.2 Add `store.Preferences` (`Preference`, `SetPreference`) implemented by `*Store`, outside `Service`: an upsert, an empty value removing the key, the length limits through `errs.Field`, no history or revision, and a write log line naming the key only. Add `internal/store/preferences_test.go` for Written and read, Removed by an empty value and Too long; verify they pass.

## 2. Pages

- [x] 2.1 Give `web.New` the preferences as a second argument and pass the store from `todos serve`; update the web tests' site to pass their store.
- [x] 2.2 Add `hx-headers` with `Todos-View-Choice: true` to the header's boosted links (filter values, chip removes, Reset, orderings, toggles, properties). Extend the htmx attribute allow-list and the push test for it; verify they pass.
- [x] 2.3 Save on a view `GET` with both headers and parameters that read: the state without `q` and `page`, by the links' encoder, the defaults removing the key. Add tests for What is saved, A filter saves, Reset saves the defaults, A link saves nothing, An action saves nothing and A refused request saves nothing; verify they pass.
- [x] 2.4 Restore on a page load with an empty query: redirect 302 to the saved state, show the defaults when there is none, and remove a saved state that no longer reads. Add tests for Back to the last state, Nothing saved and A saved state that no longer reads; verify they pass, and that the existing page tests, which load views with no preference, pass unchanged.

## 3. Documentation

- [x] 3.1 Update `docs/design-system.md` (the header's links carrying `Todos-View-Choice`, a view opening as it was left) and `docs/roadmap.md`. Hold no real task data.

## 4. Verification

- [x] 4.1 For each added or changed test, break the behaviour it guards on a temporary copy (save on any `HX-Request`, save `q`, redirect a query, keep a broken preference, record history for a preference) and confirm the test fails; restore.
- [x] 4.2 Run `make check` with Go's test cache on, `openspec validate add-view-preferences --strict` and main-spec validation.
- [x] 4.3 Hand-check in a browser against a scratch database (`TODOS_DB` set on every call): filter and order Backlog, open Issues from the menu and come back to Backlog from the menu (its state returns), follow a link with a query (shown, not saved), pick from it (not saved), Reset (defaults saved), and Back after two choices (the earlier address shown, the saved state the last chosen).
