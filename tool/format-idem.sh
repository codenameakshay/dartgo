#!/bin/sh
# Idempotence check of the Go formatter against the official dart_style.
# usage: tool/format-idem.sh [80|120] <root>...
# Formats every .dart file below each root (language version 3.13, page width 80 and 120
# unless one is given), formats the output again, and does the same with dart_style
# (oracle/bin/format.dart idem). A file whose second pass changes it is `bad`. The check
# fails for every file where dartgo and dart_style disagree about that, so a file that is
# not idempotent in both (testdata/errors/cr_only.dart) is a known property of dart_style
# and not a failure. Files that fail to format or use the short style (// @dart= below
# 3.7) are not compared.
# Prints `root (width): N files compared, K not idempotent (dart_style: J), D differ`
# plus up to 5 paths per root. Exit 0 only when no file differs.
set -eu
cd "$(dirname "$0")/.."
widths="80 120"
case "${1:-}" in 80|120) widths=$1; shift ;; esac
[ $# -ge 1 ] || { echo "usage: tool/format-idem.sh [80|120] <root>..." >&2; exit 64; }
mkdir -p out
oracle=out/oracle-format
[ "$oracle" -nt oracle/bin/format.dart ] || (cd oracle && dart pub get --offline >/dev/null && dart compile exe bin/format.dart -o "../$oracle" >/dev/null)
go build -o out/dartgo ./cmd/dartgo
rc=0
for width in $widths; do
  for root in "$@"; do
    out/dartgo fmtref idemlist "$root" "$width" > out/idem-go.txt
    "$oracle" idem "$root" "$width" > out/idem-dart.txt
    awk -F'\t' -v root="$root" -v width="$width" '
      NR == FNR { go[$1] = $2; next }
      ($1 in go) {
        n++
        if (go[$1] == "bad") k++
        if ($2 == "bad") j++
        if (go[$1] != $2) { d++; if (d <= 5) shown = shown "  " $1 " (dartgo " go[$1] ", dart_style " $2 ")\n" }
      }
      END {
        printf "%s (%s): %d files compared, %d not idempotent (dart_style: %d), %d differ\n%s", root, width, n, k, j, d, shown
        exit d > 0
      }' out/idem-go.txt out/idem-dart.txt || rc=1
  done
done
exit $rc
