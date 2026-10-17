## Context

See proposal.md for the reported sequence. `checkBlockingLoop` walks blocking relations in the existing write transaction, but joins issues and excludes deleted destinations. Its comment explicitly accepts loops introduced by restore, and the relation test currently expects the deleted-path addition to succeed. The main spec forbids blocking loops without defining this deleted-path exception. This change resolves that mismatch by making preserved relationships authoritative for loop prevention.

## Goals / Non-Goals

**Goals:** Reject additions that close a preserved dependency path, before any write, while keeping relation visibility and active blocking independent of that check.

**Non-Goals:** Automatically repair existing loops, change duplicate or parent relationships, or impose new restore failures.

## Decisions

- Traverse `issue_relations` with `kind = 'blocks'` without filtering issue deletion or status. Remove the unnecessary issues join. Keep `UNION` rather than `UNION ALL` so traversal terminates even in databases containing old loops. Both relation spellings already normalize into this check.
- Keep validation inside the existing write transaction before insertion, touching either issue, or recording history. Preserve the existing conflict error contract.
- Check additions rather than reject restores: rejecting restore would leave users unable to recover an issue without first discovering and removing another dependency. Counting preserved edges prevents that state from being created in an initially acyclic graph. Purging an issue removes its edges, so those paths no longer constrain additions.
- Keep live blocker calculation and relation display queries as they are. A deleted or closed issue can constrain graph structure without actively blocking work.

## Risks / Trade-offs

- A hidden dependency may cause a conflict. Retain the conflicting endpoints in the error; the user can restore the hidden issue and remove an obsolete relation, or purge it if appropriate.
- Existing loops remain possible in upgraded databases. Do not discard user relationships automatically. Users can remove a relation with `unrelate`; regression coverage should verify traversal terminates on an existing loop.
- More preserved edges are traversed. Retain the existing recursive query and bound traversal by distinct issue ids; no new graph cache or schema is needed for this personal store.

## Migration Plan

No database migration or data rewrite. Ship the check and regression tests together. Rolling back restores the old acceptance behavior but does not change stored data. This fix prevents new loops from being introduced through deletion and restore; it does not certify old data as acyclic.
