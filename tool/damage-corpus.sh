#!/bin/sh
# Build the damaged-body corpus for the link-mode equivalence gate: the selected
# summary-elements fixtures and testdata/errors, each declaration-level function body
# damaged by tool/damagebodies (deterministic for a seed).
# usage: tool/damage-corpus.sh <new out dir> [seed=1]
set -eu
cd "$(dirname "$0")/.."
repo=$PWD
[ $# -ge 1 ] || { echo "usage: tool/damage-corpus.sh <new out dir> [seed]" >&2; exit 64; }
out=$1
seed=${2:-1}
if [ -e "$out" ] || [ -L "$out" ]; then
  echo "damage-corpus: output already exists: $out" >&2
  exit 1
fi
mkdir -p -- "$(dirname -- "$out")"
mkdir -- "$out"
export PATH="/opt/homebrew/bin:$PATH"
mkdir -p "$repo/out"
DARTGO_SELECT_OUT=$repo/out/elements-selected.txt go test ./internal/cli -run TestElementsSelection -count=1 >/dev/null
# shellcheck disable=SC2046
go run ./tool/damagebodies -seed "$seed" "$out" testdata/errors $(sed 's|^|testdata/fixtures/summary-elements/|' out/elements-selected.txt)
