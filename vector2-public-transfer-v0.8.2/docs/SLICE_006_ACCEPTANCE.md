# Vector 2 Slice 006 — Acceptance Record

## Candidate lock

```text
v2_s006_run_profiles_results_trf_discovery_candidate_green_0.6.0
```

## Architectural proof

Slice 006 proves two honest evidence paths:

```text
Vector-owned run
→ versioned run profile
→ exact compilation and generated artifact
→ immutable raw evidence
→ adapter-configured normalization
→ trace-linked operations/cards
→ truthful replay

Standalone TRF
→ configured discovery profile
→ immutable artifact/hash
→ adapter-configured physical extraction
→ physical-only report
→ no semantic trace claim
```

## Automated acceptance

- `go test ./...` — green.
- Configuration package resolution and hashing — green.
- Run-profile package validation — green.
- Unknown adapter/fixture/result-format rejection — covered by configuration validation.
- Intent synchronization regression — green.
- Multi-display platform regression — green.
- Structured compilation and Translation Inspector regression — green.
- Failure run profile — `FAIL`, exact failed assertion, later `NOT_RUN`, actual state `unknown`.
- Pass run profile — complete `PASS`.
- Persisted run bundle — generated artifact, compilation, run record, raw result, normalized result.
- Raw-evidence and configuration hashes — present.
- Replay events — present for every semantic operation.
- Seeded TRF discovery — two artifacts found.
- Standalone TRF normalization — one `PASS`, one `FAIL`.
- TRF reports — `physical_only`, `semantic_trace_available: false`.
- Run and scan HTTP APIs — green.
- JavaScript syntax check — green.
- Runtime configuration-boundary scan — green.
- Linux amd64 build — green.
- Windows amd64 static build — green.
- Packaged executable smoke test — green.

## Windows live validation

1. Run the intentional-failure profile and confirm full semantic `FAIL` reporting.
2. Run the all-pass profile and confirm full semantic `PASS` reporting.
3. Scan the TRF inbox and confirm PASS/FAIL physical-only reports.
4. Confirm the generated immutable files under `vector2_workspace/runs`.
5. Confirm `external-reports/latest-scan.json` exists.

The milestone remains candidate green until this workflow passes on the target Windows workstation.
