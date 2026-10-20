## 1. Store

- [x] 1.1 Add `IfUpdatedAt` to `store.IssuePatch` and check it in `UpdateIssue` against the stored `updated_at`, in the write's transaction and before the patch applies, refusing a mismatch as `conflict` naming `if_updated_at`; verify the Changed since it was read and Unchanged since it was read scenarios in the store's tests

## 2. HTTP API

- [x] 2.1 Take `if_updated_at` in the issue patch body, an RFC 3339 time with an offset, refusing null and any other value as invalid; verify the Stale patch and Read time that is not a time scenarios
- [x] 2.2 Send the read time from `httpapi.Client.UpdateIssue` when the patch has one; verify with one stale update step in `TestServicesAgree`, expecting the same conflict from the store and the client

## 3. MCP tools

- [x] 3.1 Give `mcpserver.New` its own `Service` interface of `store.Issues`, `store.Links` and `store.Projects`, add the optional argument type for patches, and write `add_todo` with project by name; verify the Capture with a link and Unknown project scenarios, and a null argument refused, as one more row in the argument refusal table
- [x] 3.2 Write `update_todo`, requiring `id` and `if_updated_at` and passing the read time to the store; verify the Done from the time read, Changed since it was read, Read time missing and Clearing with null scenarios
- [x] 3.3 Write `add_link` and `remove_link`; verify the Adding a link and Removing a link by its ref scenarios
- [x] 3.4 Answer every write with the issue read after it, through the API's encoder; verify the Chained writes scenario
- [x] 3.5 Put entry point `mcp` and the `reason` argument on each write's context; verify the Entry point recorded scenario, and a reason with a line break refused naming `reason`
- [x] 3.6 Set each tool's annotations and add the capture rule to the instructions, under 2 KB; verify the Annotations and Capture rule sent scenarios, and that the Instructions sent test from `add-mcp-server` still passes

## 4. Try it

- [x] 4.1 With the built server on a scratch database connected to Claude Code through a scratch `--mcp-config`, from a session in another directory, ask it to note a follow-up with a link, then change the issue with `todos edit` and ask the session to mark it done; verify it adds the item with that directory as `source`, gets the conflict, reads the issue again and then closes it

## 5. Wrap up

- [x] 5.1 Add the write tools, the read-time check and where the capture rule lives to `README.md`, and mark the change on `docs/roadmap.md`; verify both read correctly
- [x] 5.2 Run `make check`; verify it passes
