# Vector 2 Slice 003 — Acceptance Record

## Candidate milestone

```text
v2_s003_versioned_configuration_registry_candidate_green_0.3.0
```

## Automated evidence

The retained test suite proves:

- all packages load through one generic registry;
- package descriptors and package contents agree on ID, version, and schema version;
- strict package schemas reject unknown fields;
- dependencies resolve in deterministic order;
- missing dependencies, dependency-version mismatches, and cycles are rejected;
- packages and the aggregate configuration set receive SHA-256 identities;
- platform labels/screens/transitions can change through configuration only;
- adapter target syntax can change through configuration only;
- invalid transitions return package/file/object/field diagnostics;
- an invalid candidate cannot replace the active registry;
- valid runtime activation reanalyzes the semantic model and recompiles the target;
- compile records pin all active package versions and hashes;
- baseline restoration returns configuration and target output to shipped values;
- Slice 001 full lifecycle and Slice 002 synchronization behavior remain green;
- server APIs expose package source, validation, activation, reload, and reset;
- no DemoJet, MockXML, or target-tag branches exist in runtime engine code.

Run:

```text
go test ./...
```

## Live Windows validation

1. Start with `start-vector2.cmd`.
2. Open **Configuration Registry**.
3. Confirm resolution order:
   `core-operations → core-cards → demojet → mockxml`.
4. Select `demojet`; change R2 label `CONFIG` to `SYSTEMS`; validate and activate.
5. Close the registry and confirm synthetic R2 reads `SYSTEMS`.
6. Select `mockxml`; change root tag to `VECTOR_MOCK_PROCEDURE_V2`; validate and activate.
7. Confirm the complete target artifact uses the new root tag.
8. Create an invalid `demojet` transition to `missing-screen`; validate.
9. Confirm exact `UNKNOWN_TRANSITION` evidence and that the active display model remains unchanged.
10. Add an unknown top-level JSON field; confirm strict schema rejection.
11. Change package content version without changing the descriptor; confirm identity mismatch rejection.
12. Select **Restore Baseline** and confirm the original display label and target root return.
13. Select R1 and run the fake executor to confirm earlier slices remain operational.

## Green condition

The milestone becomes green after the above behavior is confirmed on the target Windows workstation.
