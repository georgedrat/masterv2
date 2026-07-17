# Vector 2 Slice 004 — Acceptance Record

**Candidate:** v0.4.0  
**Lock target:** `v2_s004_platform_state_synthetic_display_green`

## Automated evidence

- `go test ./...` passes.
- Linux and Windows amd64 builds succeed with `CGO_ENABLED=0` for Windows.
- Runtime boundary scan finds no DemoJet, MockXML, or target-tag special cases in non-test engine code.
- The packaged Linux executable starts and serves a valid workspace projection.
- The packaged workspace contains four displays and three cards.
- Alpha/Main/R1 propagates Alpha→Status, Beta→Mode, and Gamma→Alert while Delta remains unknown.
- Initial knowledge classifications preserve assumed, verified, known, and unknown as distinct values.
- Changing the earlier card to Alpha/Main/R2 invalidates the downstream card that requires Status.
- The partial Diagnostics screen remains modeled and maturity-labeled.
- An unresolved partial control produces unknown state and a warning rather than an invented destination.
- Adding a screen, transition, and cross-display effect through a candidate platform package requires no engine change.
- An invalid cross-display effect is rejected with `UNKNOWN_EFFECT_DISPLAY`.
- Slice 001 lifecycle, Slice 002 synchronization, and Slice 003 registry tests remain green.

## Manual Windows gate

1. Run `start-vector2.cmd`.
2. Inspect all four display tabs before and after **Open Status Page**.
3. Confirm Beta and passive Gamma change from configuration-defined effects.
4. Confirm Delta remains visibly unknown.
5. Change the first action to R2 and verify the downstream Details card becomes invalid.
6. Restore R1 and verify full synchronization returns.
7. Change the Details action to R3 and inspect the partial Diagnostics screen and maturity badges.
8. Run the fake executor and confirm the deliberate assertion failure remains truthful.
9. Open Configuration Registry, make a valid platform-only display change, activate it, and restore baseline.

The milestone is **candidate green** until this manual Windows gate passes.
