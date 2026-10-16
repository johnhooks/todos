## 1. Recognising and matching links

Every test below with more than one case is a table (`name`, inputs, `wantErr error`) run with `t.Run`, checking errors with `errors.Is`.

- [ ] 1.1 Tighten `links.Parse`: reject control characters, require a GitHub owner, repo and non-zero number with leading zeros dropped, require a Slack channel, ignore a malformed `thread_ts`, and reject a ref with surrounding space; verify the Leading zeros, GitHub URL without a repo, Thread timestamp that is not one and Line break scenarios in `links_test.go`
- [ ] 1.2 Remove the known-bad-ref skip from `internal/links/fuzz_test.go`; verify the saved corpus passes and `go test ./internal/links -run '^$' -fuzz '^FuzzParse$' -fuzztime 60s` finds nothing
- [ ] 1.3 Add `links.Ref(input)` for typed GitHub refs, Linear keys and anything else; verify a table of URLs, typed refs in either case, refs with leading zeros and plain strings
- [ ] 1.4 Make the issue view's `link` filter call `links.Ref`; verify the Typed GitHub ref in another case and URL matches its ref scenarios in the store

## 2. Store

- [ ] 2.1 Make a rejected link name its input with `%q`; verify the Not a link scenario, and that the write's log entry holds no input
- [ ] 2.2 Move the link insert and its `link_added` change into `insertLink`, used by `AddLink`; verify the existing link and history tests pass unchanged
- [ ] 2.3 Add `Links` to `NewIssue` and write them in `AddIssue`'s transaction; verify the Links with a new issue scenario (one changeset holding the issue and both `link_added` changes), the Bad link with a new issue scenario, and that two inputs with the same ref add nothing
- [ ] 2.4 Change `RemoveLink` to take the issue and a URL, path or ref; verify the Remove by ref, Remove a link the issue lacks and Typed Linear key in lower case scenarios, and move its existing tests
- [ ] 2.5 Verify the Link on a done issue scenario, and that adding or removing a link on a deleted issue fails with `Issue 4 is deleted.`

## 3. Command line

- [ ] 3.1 Move the links table out of `printDetail` into a function `show` keeps using; verify the `show` tests pass unchanged
- [ ] 3.2 Add `link` and `unlink` with one builder beside `labelCmd`: check the issue first, write each link, print errors, then print the links or `No links.`; verify the Link from the command line, One bad link, Unlink by ref and Missing issue scenarios, and that a deleted issue prints `Issue 4 is deleted.` and nothing else
- [ ] 3.3 Print the links as JSON with `linkOut`; verify the Links as JSON scenario
- [ ] 3.4 Add the repeatable `--link` flag to `add`; verify the Add with links and Add with a bad link scenarios
- [ ] 3.5 Verify the Help scenario lists `relate`, `unrelate`, `link` and `unlink`

## 4. Wrap up

- [ ] 4.1 Add `link`, `unlink` and `add --link` examples to the README usage block, with made-up refs
- [ ] 4.2 Mark the `add-cli-links` row in `docs/roadmap.md` done
- [ ] 4.3 Run `make check`; verify it passes
