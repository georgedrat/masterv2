# Configuration Boundary Check

## Engine-owned generic mechanisms

- package registry loading and validation;
- draft-intent parsing and focused source patching;
- stable semantic cards, operations, annotations, and state;
- platform graph lookup and state propagation;
- generic field-source resolution;
- structured generated constructs;
- generic XML renderer;
- trace map and field provenance;
- configured JSON-result extraction and normalization;
- status rollup;
- HTTP/JSON workspace API;
- file-backed authored and operational repositories.

## Configuration-owned facts

### Platform package

- DemoJet name and version;
- display names and layouts;
- twenty bezel positions;
- screen IDs and titles;
- R1/R2/B5 labels;
- semantic actions;
- transitions;
- assertable elements and values.

### Adapter package

- MockXML name and capabilities;
- target root and construct tags;
- target field names and order;
- semantic-field and platform-binding mappings;
- card wrapper mapping;
- result collection and field names;
- tool-status normalization;
- fake executor statuses, messages, and timing.

### Workspace defaults

- starting intent filename;
- selected adapter ID.

## Enforcement result

The runtime source under `internal/` and `cmd/` contains no DemoJet or MockXML special-case branch. Fixture-specific names appear only in configuration and tests that verify those fixtures.

## Slice 002 additions

Slice 002 adds only generic mechanisms:

- persisted last-successfully-parsed source snapshots;
- explicit synchronized/current-with-findings/stale workspace states;
- source hashing and optimistic concurrency checks;
- atomic multi-field focused patch previews;
- restart recovery from invalid canonical intent.

No DemoJet, MockXML, display ID, target tag, or tool-specific result field was introduced into runtime engine code.

## Slice 005 additions

Slice 005 adds only generic mechanisms:

- document-level mapped fields;
- structured target constructs with named slots;
- configurable operation wrappers;
- configurable content order mixing fields and slots;
- card-local, effective, and full compilation scopes;
- source/target line ranges for traces and field provenance;
- synchronized translation-inspector projections.

MockXML owns the `COMMAND_ENVELOPE`, `command` slot, surrounding field order, wrapper defaults, tags, and mapped values. None is hardcoded in engine or server runtime source.

## Slice 008 additions

Slice 008 adds only generic mechanisms:

- bounded XML tree parsing;
- adapter-declared root, collection, step, composite, operation, and field mappings;
- immutable source snapshots and hashes;
- physical-step provenance and unknown-field preservation;
- candidate grouping and human-confirmed promotion;
- reversible source-level promotion patches;
- migration comparison projections.

MockLegacy owns every physical tag (`COMMENT_STEP`, `COMMAND_STEP`, `COMMAND_UNTIL_STEP`), XML path, composite definition, target construct, result behavior, and fake execution profile. These values do not appear as runtime engine branches.
