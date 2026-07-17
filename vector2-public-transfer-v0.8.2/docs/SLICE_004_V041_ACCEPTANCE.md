# Vector 2 Slice 004 v0.4.1 Acceptance Record

## Correction under test

Live Windows testing of v0.4.0 exposed a repairability defect in the synthetic display workflow:

- Selecting a timeline card always forced the display phase to **After selected card**.
- The After view correctly disabled display-control authoring, but the authored control was also not highlighted.
- After intentionally invalidating a downstream card, returning to the earlier card therefore appeared to lock all controls and lose the selected action.

The semantic model and canonical intent remained correct. The defect was in browser interaction state and presentation.

## Corrected behavior

1. Selecting a different timeline card preserves the user's current **Before/After** phase.
2. The authored display control remains highlighted in read-only views.
3. The After view explicitly states that it is read-only and directs the user to **Before selected card** for editing.
4. When a downstream card's authored source screen differs from the propagated input state, Vector explains the input-state mismatch and directs the user to repair the earlier card or source-screen intent.
5. Invalid downstream state still blocks execution but never blocks repair of the earlier valid card.

## Automated evidence

- All Slice 001–004 Go tests pass.
- Static browser-contract regression verifies that timeline selection no longer forces `displayPhase = "after"`.
- Static browser-contract regression verifies authored-control highlighting is independent of editability.
- Runtime boundary scan remains green: no DemoJet or MockXML special cases exist in engine/runtime code.
- Linux and statically linked Windows builds pass.

## Live Windows test

1. Select **Open Status Page**.
2. Select **Before selected card**.
3. Change R1 to **R2 — CONFIG** and apply the focused patch.
4. Select **Open Status Details** and confirm the downstream input-state mismatch.
5. Return to **Open Status Page**.
6. Confirm the view remains **Before selected card**, R2 is highlighted, and controls are available.
7. Select **R1 — STATUS** and apply the focused patch.
8. Confirm the downstream card becomes valid again.
9. Select **After selected card** and confirm R1 remains highlighted while controls are read-only and the explanatory notice is visible.

## Candidate lock

`v2_s004_platform_state_synthetic_display_green_0.4.1`
