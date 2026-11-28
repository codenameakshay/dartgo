#!/bin/sh
# Idempotence check of the Go formatter (the gate for the formatter port).
# usage: tool/format-idem.sh <80|120> <root>...
# Formats every .dart file below each root with `dartgo fmtref` semantics (language
# version 3.13, the given page width), formats the output again and requires the same
# bytes. Files that fail to format or use the short style (// @dart= below 3.7) are not
# counted. Prints `root: N files, K not idempotent` plus up to 5 paths per root.
# Exit 0 only when every root has no non-idempotent file.
set -eu
cd "$(dirname "$0")/.."
[ $# -ge 2 ] && { [ "$1" = 80 ] || [ "$1" = 120 ]; } || { echo "usage: tool/format-idem.sh <80|120> <root>..." >&2; exit 64; }
width=$1
shift
mkdir -p out
go build -o out/dartgo ./cmd/dartgo
rc=0
for root in "$@"; do
  out/dartgo fmtref idem "$root" "$width" || rc=1
done
exit $rc
