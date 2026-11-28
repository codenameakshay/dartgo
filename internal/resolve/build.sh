#!/bin/sh
# Regenerate internal/resolve from out/portgen/resolve and list the compile errors.
#   internal/resolve/build.sh        build only (out/resolve-build.txt)
#   internal/resolve/build.sh gen    postgen.py, gendiag.py, then build
set -eu
export PATH=/opt/homebrew/bin:$PATH
cd "$(dirname "$0")/../.."
if [ "${1:-}" = gen ]; then
  python3 internal/resolve/postgen.py
  python3 internal/resolve/fixcovariant.py
  python3 internal/resolve/gendiag.py
  python3 internal/resolve/genalias.py
  python3 internal/resolve/genslots.py
  gofmt -w internal/resolve
  python3 internal/resolve/fixerrs.py
  go run ./tool/portgen/convelide internal/resolve
fi
gofmt -w internal/resolve
go build -gcflags=-e ./internal/resolve >out/resolve-build.txt 2>&1 || true
grep -c '^internal/resolve' out/resolve-build.txt || true
