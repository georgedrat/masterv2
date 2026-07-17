# Vector 2 Slice 008 v0.8.1 — Selection Repair Acceptance

## Purpose

Prove that imported-card selection is visible, valid HTML, understandable, contiguous, and usable before candidate creation.

## Live Windows validation

1. Open **Migration Workspace** and import `demo-legacy-procedure.xml`.
2. Return to the timeline. Every imported card must show a full-width **Select for migration** control beneath it.
3. Select the first four imported cards. Each control must change to **✓ Selected for migration**.
4. Confirm the timeline guide and Migration Workspace both report `4 contiguous imported cards selected`.
5. Confirm **Create Candidate Interaction** is enabled.
6. Clear the selection and confirm the count returns to zero and candidate creation is disabled.
7. Select cards 1 and 3 only. Confirm Vector reports that the selection must be contiguous and candidate creation stays disabled.
8. Select cards 1 through 4 again, create the candidate, promote it, run the mixed-maturity procedure, and undo promotion.

## Green criterion

The user can discover and complete imported-card selection without hidden controls or instructions outside the application.
