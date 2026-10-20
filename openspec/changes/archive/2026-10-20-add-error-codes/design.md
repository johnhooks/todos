## Context

See proposal.md for why, and the specs for the codes and when each is used. `internal/errs` has one type, `*errs.Error`, with a code, a safe message, a field, log attrs and a cause. Its four codes are string constants (`CodeNotFound`, ...) beside `*Error` values used as `errors.Is` targets (`NotFound`, ...), and `Is` matches by code. `Field(field, msg)` builds only `invalid`, so ten sites write `&errs.Error{...}` to give another code a field. `Public` gives the code and safe message to every surface, and `FieldOf` the field whatever the code. `internal/httpapi` keeps its own `forbidden`, `method_not_allowed` and `too_large` and maps each code to a status; `internal/cli` writes `usage` as a literal. The store logs a write's code as its outcome and logs at `error` only for `internal`.

## Goals / Non-Goals

**Goals:**
- Every code in one file in `internal/errs`, each usable directly as an `errors.Is` target.
- The HTTP status found from a code's kind, so a new domain code needs no change in `httpapi`.
- `docs/errors.md`, the reasoning a contributor needs before adding an error or a code.

**Non-Goals:**
- Changing messages, apart from a deleted parent's, which now says it is the parent.
- Exit codes. The command line still exits 2 for `usage` and 1 for every other code.
- The parked Worker. It keeps its four codes, and its spec describes it as it is.
- An error tree, or a second code under the first. One code per failure; the cause chain stays in the log.

## Decisions

### A code is its own match target

`errs.Code` is a string type that implements `error`, and `*Error.Code` has that type. `*Error.Is` matches a `Code` target equal to its own code, so a caller writes `errors.Is(err, errs.IssueDeleted)` and the same constant goes into `errs.New(errs.IssueDeleted, msg)`. Each code is one exported constant, named after the code (`IssueNotDeleted` for `issue_not_deleted`), written as a literal so a search for the wire string finds it.

Alternatives: string constants beside `*Error` targets, as today, which doubles 28 codes into 56 names that must agree; matching on kind (`errors.Is(err, errs.Deleted)`), which no caller needs, since every branch today asks about one code.

### One file: domains, codes and the list

`internal/errs/codes.go` holds the domains, every code grouped as general or by domain, and `Codes`, a slice of every code in the same order. The slice sits beside the constants so adding a code is two lines in one file; it exists for the status test and for anything that has to enumerate codes. `httpapi`'s three codes and the command line's `usage` move here and their local definitions go.

### Kind from the domain list, status from the kind

`errs.Kind(code)` returns what follows a listed domain and `_`, or the whole code when it begins with no domain. It matches the domain list, never a suffix, since `issue_not_deleted` ends in `_deleted`. `httpapi` keys its status table by kind: `invalid` 400, `not_found` 404, `deleted`, `not_deleted`, `exists`, `stale`, `cycle` and `chain` 409, `forbidden` 403, `method_not_allowed` 405, `too_large` 413, `internal` 500. `usage`, `address_in_use` and `upgrade_needed` arise only outside a request and have no row; a kind with no row answers 500.

Alternative: a status per code. It is a second full list to keep in step, and the spec ties status to kind.

### Constructors

`New(code, msg)`, `Wrap(err, code, msg)` and `Unexpected(err, attrs...)` stay. `NewField(code, field, msg)` is added for any code that names an input, and `Field(field, msg)` becomes `NewField(Invalid, field, msg)`, kept because `invalid` with a field is most of the refusals. The struct literals in the store and `mcpserver` become constructor calls. The HTTP client still builds an `*Error` itself when it reads an error body back, since it restores the safe flag and a filter cause from the wire.

### Where the store's codes change

Most sites only take a new constant: `liveIssue`, `issueNotFound`, `liveProject`, the comment, link, label and relation refusals, the stale check, and the deleted and not-deleted checks. The sites that turn one code into another:

- `parentError` and `checkParent`: a missing parent becomes `issue_not_found`, a deleted one `issue_deleted` with the message `Parent issue N is deleted.`, and a loop `issue_cycle`, all naming `parent_id`. Its own parent stays `invalid`.
- `projectExists`: a missing project becomes `project_not_found` and a deleted one `project_deleted`, both naming `project_id`.
- `RestoreIssue`: a deleted parent becomes `issue_deleted` naming `parent_id`; the branch tests `errs.IssueDeleted`, not any conflict.
- Two links with one ref in the same add become `invalid` naming `url`.
- A database newer than the store becomes `upgrade_needed`.

`field` names the input that points at the record at fault. On a restore there is no input; `parent_id` is still the attribute that points at the deleted parent, and naming it lets a client say which record to restore first. Relation refusals name no field: the operation acts on both issues, and the message says which one is at fault.

### The command line's link check goes

`todos link` and `todos unlink` read the issue first and refuse a deleted one with their own copy of the store's message, so the failure is reported once rather than once per link. With codes that say which record failed, the command drops that check: a write that fails with `issue_not_found` or `issue_deleted` ends the command with that error, and any other failure is recorded for its link as now. A link refused before the issue-level failure is not reported, since the issue's state is why every write fails.

`todos serve` gives `address_in_use` for a port in use. Since `upgrade_needed` is not `internal`, the command line prints its message with no pointer to the log.

### MCP

`projectID` gives `project_not_found` and `project_deleted` naming `project`. The instructions and `update_todo`'s description say to read the issue again and retry on `issue_stale`.

### `docs/errors.md`

Written in the manner of `docs/testing.md`: what the system is for, then its rules, with no reference to other projects. Sections: what an error carries and who reads each part; safe and unsafe errors; the form of a code; the kinds, each with the client's next step; the domains; the test between `invalid` and a domain code; when to add a code (only when a client would act differently; otherwise reuse one and improve the message); messages; wrapping; logging; how each surface shows an error. It lists kinds and domains but not every code; the codes are in `codes.go` and the `errors` spec. `AGENTS.md` gains a line: read `docs/errors.md` before adding an error or a code.

## Tests

Following `docs/testing.md`, each behaviour is tested in the layer that owns it, mostly by changing the code an existing test expects:

- `internal/errs`: `TestIs` matches a `Code` target through a wrap and refuses a different code. `Kind` gets no test of its own; a wrong split shows as a wrong status, which the API test catches.
- `internal/store`: each refusal's test expects its new code, with the field where the spec names one. New cases only for behaviour no test covers yet: a parent loop's and a missing parent's code and field, a deleted parent naming `parent_id` on add and on restore, a missing and a deleted `project_id`, two links with one ref in one add, restoring a live issue, deleting a comment twice, `upgrade_needed` on a newer database, and the log's outcome for a rejected write. Each scenario in the `errors` spec that the store decides is tested here under its name.
- `internal/httpapi`: one new test that every code in `errs.Codes` except the three command-line codes answers a status other than 500, so a code added without a status fails. `TestErrors` gains the Missing record and missing path and Deleted record scenarios, and the stale patch expects `issue_stale`. `TestServicesAgree` expects the new codes, which proves the client reads each one back as the store gives it.
- `internal/mcpserver`: the unknown and deleted project codes, `issue_stale`, and the instructions naming `issue_stale`.
- `internal/cli`: the JSON error code, the project restore by name, `serve` on a held address expecting `address_in_use`, `upgrade_needed` printed without the log path, and `link` on a deleted issue reported once.

## Risks / Trade-offs

- [A command line and a server built from different versions disagree on codes] → Codes pass through the HTTP client as strings, and messages are unchanged, so only `--json` output differs. Both are built together for one owner.
- [A domain added to a code but not to the domain list is read as a general code with an unknown kind] → It answers 500, and the status test fails on it.
- [`field` naming `parent_id` on a restore stretches "the input at fault"] → `docs/errors.md` says `field` names the attribute that points at the record at fault, and that is the only such case.

## Migration Plan

No stored data changes. Agents read the new instructions in their next session.
