## 1. Command line

- [ ] 1.1 In `todayCmd`, print rows through a lister whose rows clear `TodaySince` on a copy of each issue picked on `a.now()`'s local date before calling `issueRows`, so the JSON, `todos list` and every other caller of `issueRows` are unchanged; verify Carried over and Picked today in `TestToday`, running `todos today` through `runWith` with `now` set to the pick's own day and to the day after, read from its `today_since`, so neither can fail at midnight. Carried over fails when every pick drops its day, and Picked today when none does or when `--json` loses `today_since`. Both run against a server too under `make check`

## 2. Wrap up

- [ ] 2.1 In `README.md`, say in the Today paragraph that `todos today` shows a pick's day once it has carried over, while `todos list` and `todos show` always show it; in `docs/roadmap.md`, add `fix-today-pick-day` to the web phase; verify they read correctly
- [ ] 2.2 Run `make check`; verify it passes. With `TODOS_DB` set inline to a scratch database, pick an issue and run `./todos today` to see it listed with no pick day, and `./todos list` to see `picked <day>` on it
