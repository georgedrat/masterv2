# Slice 002 Acceptance Record

## Lock candidate

```text
v2_s002_canonical_intent_synchronization_candidate_green_0.2.0
```

## Purpose

Prove that raw intent remains the sole authored truth during valid, semantically invalid, syntactically invalid, repaired, and restarted states—without losing text or allowing stale visual state to overwrite it.

## Automated evidence

| Acceptance statement | Evidence | Status |
|---|---|---|
| Slice 001 end-to-end lifecycle remains green | `TestSlice002RetainsSlice001FullLifecycle` | PASS |
| Invalid raw text is saved exactly | `TestInvalidRawPreservesLastValidModel` | PASS |
| Invalid raw uses the last-valid semantic and compiled model | same test | PASS |
| Structured editing is marked unavailable while syntax is invalid | workspace document projection | PASS |
| Last-valid snapshot is persisted separately | workspace snapshot implementation | PASS |
| Restart with invalid canonical source succeeds | `TestInvalidCanonicalSourceSurvivesRestartWithLastValidVisualSnapshot` | PASS |
| Restart does not overwrite invalid canonical text | same test | PASS |
| Restart restores last-valid target compilation | same test | PASS |
| Parseable semantic errors render the current model | `TestParseableSemanticFindingUsesCurrentModelNotStaleSnapshot` | PASS |
| Parseable semantic errors remain visually editable | workspace projection `structured_edits_enabled=true` | PASS |
| Focused preview does not mutate source | `TestFocusedPatchPreviewAndApplyAreAtomic` | PASS |
| Multi-field focused edits apply atomically | same test | PASS |
| Focused edits flow through target compilation | same test | PASS |
| Stale preview hashes are rejected | same test | PASS |
| Reviewable before/after changes are produced | `TestPreviewFieldPatchesIsAtomicAndReviewable` | PASS |
| Invalid source blocks structured patch preview | `TestPreviewFieldPatchesRejectsInvalidCanonicalSource` | PASS |
| Repairing invalid raw source fully resynchronizes cards and target output | `TestRepairingInvalidRawResynchronizesAllViews` | PASS |
| Browser JavaScript passes syntax validation | `node --check assets/web/app.js` | PASS |
| Dependency-free browser render shows stale-state banner without runtime errors | Playwright isolated render + `Vector_2_Slice_002_Invalid_Raw_State.png` | PASS |
| Synthetic R1 click opens focused before/after patch preview without runtime errors | Playwright isolated render + `Vector_2_Slice_002_Patch_Preview.png` | PASS |
| All Go packages pass tests | `go test ./...` | PASS |

## Live target-environment gate

1. Run the included Windows executable.
2. Click R1 and verify a focused patch preview appears before the source changes.
3. Change multiple card fields and verify one atomic preview lists each changed field.
4. Create an incomplete raw field and save it.
5. Confirm invalid text remains visible and saved.
6. Confirm timeline/display/semantic/target views are labeled stale and structured editing is disabled.
7. Restart Vector without repairing the file.
8. Confirm invalid text and last-valid visuals both recover.
9. Repair syntax and confirm complete resynchronization.
10. Enter a parseable invalid control such as R9 and confirm the current model updates while run is blocked.
11. Use a diagnostic line link to focus the raw editor at the affected line.

## Known limitations

- Raw editing uses a browser textarea rather than a full code editor.
- Parser recovery retains the last complete semantic model rather than rendering a partial mixed model.
- Structural operation add/delete/relocate actions do not yet use the same preview modal as field patches.
- No source-control integration or multi-user concurrency is included.
- The last-valid snapshot is file-backed operational recovery, not a revision-history system.
