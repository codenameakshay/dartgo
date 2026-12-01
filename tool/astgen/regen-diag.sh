#!/bin/sh
# Regenerate internal/diagnostic/diagnostic_g.go (the analyzer's diagnostic table),
# internal/parser/diag/mapping_g.go and internal/resolve/diag_g.go from the SDK.
# usage: tool/astgen/regen-diag.sh [--diagnostic-only] [path to the SDK checkout]
set -eu
cd "$(dirname "$0")/../.."
if [ "${1:-}" = --diagnostic-only ]; then
  shift
  sdk=${1:-$HOME/.cache/dartgo/sdk}
  # diaggen also emits parser mappings. Stage those without changing the parser
  # or resolver when updating only the analyzer's diagnostic table.
  tmp=$(mktemp -d)
  trap 'rm -rf "$tmp"' EXIT HUP INT TERM
  mkdir -p "$tmp/internal/parser/diag"
  (cd tool/astgen && dart pub get --offline >/dev/null && dart run bin/diaggen.dart "$sdk" "$tmp")
  cp "$tmp/internal/diagnostic/diagnostic_g.go" internal/diagnostic/diagnostic_g.go
  gofmt -w internal/diagnostic/diagnostic_g.go
  exit
fi
sdk=${1:-$HOME/.cache/dartgo/sdk}
(cd tool/astgen && dart pub get --offline >/dev/null && dart run bin/diaggen.dart "$sdk" ../..)
python3 internal/resolve/gendiag.py
gofmt -w internal/diagnostic internal/parser/diag internal/resolve/diag_g.go
