# Slice 008 Acceptance — Imported Atomic Migration

## Candidate lock

`v2_s008_imported_atomic_migration_candidate_green_0.8.0`

## Automated evidence

The automated suite proves:

- all Slice 001–007 regressions remain green;
- the adapter registry accepts bounded import declarations;
- physical tags, field paths, and composite structure are configuration-owned;
- the seeded legacy procedure imports as four atomic cards and one physical composite;
- all five physical steps are mapped while unknown fields remain preserved;
- the exact legacy source is copied into an immutable migration snapshot;
- the imported atomic timeline compiles and runs before promotion;
- a contiguous imported range becomes a human-reviewable candidate;
- promotion replaces only that range with one native card;
- promoted card and operation provenance points back to imported cards/operations;
- original physical XML and regenerated target output remain inspectable together;
- a mixed native/imported timeline runs successfully;
- promotion undo survives application restart;
- JavaScript syntax, Linux build, static Windows build, and runtime configuration-boundary scan pass.

## Live Windows validation

### 1. Import immutable source

Open **Migration Workspace** and import:

```text
demo-legacy-procedure.xml
adapter: mocklegacy
```

Confirm:

- physical fidelity is 100%;
- 5/5 steps are mapped;
- 1 physical composite is reported;
- at least three unknown legacy fields are preserved;
- source hash, importer version, and immutable snapshot path are visible.

### 2. Inspect physical granularity

The timeline must contain:

1. Imported Comment — atomic
2. Imported Display Command — atomic
3. Imported Delay — atomic
4. Imported Assertion — atomic
5. Imported Command Until — composite

Open each card and inspect its original fragment and preserved unknown fields. The composite must remain one card containing two recovered operations.

### 3. Execute before promotion

Choose **Mock Legacy · All Pass** and run it.

Confirm:

- overall result is `PASS`;
- five imported card results exist;
- the physical composite has distinct command and assertion operation evidence;
- the result remains linked through generated target constructs and raw evidence.

### 4. Build a candidate interaction

On each of the first four imported cards, click the full-width **Select for migration** control. Confirm:

- each selected card changes to **✓ Selected for migration**;
- the timeline guide reports `4 contiguous imported cards selected`;
- the Migration Workspace reports the same count and says it is ready;
- **Create Candidate Interaction** becomes enabled.

Then choose **Create Candidate Interaction**.

Confirm the candidate shows:

- original COMMENT/COMMAND/DELAY/ASSERT fragments;
- ordered recovered operations;
- one primary display action;
- wait and assertion roles;
- `human_confirmation_required` status.

Change the interaction name if desired and confirm promotion.

### 5. Inspect promoted intent and provenance

The timeline should become:

```text
Test Definition
Open Status Page — native promoted interaction
Imported Command Until — imported composite
```

Confirm:

- the promoted card is labeled `PROMOTED`;
- card-level `migration.derived_from` is visible in raw intent;
- every promoted operation includes `derived_from` provenance;
- original physical XML and regenerated `NATIVE_INTERACTION` output appear side by side.

### 6. Execute mixed maturity

Run **Mock Legacy · All Pass** again.

Confirm the native promoted card and remaining imported composite both report `PASS`.

### 7. Restart-safe undo

Close Vector while the promotion exists, restart it, and confirm **Undo Promotion** remains enabled. Undo the promotion and verify all five original imported cards return while the immutable migration source record remains.

## Green criterion

Slice 008 v0.8.1 becomes green only after the complete live Windows workflow, including visible card selection, succeeds.
