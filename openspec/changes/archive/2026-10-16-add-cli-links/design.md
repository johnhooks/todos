## Context

The store has `AddLink(ctx, issueID, input)` and `RemoveLink(ctx, linkID)`, each one write with a `link_added` or `link_removed` change. Only tests call `RemoveLink`. `links.Parse` turns input into a kind and ref, and the issue view's `link` filter parses its value inline, falling back to the raw string as a ref. `AddIssue` takes a `NewIssue` with no links. `label` and `unlabel` share `labelCmd`, which checks the issue once, writes each name separately, and prints the issue as it ends up.

## Goals / Non-Goals

**Goals:**
- One rule for turning input into the ref to match, used by every place that finds a link.
- An issue added with links is one write and one changeset.

**Non-Goals:**
- Removing a link by its id from the CLI. `show` prints link ids, but a URL or ref is what you have to hand.
- Changing `label` to one write for several names; that is its own question.

## Decisions

**`link` and `unlink`, not `link add` and `link rm`.** Issue commands are flat verbs with an `un` pair: `label`/`unlabel`, `relate`/`unrelate`. The roadmap row named subcommands before those existed; it changes to match.

**`link` and `unlink` write each link separately, as `labelCmd` does.** Pasting two URLs where one is bad still keeps the good one, and running the command again is safe because a duplicate ref is rejected. A one-write version would need a store method for several links and would lose the good link along with the bad. They get their own builder beside `labelCmd` rather than sharing it, because the output differs: links rather than the issue row.

**`add --link` is one write.** A partial add would leave an issue behind with an error, and running the command again would make a second issue. `NewIssue` gains `Links []string`, and `AddIssue` parses and inserts them inside its transaction, rejecting the whole add on a bad link or a repeated ref. An `insertLink` helper holds the insert and the `link_added` change, so `AddLink` and `AddIssue` write the same rows and history.

**Print the issue's links as they end up.** The issue row that `label` prints shows no links. Printing only the added links would leave `unlink` with nothing to show. The links table moves out of `printDetail` into a function both `show` and the new commands call, so they print alike. With `--json`, the output is the array of `linkOut` that `show --json` already uses.

**`links.Ref(input) string` is the matching rule.** It returns `Parse(input).Ref` when the input parses. Otherwise it lower-cases the owner and repo of a typed `{owner}/{repo}#{n}` and drops leading zeros, upper-cases a Linear key, and returns anything else trimmed. The view's `link` filter calls it instead of parsing inline. Keeping the rule in `internal/links` puts it next to `Parse`, where a new kind would change both.

**`RemoveLink(ctx, issueID, input) (Link, error)` replaces removal by link id.** It finds the issue's link by `links.Ref(input)`. It fails not-found with `Issue 4 has no link to acme/repo#12.` when there is none, and returns the removed link. Only tests call the id form, and the MCP `remove_link` tool in `add-mcp-write` will be given what a person or agent has to hand, a URL or ref, as well. Keeping both would mean two ways to remove one thing.

**Stricter `Parse`.** Each rule lives where the kind is decided:
- Input holding a control character after trimming is rejected first.
- GitHub needs a non-empty owner and repo and a number that is not all zeros, and writes the number with `strings.TrimLeft(n, "0")`. Otherwise the input falls through to the plain URL case.
- Slack needs a non-empty channel, and takes `thread_ts` only when it matches `^[0-9]+\.[0-9]{6}$`.
- A file or URL ref that would begin or end with a space is rejected rather than trimmed. Trimming would change which path the ref names, and those inputs are not real links.

**A rejection names the input.** The store returns `Link "see the thing" is not a URL or an absolute path.`, quoted with `%q`, so a control character in the input is escaped rather than printed raw. Rejected writes are logged without their message, so the input does not reach the log file, as the logging spec requires.

**The CLI checks the issue first.** `link` and `unlink` call `GetIssue` before the loop. A missing issue is reported once, and a deleted one gets the store's `Issue 4 is deleted.`. Neither prints anything else.

## Risks / Trade-offs

- [Refs stored under the old rules, such as `acme/repo#012`, no longer match the same URL typed today] → No migration. The real database was reset this week and holds only Slack links, whose ref rules did not change.
- [A GitHub URL with an empty repo becomes a plain `url` link instead of an error] → It is still a working URL. Rejecting it would refuse something the person can open.
- [`link` with several URLs exits 1 after adding some] → The output lists the links as they end up, and each error names its input.
