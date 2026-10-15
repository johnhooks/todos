## 1. Migration

- [x] 1.1 Add migration 0004 rebuilding links and labels with AUTOINCREMENT; verify version 3 upgrade preserves rows, cached state, assignments, constraints and indexes, and reopening is a no-op.
- [x] 1.2 Add regression tests for link removal, issue purge and direct label deletion; verify new IDs exceed removed IDs on fresh and upgraded databases.

## 2. Integration

- [x] 2.1 Add the roadmap entry and update the pending relations migration to 0005, preserving the expanded ID requirement; verify both changes with strict OpenSpec validation.
- [x] 2.2 Run `mise exec go@1.27.2 -- make check` and `git diff --check`; verify both pass.
