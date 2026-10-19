# Testing

What tests are for in this project, and how to tell whether one earns its place.

## The goal

Tests catch regressions in behaviour that matters: what the specs promise, the rules
that protect the data, and what a person or a script reads, such as output, exit
codes, JSON field names and error codes. Coverage is not a goal. A line no test
reaches is fine when breaking it would be harmless or obvious.

## Integration tests first

The default test runs a package through its public surface, against real
dependencies:

- the store through its methods, on a real SQLite file;
- the command line through `app.run`, as a person runs it, on a real database, and
  again against a server in `make check`;
- the HTTP API through `ServeHTTP` or `httptest`, over a real store.

## Real where it is ours, fakes at the edge

What the project owns runs for real: SQLite, the store and our own server in the
process. The store's rules live in SQL, so a fake store would pass where the real one
fails.

What it does not own is faked at the boundary when it is slow, flaky, costs money,
needs credentials or cannot be made to fail on demand. That covers GitHub and Linear
for refreshing links, and GitHub for sign-in. A fake HTTP API is an `httptest.Server`
playing the service's side, so our client still builds its requests, sends its
credentials and reads the answers and errors. The clock goes through the hooks that
exist (`store.SetClock`, the command line's `now`), and a failure the real thing
cannot produce on demand comes from wrapping it, as a store whose reads fail.

No mock library that scripts which calls happen in what order: that pins the
implementation and breaks on refactors without catching bugs.

## Unit and end-to-end tests have to earn it

A unit test of an internal function is worth it when the function is a parser or a
rule with many edge cases that read more clearly as a table than through the
package's surface: link parsing, path ids, view decoding and compiling, text rules.
Otherwise test the behaviour through the surface. A test of a helper breaks when the
code is refactored and catches nothing the integration test would miss.

An end-to-end test, meaning the built binary as a process, a real network or a
deploy, has to catch something an in-process test cannot. None does today.

## One test per behaviour

Test a behaviour once, in the layer that owns it.

- Store rules are tested in the store. The command line tests what it adds: flags,
  output, exit codes and messages. The API tests what it adds: the wire format,
  status and error codes, strict bodies and request protection. Neither tests a
  store rule again.
- A second test of the same behaviour from another angle is upkeep, not safety. When
  two tests fail on the same breakage and nothing else, keep the clearer one.
- A table holds one row per distinct path or boundary, not one per example input.
- Do not test the standard library or a dependency, such as slog's level names,
  cobra's flag errors or Go's cross-origin rules. Test once that our code uses them.

## Every test must be able to fail

A test earns its place by catching a plausible regression that nothing else catches.
To check one, break the behaviour it names on a copy of the code and run the suite.
If it still passes, fix the test or delete it. The usual ways a test cannot fail:

- its data already looks like the result, such as folding a string that is already
  folded, or ties SQLite returns in order anyway;
- it compares in a form that hides the bug: `fmt.Sprint` and JSON both make an
  `int64` and a `float64` look the same;
- the error path satisfies the assertion, as `errs.CodeOf(nil)` returns `internal`;
- it relies on a setting that has no effect, such as `TZ` once `time.Local` is loaded.

## Spec scenarios set the floor

Every scenario in `openspec/specs` has a test that fails when the scenario breaks,
and the test carries the scenario's name. A task's verify step names the scenario or
behaviour a test proves. It does not mean writing a new test when one already proves
it.

## Fuzzing and the contract test

- Fuzz targets are for parsers of untrusted input: links and views. Failing inputs
  saved under `testdata` stay as regression cases. A fuzz target that cannot fail is
  removed.
- `TestServicesAgree` runs the same steps against the store and the HTTP client and
  compares Go values. It is the one check of the client against the store; other
  client tests check only what the wire adds.

## Running

Run `make check` before committing, with the test cache on (see `AGENTS.md`). Run
`make fuzz` after changing link parsing or views.
