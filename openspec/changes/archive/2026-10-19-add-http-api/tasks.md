## 1. Store

- [x] 1.1 Make `DeleteComment` and `RestoreComment` return the comment, updating `Service` and the store's tests; verify `go test ./internal/store` passes
- [x] 1.2 Add `store.ViaOf` and `store.ReasonOf`, reading what `WithVia` and `WithReason` put on a context; verify with a test that each returns what was set and an empty string when nothing was

## 2. The API's JSON

- [x] 2.1 Write the API's types in `internal/httpapi` for every record the routes return, with conversions both ways; verify a test that fills every field of each store record and expects it unchanged after JSON and back
- [x] 2.2 Write the request body decoder: 1 MiB limit, unknown and repeated keys and wrong types refused naming the key, an optional patch type telling absent, null and a value apart, and null refused for fields that cannot be cleared; verify the Unsupported edit, Repeated key, Wrong JSON type, Clearing with null and Null for a required field scenarios
- [x] 2.3 Write the path id parser; verify the Id in another form scenario and `01`, `-1`, `1e1` and a number past `int64` all refused naming `id`

## 3. The server

- [x] 3.1 Write the routes the `http-api` spec lists over `store.Service`, with views read by `query.ParseView`, other query parameters refused, each write's `via` and `reason` put on its context, and writes answering with the record; verify one success and one refusal per route through `httptest` against a real store, and the Two filters, Issue history through a view, Adding an issue, Deleting a comment, Purging an issue, Label name with a slash and both entry point scenarios
- [x] 3.2 Add the error shape, 405 for a known path's other methods, 404 for an unknown path, and internal errors logged with their cause but answered without it; verify the Unknown path, Wrong method, Store rules apply and Internal failure scenarios for every path
- [x] 3.3 Add `GET /healthz` and the request log; verify the Healthy scenario, a 500 when the database cannot be read, and the Logged request scenario
- [x] 3.4 Add `todos serve` with `--addr`, refusing a host that is not loopback before opening anything, timeouts, and a shutdown on interrupt or termination; verify the Default address, Address that is not loopback and Stopped by a signal scenarios, and that `todos serve --help` creates nothing

## 4. The client

- [x] 4.1 Write `httpapi.Client` implementing `store.Service`, sending each write's `via` and `reason`, turning error bodies into `errs.Error` and a server's internal error into one wrapping `httpapi.ErrServer`; verify a contract test running the same operations against `*store.Store` and against the client over a server, expecting the same records and errors
- [x] 4.2 Make `app.open` build the client when `TODOS_SERVER` is set, refusing an address that is not `http` or `https`, or `http` to a host that is not loopback, and report a server's internal error as in the server's log; verify the Command against a server, Plain HTTP to another machine, Internal failure on the server and Server not reachable scenarios, and that help and `--version` contact no server
- [x] 4.3 Run the command line's tests again against a server started over each test's database; verify every scenario passes both ways

- [x] 4.4 Split `store.Service` into one interface per kind of record, embedded in `Service`, and have the command line's helpers take only the piece they use; verify `go vet` and the tests pass, locally and against a server

## 5. Wrap up

- [x] 5.1 List `todos serve`, `TODOS_SERVER` and the routes in `README.md`, and mark the change on `docs/roadmap.md`; verify both read correctly
- [x] 5.2 Run `make check` and `make fuzz`; verify both pass
