#!/usr/bin/env sh
set -eu
cd "$(dirname "$0")/.."
mkdir -p dist
go test ./...
node --check assets/web/app.js
if grep -RniE 'demojet|mockxml|mocklegacy|VECTOR_MOCK|INTERACTION_CONTAINER|DISPLAY_COMMAND|LEGACY_PROCEDURE|COMMENT_STEP|COMMAND_UNTIL_STEP' internal cmd --exclude='*_test.go'; then
  echo "Target/platform/import special case found in runtime code."
  exit 1
fi
go build -o dist/vector2-slice008-linux-amd64 ./cmd/vector2
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o dist/vector2-slice008-windows-amd64.exe ./cmd/vector2
printf '\nSlice 008 acceptance tests and cross-platform builds passed.\n'
