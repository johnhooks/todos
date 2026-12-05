# Errors

What an error in this project is for, and the rules for adding one. Read this before
adding an error or a code. The codes themselves are in `internal/errs/codes.go`, and
when each is used is in the `errors` spec.

## What an error carries

Every refusal or failure is an `*errs.Error`. Each part has one reader:

- the code, for a program: the command line's `--json`, an HTTP client or an agent
  branches on it, never on the message;
- the message, for a person: one or two sentences safe to show anywhere;
- the field, for a client that built the request from its own inputs: it names the
  input at fault, so the command line can name a flag and an agent its argument;
- the attrs and the cause, for the log only.

## Safe and unsafe

An error is safe when its message may be shown. `errs.New`, `errs.Wrap`,
`errs.NewField` and `errs.Field` make safe errors; `errs.Unexpected` makes an
unsafe `internal` one. `errs.Public` gives every surface the code and message to
show: a safe error's own, or `internal` and "Something went wrong." for anything
else, including any error not made by `errs`. So a database error that escapes
unwrapped is still shown as `internal`, never as its text.

## The form of a code

A code is a general code, or a domain, `_` and a kind: `issue_deleted` is about an
issue, and its kind is `deleted`. A general code never begins with a domain and
`_`, so the two cannot be confused, and `errs.Kind` splits a code by the domain list,
never by its ending: `issue_not_deleted` is of kind `not_deleted`.

Each code is a constant of type `errs.Code`, named after it, and is its own
`errors.Is` target: `errors.Is(err, errs.IssueDeleted)`.

## Kinds

A kind says what the client does next. A domain code's kind sets its HTTP status, so a
new code of an existing kind needs nothing outside `codes.go`.

- `invalid`: the request breaks a rule. Fix the input `field` names and send it
  again. 400.
- `not_found`: the record does not exist, or as a general code the server has no
  such path. Check the id; sending it again will not help. 404.
- `deleted`: the record is deleted. Restore it first, or choose another. 409.
- `not_deleted`: the record is live, so there is nothing to restore or purge. 409.
- `exists`: a name, link or relation is already there. Use it, or remove it first.
  409.
- `stale`: the record changed since the caller read it. Read it again and retry with
  what it now holds. 409.
- `cycle`: the change would make a loop. Choose another parent or blocker. 409.
- `chain`: the change would chain duplicates. Point at the original instead. 409.

The other general codes are each their own kind: `forbidden` (403),
`method_not_allowed` (405), `too_large` (413) and `internal` (500) answer a request;
`usage`, `address_in_use` and `upgrade_needed` arise only on the command line.

## Domains

The domains are the records a client names: `issue`, `project`, `person`, `comment`,
`label`, `link` and `relation`. A new kind of record adds its domain to the list in
`codes.go`.

## `invalid` or a domain code

A failure the request alone decides is `invalid`: an empty title, an issue as its own
parent, two links with the same ref in one add. It could be caught before the
database is read.

A failure decided by what is stored is a domain code, naming the record at fault: a
missing parent is `issue_not_found`, a parent loop `issue_cycle`, a deleted project
`project_deleted`. When an input points at that record, the error names it in
`field` whatever its code, as `parent_id` or `project_id`. `field` names the
attribute that points at the record at fault; restoring an issue under a deleted
parent names `parent_id` though the request gave none, so a client can say which
issue to restore first.

## When to add a code

Add a code only when a client would act differently from every code that exists.
Otherwise reuse the nearest one and make the message say more. A code is two lines in
`codes.go`, the constant and its place in `Codes`, and its line in the `errors` spec.
A new kind also needs a status in `errs.Status`, which the API and the pages share;
`TestEveryCodeHasAStatus` fails until it has one.

## Messages

A message is a sentence for a person, ending in a full stop. It names the record ("Issue
4 is deleted."), quotes a name a person gave with `%q`, and says what to do next when
that is not obvious ("restore that first"). It never holds SQL, a file path or a
database error's text; those go in the cause. A program never parses one.

## Wrapping

Below the point where a refusal is decided, wrap with `fmt.Errorf("could not ...,
%w", err)`; the result is `internal` unless it wraps an `*errs.Error`. `errs.Wrap`
gives a safe message while keeping the cause for the log. `errors.Is` matches a code
through any number of wraps, and `errs.CodeOf`, `errs.FieldOf` and `errs.Public`
find the `*errs.Error` the same way.

## Logging

An `internal` error is logged once, at `error`, with its cause and attrs, where it is
handled: the store for its own operations, the HTTP server, the pages and MCP for a
request, the HTTP client for a failure to reach the server. A refusal is routine: the store
logs the write at `info` with its code as the outcome and the field, but never the
message, which may quote what a person wrote.

## How each surface shows an error

- The command line prints `todos: ` and the message, and exits 2 for `usage` and 1
  otherwise. With `--json` it prints `{"error":{"code","message","field"}}`, and for
  a command over several targets adds `errors`, each with its `target`. An `internal`
  message adds where the details are logged.
- The HTTP API answers `{"error":{"code","message","field"}}` with the kind's
  status, and `filter` for an error about one filter of a view.
- MCP answers a tool error holding the same body, so an agent reads the code and the
  field and can correct its call.
- The pages answer a problem section with the kind's status, the field before the
  message ("status: Give the status once, ..."), through `refuse`. The issue in the
  path missing or deleted is the pages' not-found, as no page shows a deleted issue.
