# Browser-to-Workstation Transfer Guide

This repository is designed for environments where source text may be viewed in a browser and copied into a local project, while downloads, package installation, or administrative access may be difficult.

## Option A — GitHub Pages copy portal

1. Upload this repository to a safe hosting location.
2. Enable GitHub Pages from the repository `docs/` folder.
3. Open the generated Pages site from the work computer.
4. Search for a file and choose **Copy file**.
5. Paste it into the matching local path.

The portal is a single dependency-free HTML page and makes no external network calls after loading.

## Option B — Paste-once PowerShell builder

1. Open `docs/build-vector2-public.ps1` in the browser using a raw-text view.
2. Copy all text.
3. Paste it into an approved PowerShell editor or console.
4. The script creates a `vector2-public` folder under the current directory.
5. It verifies every file against its embedded SHA-256 hash.

If local policy prevents PowerShell scripts, use Option C.

## Option C — One text transfer pack

1. Open `docs/VECTOR_2_PUBLIC_TRANSFER_PACK.txt` in raw view.
2. Search for a path marker:

```text
===== BEGIN FILE: internal/engine/workspace.go =====
```

3. Copy the content between its BEGIN and END markers.
4. Save it to the matching local path.
5. Verify hashes with `docs/TRANSFER_MANIFEST.csv` where practical.

## Build after transfer

```text
go test ./...
go build -o vector2.exe ./cmd/vector2
vector2.exe -assets assets -workspace vector2_workspace
```

Or double-click `build-and-run.cmd`.
