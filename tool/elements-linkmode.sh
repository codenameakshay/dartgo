#!/bin/sh
# Link-mode equivalence: `dartgo elements hash` with --link-mode (function bodies
# skipped) must print exactly what --full-parse prints, over the selected
# summary-elements fixtures and over the damaged-body corpus of tool/damage-corpus.sh.
# usage: tool/elements-linkmode.sh [name-filter]
# Exits 1 on any difference; the differing roots are in out/elements-linkmode.log.
set -eu
# Checks one fixture at a time. If DARTGO_HEAVY (default ~/.cache/dartgo/heavy.sh) names an
# executable lock script, the whole run holds it, so a shared machine runs one heavy job at once.
heavy=${DARTGO_HEAVY:-$HOME/.cache/dartgo/heavy.sh}
if [ -z "${DARTGO_IN_HEAVY:-}" ] && [ -x "$heavy" ]; then
  DARTGO_IN_HEAVY=1 exec "$heavy" "$0" "$@"
fi
cd "$(dirname "$0")/.."
repo=$PWD
filter=${1:-}
export PATH="/opt/homebrew/bin:$PATH"
: "${DARTGO_SDK:=$HOME/fvm/versions/stable/bin/cache/dart-sdk}"
export DARTGO_SDK
mkdir -p out
go build -o out/dartgo-elements ./cmd/dartgo
work=$(mktemp -d "$repo/out/elements-linkmode.XXXXXX")
corpus=$work/damaged
tool/damage-corpus.sh "$corpus" >&2
roots=out/elements-linkmode-roots.txt
{
  sed 's|^|testdata/fixtures/summary-elements/|' out/elements-selected.txt
  for d in "$corpus"/*; do echo "$d"; done
} > "$roots"
if [ -n "$filter" ]; then grep -e "$filter" "$roots" > "$roots.tmp" || true; mv "$roots.tmp" "$roots"; fi
log=out/elements-linkmode.log
: > "$log"
cat > out/elements-linkmode-batch.sh <<'BATCH'
#!/bin/sh
# Compare both parse modes on each root given; one line per root.
for root in "$@"; do
  if ! out/dartgo-elements elements hash "$root" --full-parse > out/lm-full.txt 2> out/lm-full.err; then
    echo "$root: full failed: $(head -1 out/lm-full.err | cut -c1-160)"
  elif ! out/dartgo-elements elements hash "$root" --link-mode > out/lm-link.txt 2> out/lm-link.err; then
    echo "$root: link failed: $(head -1 out/lm-link.err | cut -c1-160)"
  elif cmp -s out/lm-full.txt out/lm-link.txt; then
    echo "$root: same"
  else
    echo "$root: differ $(diff out/lm-full.txt out/lm-link.txt | grep '^>' | cut -f1 | tr '\n' ' ')"
  fi
done
BATCH
xargs -n 50 sh out/elements-linkmode-batch.sh < "$roots" >> "$log" || true
total=$(wc -l < "$roots" | tr -d ' ')
same=$(grep -c ': same$' "$log" || true)
echo "link-mode equivalence: $total roots, $same same, $((total - same)) not"
[ "$same" -eq "$total" ] || { grep -v ': same$' "$log" | head -10; exit 1; }
