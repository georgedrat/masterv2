# Vector 2 Public Foundation — Slice 008 v0.8.2

Vector 2 is a dependency-free, configuration-driven semantic test engineering prototype. This public foundation contains only invented demonstration content:

- **DemoJet** synthetic platform
- **MockXML** target adapter
- **MockLegacy** import adapter
- Fake intent, TRF, legacy XML, and run-profile fixtures

No real product configuration, operational paths, credentials, procedures, results, or work data belong in this repository.

## Proven foundation

The green Slice 001–008 sequence proves:

1. one semantic card through intent, compilation, traceability, and results;
2. canonical raw-intent synchronization and last-valid recovery;
3. versioned configuration packages and atomic activation;
4. multi-display synthetic platform state and explicit unknowns;
5. structured target compilation, named slots, and field provenance;
6. run profiles, immutable results, replay, and physical-only TRF discovery;
7. reusable procedures, pinned Call Cards, and invocation-specific results;
8. faithful legacy import, human-led promotion, and reversible migration.

## Dependency-free UI

The application uses:

- Go standard library backend
- plain HTML
- plain CSS
- plain browser JavaScript

It requires no React, Node.js, npm, TypeScript, bundler, CSS framework, or database driver.

## Build and run

Go 1.17 or later:

```text
go test ./...
go build -o vector2.exe ./cmd/vector2
vector2.exe -assets assets -workspace vector2_workspace
```

Then open `http://127.0.0.1:8080`.

On Windows, run `build-and-run.cmd`.

## Browser-only transfer

The `docs/` directory contains:

- `index.html` — GitHub Pages copy portal
- `VECTOR_2_PUBLIC_TRANSFER_PACK.txt` — every project text file in one document
- `build-vector2-public.ps1` — paste-once project reconstruction script
- `TRANSFER_MANIFEST.csv` — path, size, and SHA-256 for every transferred file

See `TRANSFER_GUIDE.md` for the recommended workflow.

## Public/work boundary

Read `PUBLIC_SAFETY_BOUNDARY.md` before publishing or adding new packages. Real platform, adapter, test, execution, and result knowledge must remain in a separate work-controlled location.
