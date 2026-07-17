# Vector 2 Slice 008 v0.8.2 Acceptance

## Purpose

Connect the imported-card selection area and the lower migration record into one guided workflow.

## Automated acceptance

- The UI includes a persistent migration task bar.
- Opening Migration Workspace focuses the import/migration record region.
- Completing import focuses the imported card timeline.
- The task bar exposes direct navigation to imported cards and the migration record.
- Selected-card count and contiguous-selection readiness remain visible while scrolling.
- Candidate creation is available from the task bar only when the selected range is valid.
- Slice 001–008 engine and server regressions pass.
- JavaScript syntax validation passes.
- Runtime configuration-boundary scan passes.
- Linux and static Windows builds pass.

## Live Windows check

1. Open Migration Workspace. Vector should move to the migration import/record area.
2. Import `demo-legacy-procedure.xml`. Vector should move to the imported cards.
3. Select the first four imported cards.
4. Confirm the sticky task bar remains visible and reports `4 cards selected` and candidate readiness.
5. Use `Go to migration record`, then `Go to imported cards`.
6. Choose `Create Candidate Interaction` from the sticky task bar.
7. Confirm the normal candidate review and promotion flow remains unchanged.
