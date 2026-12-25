---
format: https://specscore.org/feature-specification
status: Implementing
---

# Feature: Competition scheduling authority

> [SpecsCore.**Studio**](https://specscore.studio): | [Explore](https://specscore.studio/app/github.com/sneat-co/togethered/spec/features/competition-scheduling-authority?op=explore) | [Edit](https://specscore.studio/app/github.com/sneat-co/togethered/spec/features/competition-scheduling-authority?op=edit) | [Ask question](https://specscore.studio/app/github.com/sneat-co/togethered/spec/features/competition-scheduling-authority?op=ask) | [Request change](https://specscore.studio/app/github.com/sneat-co/togethered/spec/features/competition-scheduling-authority?op=request-change) |
**Status:** Implementing
**Source Ideas:** —

## Summary

Provide Togethered-owned durable, idempotent schedule negotiation requests and trusted confirmation evidence for Competios.

## Problem

Competios owns contest lifecycle, but Togethered owns availability negotiation.
An external scheduling request may be retried after either service restarts, and
a browser must never be able to turn a self-asserted availability claim into a
confirmed contest time. The two services therefore need one durable authority
boundary, rather than a direct client callback or a host-owned scheduling rule.

## Behavior

Togethered persists a scheduling request keyed by the Competios command ID.
The same command and immutable payload return the same Togethered request ID;
reusing the command with a changed competition, contest, window, or deadline
fails closed.

Both request creation and agreement capture require a host-wired server
authority. Agreement evidence contains the Togethered request ID plus the
exact `(commandID, competitionID, contestID, startsAt)` tuple and an opaque
server-verifiable proof. No browser identity, session, role, or claim is part
of this contract. Competios may confirm a schedule only after Togethered has
persisted a verified agreement for that same tuple.

## Acceptance Criteria

- A repeated identical scheduling command returns the original request ID, and
  changed command payload reuse is rejected.
- A request or agreement rejected by the host's trusted authority is not
  persisted.
- A confirmation for another command, competition, contest, request, or time
  is rejected, including a time outside the stored window.
- Competios can verify an already-recorded confirmation without receiving or
  trusting browser claims.

## Open Questions

None at this time.

---
*This document follows the https://specscore.org/feature-specification*
