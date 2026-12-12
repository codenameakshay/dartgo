#!/usr/bin/env bash
# Compare dartgo with the stock Flutter/Dart commands on one project.
# usage: tool/bench-public.sh <label> <package dir>
# Needs: dartgo and flutter on PATH, and GNU time at /usr/bin/time (Linux).
# It deletes ~/.dartServer, the analysis server's cache, to time a cold flutter analyze.
# The numbers in docs/benchmarks.md come from this script.
# Appends one JSON line per measurement to $RESULTS (default results.jsonl) and keeps raw
# outputs under out/<label>/.
# dartgo format and analyze keep caches (v0.5.0+). The paired runs time them with
# DARTGO_NO_CACHE=1, as a CI job without a restored cache sees them; then one "fill" run
# writes the cache and the "cached-N" runs time unchanged repeats. DARTGO_NO_DAEMON=1
# keeps the resident analyze worker from outliving a run and skewing later ones.
set -uo pipefail
export DARTGO_NO_DAEMON=1
unset DARTGO_NO_CACHE DARTGO_FORMAT_CACHE DARTGO_RESULT_CACHE
tmp_caches=()
trap '((${#tmp_caches[@]})) && rm -rf "${tmp_caches[@]}"' EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
base=$PWD
label=$1
case $label in
  ''|.|..|*/*|*\"*|*\\*|*$'\n'*|*$'\r'*) echo "invalid label: $label" >&2; exit 2 ;;
esac
dir=$(cd "$2" && pwd) || exit 1
results=${RESULTS:-$base/results.jsonl}
[[ $results = /* ]] || results=$base/$results
out=$base/out/$label
runs=${RUNS:-5}
rm -rf "$out" && mkdir -p "$out" || exit 1
start_line=0
if [ -f "$results" ]; then
  if [ -s "$results" ] && [ -n "$(tail -c 1 "$results")" ]; then
    printf '\n' >>"$results" || exit 1
  fi
  start_line=$(wc -l < "$results") || exit 1
fi
cd "$dir" || exit 1

# measure <name> <cmd...>: runs the command, prints "<seconds> <peak MB> <exit>".
measure() {
  local name=$1 secs kb; shift
  /usr/bin/time -f '%e %M' -o "$out/$name.time" timeout --signal=TERM --kill-after=15s "${COMMAND_TIMEOUT:-600}s" "$@" >"$out/$name.stdout" 2>"$out/$name.stderr"
  local code=$?
  read -r secs kb < <(tail -n 1 "$out/$name.time" 2>/dev/null) || true
  secs=${secs:-0}; kb=${kb:-0}
  awk -v s="$secs" -v kb="$kb" -v c="$code" 'BEGIN {printf "%s %.3f %s\n", s, kb/1024, c}'
}

record() { # tool command run seconds mb exit
  printf '{"project":"%s","tool":"%s","command":"%s","run":"%s","seconds":%s,"peak_mb":%s,"exit":%s}\n' \
    "$label" "$1" "$2" "$3" "$4" "$5" "$6" >>"$results"
}

flutter pub get >"$out/pub-get.stdout" 2>"$out/pub-get.stderr" || { echo "$label: pub get failed" >&2; exit 1; }

# --- format: check mode, the way CI runs it.
for i in $(seq 0 "$runs"); do
  read -r s m c < <(measure "format-dart-$i" dart format --output=none --set-exit-if-changed .)
  [ "$i" -gt 0 ] && record dart format "$i" "$s" "$m" "$c"
  read -r s m c < <(DARTGO_NO_CACHE=1 measure "format-dartgo-$i" dartgo format --output=none --set-exit-if-changed .)
  [ "$i" -gt 0 ] && record dartgo format "$i" "$s" "$m" "$c"
done
# cached <command> <args...>: one fill run that writes dartgo's cache, then $runs repeats.
cached() {
  local cmd=$1 cache i; shift
  cache=$(mktemp -d) || exit 1
  tmp_caches+=("$cache")
  read -r s m c < <(XDG_CACHE_HOME=$cache measure "$cmd-dartgo-fill" dartgo "$cmd" "$@")
  record dartgo "$cmd" fill "$s" "$m" "$c"
  for i in $(seq 1 "$runs"); do
    read -r s m c < <(XDG_CACHE_HOME=$cache measure "$cmd-dartgo-cached-$i" dartgo "$cmd" "$@")
    record dartgo "$cmd" "cached-$i" "$s" "$m" "$c"
  done
  rm -rf "$cache"
}
cached format --output=none --set-exit-if-changed .
# --- analyze: cold flutter (empty analyzer cache), warm flutter, dartgo.
rm -rf ~/.dartServer
read -r s m c < <(measure analyze-flutter-cold flutter analyze --no-pub)
record flutter analyze cold "$s" "$m" "$c"
# The analysis server's cache keeps filling for a few runs after the cold one: warm it
# up before measuring warm runs, or they land mid-warm-up.
for i in $(seq 1 "${ANALYZE_WARMUPS:-3}"); do flutter analyze --no-pub >/dev/null 2>&1 || true; done
for i in $(seq 1 "$runs"); do
  read -r s m c < <(measure "analyze-flutter-$i" flutter analyze --no-pub)
  record flutter analyze "$i" "$s" "$m" "$c"
  read -r s m c < <(DARTGO_NO_CACHE=1 measure "analyze-dartgo-$i" dartgo analyze --no-pub)
  record dartgo analyze "$i" "$s" "$m" "$c"
done
cached analyze --no-pub
# --- test: only when the package has tests. Same -j for both.
if [ -d test ] && find test -type f -name '*_test.dart' -print -quit | grep -q .; then
  j=${TEST_J:-$(( $(nproc) / 2 ))}
  [ "$j" -lt 1 ] && j=1
  for i in $(seq 1 "${TEST_RUNS:-3}"); do
    read -r s m c < <(measure "test-flutter-$i" flutter test --no-pub -j "$j" --file-reporter "json:$out/test-flutter-$i.json")
    record flutter test "$i" "$s" "$m" "$c"
    read -r s m c < <(measure "test-dartgo-$i" dartgo test --no-pub -j "$j" --file-reporter "json:$out/test-dartgo-$i.json")
    record dartgo test "$i" "$s" "$m" "$c"
  done
fi

# Compare every captured run, both streams and exit codes. Raw diffs retain
# timing/progress/order differences; normalized test events are an extra check.
python3 - "$out" "$label" "$results" "$base" "$start_line" <<'PYCOMPARE' || exit 1
import pathlib, sys, difflib, json
out, label, base = pathlib.Path(sys.argv[1]), sys.argv[2], pathlib.Path(sys.argv[4])
for f in sorted(out.glob('*-dartgo-*.stderr')):
    for line in f.read_text(errors='replace').splitlines():
        if 'handing' in line:
            with (base/'handoffs.txt').open('a') as log:
                log.write(f'{label} {f.name}: {line}\n')
for command, stock in [('format','dart'),('analyze','flutter'),('test','flutter')]:
    for f in sorted(out.glob(f'{command}-dartgo-*.stdout')):
        run=f.stem.split('-',2)[2]          # 3, fill or cached-3
        srun=run.removeprefix('cached-')     # cached runs compare with stock run 3
        if srun=='fill': srun='1'
        for stream in ('stdout','stderr'):
            a=out/f'{command}-{stock}-{srun}.{stream}'
            b=f.with_suffix('.'+stream)
            if not a.exists():
                with (base/'diffs.txt').open('a') as log:
                    log.write(f'{label} {command} run {run}: missing stock {stream} ({a.name})\n')
                continue
            delta=''.join(difflib.unified_diff(
                a.read_text(errors='replace').splitlines(True),
                b.read_text(errors='replace').splitlines(True),
                fromfile=a.name,tofile=b.name))
            dest=out/f'{command}-{run}.{stream}.diff'
            dest.write_text(delta)
            if delta:
                with (base/'diffs.txt').open('a') as log:
                    log.write(f'{label} {command} run {run}: {stream} differs (out/{label}/{dest.name})\n')
lines=[l for l in pathlib.Path(sys.argv[3]).read_text().split('\n')[int(sys.argv[5]):] if l.strip()]
rows=[json.loads(l) for l in lines]
for r in rows:
    if r['project']!=label or r['tool']!='dartgo': continue
    srun=str(r['run']).removeprefix('cached-')
    if srun=='fill': srun='1'
    other=next((x for x in rows if x['project']==label and x['command']==r['command'] and str(x['run'])==srun and x['tool']!='dartgo'), None)
    if other is None:
        with (base/'diffs.txt').open('a') as log:
            log.write(f"{label} {r['command']} run {r['run']}: missing stock exit row (expected run {srun})\n")
        continue
    if r['exit']!=other['exit']:
        with (base/'diffs.txt').open('a') as log:
            log.write(f"{label} {r['command']} run {r['run']}: exit differs: stock={other['exit']} dartgo={r['exit']}\n")
PYCOMPARE
for i in $(seq 1 "${TEST_RUNS:-3}"); do
  [ ! -f "$out/test-flutter-$i.json" ] && [ ! -f "$out/test-dartgo-$i.json" ] && continue
  if [ ! -f "$out/test-flutter-$i.json" ] || [ ! -f "$out/test-dartgo-$i.json" ]; then
    echo "$label test run $i: missing reporter json" >>"$base/diffs.txt"
    continue
  fi
  if dartgo test-normalize "$out/test-flutter-$i.json" >"$out/test-flutter-$i.norm" 2>"$out/test-flutter-$i.norm.stderr" &&
     dartgo test-normalize "$out/test-dartgo-$i.json" >"$out/test-dartgo-$i.norm" 2>"$out/test-dartgo-$i.norm.stderr"; then
    diff -u "$out/test-flutter-$i.norm" "$out/test-dartgo-$i.norm" >"$out/test-$i.diff" ||
      echo "$label test run $i: normalized results differ (out/$label/test-$i.diff)" >>"$base/diffs.txt"
  else
    echo "$label test run $i: normalization failed; inspect raw reporter events" >>"$base/diffs.txt"
  fi
done
echo "$label done"
