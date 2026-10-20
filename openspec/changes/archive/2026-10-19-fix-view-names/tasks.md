## 1. Names

- [x] 1.1 Archive `add-default-page-size` before starting, since this change's deltas build on it; verify `openspec validate --all --strict` passes after it
- [x] 1.2 Rename the view's JSON names in `internal/query`: `per_page` for the page size, snake_case operator values, and `per_page` as the key its errors name; verify the `list-query` scenarios in `internal/query` and `internal/store` with their views written in the new names
- [x] 1.3 Map a view error on `per_page` to `--per-page` in the command line, and write `is_any` in MCP's capture rule; verify the Page size from a flag scenario in `internal/cli`, and `internal/mcpserver`'s description and instructions tests
- [x] 1.4 Move every remaining test view, in `internal/cli`, `internal/httpapi` and `internal/mcpserver`, to the new names; verify `go test ./...` passes and no test or Go file outside `worker/` still writes an old name in JSON

## 2. Wrap up

- [x] 2.1 Update `README.md`'s view example and its DataViews wording, and mark the change on `docs/roadmap.md`; when archiving, rewrite `list-query`'s purpose to say the shape was inspired by DataViews; verify each reads correctly
- [x] 2.2 Run `make check`; verify it passes
