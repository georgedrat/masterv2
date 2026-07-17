# Slice 001 Acceptance Record

## Lock candidate

```text
v2_s001_one_card_full_lifecycle_green
```

## Purpose

Prove that one semantic interaction can travel transparently and truthfully through the complete Vector 2 lifecycle without frontend package dependencies or target-specific engine branches.

## Automated evidence

| Acceptance statement | Evidence | Status |
|---|---|---|
| Default intent parses into stable cards and operations | `internal/intent/parser_test.go` | PASS |
| Focused control patch preserves unrelated multiline source | `TestParseAndFocusedPatch` | PASS |
| Unresolved control blocks execution with precise diagnostics | `TestSlice001FullLifecycle` initial state | PASS |
| Selecting R1 resolves configured meaning and destination | `open_status → status` assertion | PASS |
| Platform state flows `main → status` | workspace lifecycle test | PASS |
| Wait raw edit flows into generated target | `2000 → 3000` target assertion | PASS |
| Target syntax and ordering come from adapter JSON | external MockXML package + compiler | PASS |
| Every generated construct traces to card/operation | trace assertion | PASS |
| Generated fields expose provenance | provenance assertion | PASS |
| Fake raw evidence uses adapter-owned field/status configuration | adapter `results` and `fake_execution` | PASS |
| Normalized operations are PASS/PASS/PASS/FAIL/NOT_RUN | lifecycle test | PASS |
| Card rolls up to FAIL | lifecycle test | PASS |
| Failed assertion leaves actual state UNKNOWN | lifecycle test | PASS |
| Invalid raw text remains saved | invalid-raw test | PASS |
| Waits can be inserted before and after the primary action | `TestAddWaitBeforeAndAfterPrimary` + live API check | PASS |
| Waits can be relocated and removed without rewriting unrelated intent | `TestDeleteAndRelocateOperation` + live API check | PASS |
| Assertions can be inserted and removed as stable semantic operations | live API check + parser round-trip | PASS |
| Additional assertions after required failure normalize to NOT_RUN | adapter-configured blocked-assertion integration check | PASS |
| Result rows identify exact authored targets and expected values | dependency-free browser UI implementation | PASS |
| Last valid visual/compiled model remains available | invalid-raw test | PASS |
| Browser JavaScript passes syntax validation | `node --check assets/web/app.js` during release validation | PASS |
| Engine/runtime source contains no DemoJet or MockXML special case | source boundary scan | PASS |

## API evidence

The live local API path was exercised:

```text
GET  /api/workspace
POST /api/patch     control = R1
POST /api/operation add / relocate / delete
POST /api/run
```

Observed result:

```text
Open Status Page — FAIL
├── annotation          PASS
├── display_control     PASS
├── fixed_wait          PASS
├── display_assertion   FAIL
└── display_assertion   NOT_RUN
```

## UI implementation evidence

Static validation and API integration confirm that the dependency-free browser now exposes:

- ordered card timeline;
- synthetic 20-control bezel;
- explicit before/after wait management;
- full assertion create/update/remove controls;
- visible canonical operation ordering;
- exact assertion labels in results;
- no frontend package dependency.

The original `Vector_2_Slice_001_Preview.png` is retained as the v0.1 historical preview. A revised live screenshot is deferred to the target workstation because container Chromium could not complete reliably in this environment.

## Live target-environment validation

Completed successfully on the target Windows workstation:

1. Extract package on the approved Windows machine.
2. Run `start-vector2.cmd` or build from approved Go.
3. Confirm browser access to `127.0.0.1:8080`.
4. Select R1 and inspect the raw patch.
5. Add a before wait, move it after the action, then remove it.
6. Add, edit, and remove an assertion.
7. Change wait to 3000 ms and confirm target output.
8. Run fake executor and confirm the destination assertion is clearly identified as FAIL and later assertions are NOT_RUN.
9. Restart and confirm authored intent persisted.

The user confirmed assertion add/edit/remove, before/after wait controls, canonical operation ordering, and the deliberately failing fake-result workflow all worked exactly as expected.

## Known limitations

- Draft Syntax v0 parser is intentionally narrow.
- The browser raw editor is a textarea, not a full code editor.
- No card reordering or card creation yet.
- Configuration is validated structurally through Go contracts, not JSON Schema files yet.
- Operational data is file-backed; SQLite is deferred.
- One fake test, platform, adapter, and result scenario are included.
