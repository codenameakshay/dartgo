#!/bin/sh
# Regenerate internal/diagnostic/diagnostic_g.go (the analyzer's diagnostic table),
# internal/parser/diag/mapping_g.go and internal/resolve/diag_g.go from the SDK.
# usage: tool/astgen/regen-diag.sh [path to the SDK checkout]
set -eu
cd "$(dirname "$0")/../.."
sdk=${1:-$HOME/.cache/dartgo/sdk}
export PATH=/opt/homebrew/bin:$PATH
(cd tool/astgen && dart pub get --offline >/dev/null && dart run bin/diaggen.dart "$sdk" ../..)
python3 internal/resolve/gendiag.py
gofmt -w internal/diagnostic internal/parser/diag internal/resolve/diag_g.go
