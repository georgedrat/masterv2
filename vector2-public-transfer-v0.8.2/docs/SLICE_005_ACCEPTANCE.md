# Vector 2 Slice 005 — Acceptance Record

## Candidate milestone

`v2_s005_structured_compilation_translation_inspector_candidate_green_0.5.0`

## Automated evidence

- All Go tests pass.
- Slice 001–004 regressions remain green.
- Card-local, effective, and complete compilation scopes are fixture-proven.
- Nested trace chain is proven: display command → command envelope → card wrapper.
- Named `command` slot is proven between configured surrounding fields.
- Configuration-only slot movement is proven without engine rebuild.
- Invalid child slots produce `UNKNOWN_CHILD_SLOT` and preserve the last active adapter.
- Provenance includes semantic field, platform binding, card/test context, and adapter default sources.
- Every trace and generated field has a target line range.
- Runtime boundary scan finds no DemoJet or MockXML special case in engine code.
- Linux and Windows amd64 builds succeed with CGO disabled.

## Required live Windows validation

1. Compare Card-local, Effective, and Complete artifact lenses.
2. Confirm the structured tree exposes `operations` and `command` named slots.
3. Select a semantic operation and verify target highlighting.
4. Follow provenance source and target links.
5. Move the `command` slot through adapter configuration and activate it.
6. Enter an unknown child slot and confirm safe rejection.
7. Restore the baseline and rerun the fake executor.

## Green condition

The milestone becomes green after the packaged Windows executable passes the live workflow above without requiring frontend packages or an executable rebuild for configuration changes.
