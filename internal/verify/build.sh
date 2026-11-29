#!/bin/sh
# Regenerate internal/verify from out/portgen/verify and list the compile errors.
#   internal/verify/build.sh        build only (out/verify-build.txt)
#   internal/verify/build.sh gen    postgen.py, gendiag.py, fixups.py, fixerrs.py, then build
# Files that do not compile yet carry the verifyport build tag (TAGGED in postgen.py)
# so the rest of the module builds; this builds with the tag.
set -eu
export PATH=/opt/homebrew/bin:$PATH
cd "$(dirname "$0")/../.."
if [ "${1:-}" = gen ]; then
  python3 internal/verify/postgen.py
  python3 internal/verify/gendiag.py
  gofmt -w internal/verify
  python3 internal/verify/fixups.py
  gofmt -w internal/verify
  python3 internal/verify/fixerrs.py
  go run ./tool/portgen/convelide internal/verify
fi
gofmt -w internal/verify
go build -tags verifyport -gcflags=-e ./internal/verify >out/verify-build.txt 2>&1 || true
grep -c '^internal/verify' out/verify-build.txt || true
