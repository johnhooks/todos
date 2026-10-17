## 1. Dependency validation

- [x] 1.1 Update the deleted-path relation test to expect a conflict and change `checkBlockingLoop` to traverse all preserved blocking edges using deduplicated recursion; verify both `blocks` and `blocked_by` reject the loop and remove the comment accepting restore-created loops.
- [x] 1.2 Add store regression coverage for deletion, rejected addition and restore; verify restored relations form only the original chain, deleted blockers remain inactive, and rejection changes neither issue timestamps nor history.
- [x] 1.3 Cover closed intermediate issues, allowed additions without a return path, paths removed by purge, and termination when legacy data contains a loop; verify the relation tests pass without weakening existing live-endpoint and non-blocking-relation checks.

## 2. Integration and validation

- [x] 2.1 Add a CLI regression for the delete, relate, restore sequence using an isolated database; verify the reverse dependency returns a conflict and restored issue detail shows only the original relationships.
- [x] 2.2 Run `make check` and `openspec validate fix-dependency-loops --strict`; verify formatting, lint, race-enabled tests and spec validation pass, then mark the roadmap entry done.
