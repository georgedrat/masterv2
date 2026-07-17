# Vector 2 Slice 007 — Acceptance Record

**Version:** 0.7.0  
**Candidate lock:** `v2_s007_reusable_procedures_call_cards_candidate_green`

## Purpose

Prove safe reusable-procedure extraction, conservative state contracts, pinned Call Cards, transparent call compilation, repeated invocation identities, invocation-specific result hierarchy, and reversible refactoring.

## Automated evidence

The retained suite verifies:

1. Four contiguous interaction cards extract into one `.v2p` procedure.
2. The root test becomes Test Definition + pinned Call Card.
3. The contract requires `display.alpha=main`, ensures the computed final states, and preserves untouched displays.
4. Generated XML contains `PROCEDURE_CALL`, exact revision, and four invoked interaction containers.
5. Effective generated IDs contain the invocation identity.
6. Duplicating the Call Card produces a second invocation without copying the definition.
7. The all-pass run produces overall `PASS` and two distinct call result trees.
8. Revision mismatch blocks execution with a precise diagnostic.
9. Undo survives process restart and restores the original five-card root document.
10. All Slice 001–006 regressions remain green.

## Live Windows validation

1. Start Vector with `start-vector2.cmd`.
2. Select the checkboxes on all four interaction cards.
3. Choose **Extract Selected** and keep **Create linked procedure and replace selection with Call Card**.
4. Confirm the root timeline contains Test Definition and one Call Card.
5. Confirm the procedure library shows `procedure-status-details-cycle@1.0.0` and its state contract.
6. Open the Call Card and confirm the inline four-card invoked timeline and pinned invocation ID.
7. Open **mockxml Target → Complete artifact** and confirm one `PROCEDURE_CALL` contains four `INTERACTION_CONTAINER` structures.
8. Choose **Add Another Invocation**. Confirm two Call Cards have different invocation IDs.
9. Run **Mock Local · All Pass**. Confirm overall `PASS` and two separate call invocation result trees.
10. In Raw Intent, change one call revision from `1.0.0` to `2.0.0`. Confirm Vector blocks execution and identifies the unavailable pin. Restore `1.0.0`.
11. Choose **Undo**. Confirm the original four interaction cards return and the extracted procedure disappears.
12. Restart after another extraction and confirm Undo remains available.

The milestone becomes fully green after successful live Windows validation.
