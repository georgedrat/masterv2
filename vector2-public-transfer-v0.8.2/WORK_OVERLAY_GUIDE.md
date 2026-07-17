# Work-Controlled Overlay Guide

The public source should remain unchanged wherever possible. Add real knowledge only inside a work-controlled copy or private overlay.

Recommended work-only categories:

```text
work-overlay/
├── packages/
│   ├── platforms/
│   ├── adapters/
│   └── run-profiles/
├── tests/
├── procedures/
├── imports/
├── results/
└── environment/
```

The current prototype loads active packages from `assets/configs/`. In a work-controlled copy, approved real packages may replace or extend the fake packages there. Do not copy those packages back into the public repository.

Keep operational output such as `vector2_workspace/`, run evidence, imported sources, and discovered result files out of source control.
