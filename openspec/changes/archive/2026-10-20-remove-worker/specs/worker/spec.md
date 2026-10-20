## REMOVED Requirements

### Requirement: One workspace per deployment
**Reason**: The Worker is removed; the Go server is the only implementation.
**Migration**: None. `todos serve` holds the list in one SQLite file (`http-api`). The Worker's code stays in git history.

### Requirement: Schema migrations
**Reason**: The Worker is removed.
**Migration**: None. The Go store's schema upgrades are in `todo-store`.

### Requirement: Health endpoint
**Reason**: The Worker is removed.
**Migration**: None. `GET /healthz` is in `http-api`.

### Requirement: Error shape
**Reason**: The Worker is removed. Its four codes were already behind the Go app's.
**Migration**: None. The error shape is in `http-api`, and the codes in `errors`.

### Requirement: Ported writes
**Reason**: The Worker is removed.
**Migration**: None. The writes are in `todo-store`, `issue-links`, `issue-relations`, `projects`, `labels` and `history`.

### Requirement: Case ignored for ASCII letters
**Reason**: The Worker is removed.
**Migration**: None. The Go store ignores case for letters of any script, as `todo-store`, `projects`, `labels` and `list-query` describe.

### Requirement: HTTP API
**Reason**: The Worker is removed.
**Migration**: None. The routes are in `http-api`.

### Requirement: Lists take a view
**Reason**: The Worker is removed.
**Migration**: None. Views are in `list-query`, and `?view=` in `http-api`.

### Requirement: Days in the configured time zone
**Reason**: The Worker is removed.
**Migration**: None. The Go store uses the machine's local calendar, as `todo-store` describes.

### Requirement: RPC inputs
**Reason**: The Worker is removed, and the Go app has no RPC of its own.
**Migration**: None. Strict request bodies are in `http-api`.

### Requirement: Ported reads
**Reason**: The Worker is removed.
**Migration**: None. The reads are in `todo-store`, `issue-links`, `issue-relations`, `projects` and `labels`.

### Requirement: Home directory for paths
**Reason**: The Worker is removed.
**Migration**: None. The Go store reads a `~/` path under the owner's home directory, as `issue-links` describes.
