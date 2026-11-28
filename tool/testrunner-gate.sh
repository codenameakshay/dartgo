#!/usr/bin/env bash
# Compare `dartgo test` with stock `flutter test` and enforce a runtime budget.
#
#   tool/testrunner-gate.sh <package dir> [flutter test arguments...]
#
# Extra arguments (a test directory, --exclude-tags golden, ...) go to both
# tools. The compile-error check only runs without extra arguments.
#
# Environment:
#   STOCK_EVENTS   reuse this `flutter test --file-reporter json:` file as the stock baseline
#   STOCK_EXIT     stock's exit code for STOCK_EVENTS (default: 0 if its done event succeeded, else 1)
#   RUNS           correctness runs (default 3)
#   SPEED_RUNS     speed runs per side, alternating (default 3; 0 skips the speed gate)
#   SPEED_TARGET   median wall seconds allowed for dartgo test (default 35; 0 reports only)
#   JOBS           value for -j on both tools (default 4; range 1..4)
#   KEEP           set to keep the work directory
set -uo pipefail

pkg=${1:?usage: testrunner-gate.sh <package dir> [flutter test arguments...]}
shift
extra=("$@")
pkg=$(cd "$pkg" && pwd)
repo=$(cd "$(dirname "$0")/.." && pwd)
RUNS=${RUNS:-3}
SPEED_RUNS=${SPEED_RUNS:-3}
SPEED_TARGET=${SPEED_TARGET:-35}
JOBS=${JOBS:-4}
is_uint() { [[ "$1" =~ ^[0-9]+$ ]]; }
if ! is_uint "$RUNS" || (( RUNS < 1 )); then
  echo "GATE FAIL: RUNS must be an integer >= 1"; exit 2
fi
if ! is_uint "$SPEED_RUNS"; then
  echo "GATE FAIL: SPEED_RUNS must be a non-negative integer"; exit 2
fi
if ! is_uint "$JOBS" || (( JOBS < 1 || JOBS > 4 )); then
  echo "GATE FAIL: JOBS must be an integer in 1..4"; exit 2
fi
if ! [[ "$SPEED_TARGET" =~ ^[0-9]+([.][0-9]+)?$ ]]; then
  echo "GATE FAIL: SPEED_TARGET must be a non-negative number"; exit 2
fi
jobs_flag=(-j "$JOBS")

work=$(mktemp -d /tmp/testrunner-gate.XXXXXX) || { echo "GATE FAIL: could not create work directory"; exit 1; }
[[ -z "${KEEP:-}" ]] && trap 'rm -rf "$work"' EXIT
fail=0
bad() { echo "GATE FAIL: $*"; fail=1; }

echo "== build"
(cd "$repo" && go build -o "$work/dartgo" ./cmd/dartgo) || { echo "GATE FAIL: build"; exit 1; }
dg="$work/dartgo"

cd "$pkg" || exit 1
echo "== package $pkg"
echo "load average at start: $(uptime | sed 's/.*load averages*: //')"

stock="${STOCK_EVENTS:-}"
stock_exit_explicit=0
if [[ -n "$stock" ]]; then
  if [[ ! -s "$stock" ]]; then echo "GATE FAIL: STOCK_EVENTS is missing or empty"; exit 1; fi
  if [[ -n "${STOCK_EXIT:-}" ]]; then
    stock_exit=$STOCK_EXIT
    stock_exit_explicit=1
  else
    stock_done=$(tail -n 1 "$stock")
    if [[ "$stock_done" == *'"type":"done"'* && "$stock_done" == *'"success":true'* ]]; then
      stock_exit=0
    elif [[ "$stock_done" == *'"type":"done"'* && "$stock_done" == *'"success":false'* ]]; then
      stock_exit=1
    else
      echo "GATE FAIL: reused STOCK_EVENTS has no terminal done event; set STOCK_EXIT explicitly"; exit 1
    fi
  fi
else
  echo "== stock baseline (flutter test --no-pub)"
  stock="$work/stock.jsonl"
  flutter test --no-pub "${jobs_flag[@]}" ${extra[@]+"${extra[@]}"} --file-reporter "json:$stock" > "$work/stock.out" 2>&1
  stock_exit=$?
  if [[ $stock_exit -eq 137 || $stock_exit -eq 9 ]]; then
    echo "GATE FAIL: stock baseline was killed (possible OOM, exit $stock_exit)"; exit 1
  fi
fi
if ! is_uint "$stock_exit" || (( stock_exit > 255 )); then
  echo "GATE FAIL: STOCK_EXIT must be an integer in 0..255"; exit 2
fi
if ! "$dg" test-normalize "$stock" > "$work/stock.raw"; then
  echo "GATE FAIL: could not normalize stock events"; exit 1
fi
grep -v '^$' "$work/stock.raw" | sort > "$work/stock.norm"
if [[ ! -s "$work/stock.norm" ]] && ! grep -q '"type":"done"' "$stock"; then
  echo "GATE FAIL: empty stock results without a final done event"; exit 1
fi
if [[ -n "${STOCK_EVENTS:-}" && ! -s "$work/stock.norm" && $stock_exit_explicit -eq 0 ]]; then
  echo "GATE FAIL: empty reused stock results require STOCK_EXIT explicitly"; exit 1
fi
echo "stock: $(wc -l < "$work/stock.norm" | tr -d ' ') tests, $(grep -vc $'\tsuccess\t' "$work/stock.norm") not success, exit $stock_exit"

echo "== correctness: $RUNS runs vs stock"
for i in $(seq "$RUNS"); do
  "$dg" test --no-pub "${jobs_flag[@]}" ${extra[@]+"${extra[@]}"} --dartgo-results "$work/run$i.res" > "$work/run$i.out" 2> "$work/run$i.err"
  code=$?
  if [[ $code -eq 137 || $code -eq 9 ]]; then
    echo "GATE FAIL: correctness run $i was killed (possible OOM, exit $code)"; exit 1
  fi
  if [[ ! -f "$work/run$i.res" ]]; then
    bad "run $i did not write results"
    continue
  fi
  if [[ ! -s "$work/run$i.res" ]]; then
    bad "run $i wrote an empty results file"
    continue
  fi
  if grep -q '[^[:space:]]' "$work/run$i.res"; then
    sort "$work/run$i.res" > "$work/run$i.norm"
  elif [[ -s "$work/stock.norm" ]]; then
    bad "run $i has no test results but stock does"
    continue
  else
    : > "$work/run$i.norm"
  fi
  tail -1 "$work/run$i.out"
  if [[ $code -ne $stock_exit ]]; then
    bad "run $i exit $code, stock exit $stock_exit"
  fi
  if diff "$work/stock.norm" "$work/run$i.norm" > "$work/run$i.diff"; then
    echo "run $i: identical to stock ($(wc -l < "$work/run$i.norm" | tr -d ' ') tests), exit $code"
  else
    bad "run $i differs from stock:"; head -20 "$work/run$i.diff"
  fi
done

if [[ ${#extra[@]} -eq 0 ]]; then
echo "== compile error exits 1"
copy="$work/pkgcopy"
mkdir -p "$copy"
if ! rsync -a --exclude='/.git/' --include='/build/' --include='/build/unit_test_assets/***' --exclude='/build/*' "$pkg"/ "$copy"/; then
  echo "GATE FAIL: could not prepare compile-error package copy"; exit 1
fi
if [[ ! -d "$copy/test" ]]; then echo "GATE FAIL: package copy has no test directory"; exit 1; fi
victim=$(find "$copy/test" -type f -name '*_test.dart' -print -quit)
if [[ -z "$victim" || ! -f "$victim" ]]; then echo "GATE FAIL: no test file available for compile-error check"; exit 1; fi
if ! printf '\nint broken = ;\n' >> "$victim"; then
  echo "GATE FAIL: could not inject compile error"; exit 1
fi
(cd "$copy" && "$dg" test --no-pub "${jobs_flag[@]}" > "$work/ce.out" 2> "$work/ce.err")
code=$?
if [[ $code -eq 137 || $code -eq 9 ]]; then
  echo "GATE FAIL: compile-error check was killed (possible OOM, exit $code)"; exit 1
fi
if [[ $code -ne 1 ]]; then bad "compile error: exit $code, expected 1"
elif ! grep -q 'Error:' "$work/ce.out" "$work/ce.err"; then bad "compile error: no compiler message"
elif grep -q 'running [0-9]* test files' "$work/ce.err"; then bad "compile error: testers started"
else echo "ok: exit $code with compiler message"; grep -h -m1 'Error:' "$work/ce.out" "$work/ce.err"; fi
fi

if [[ "$SPEED_RUNS" -gt 0 ]]; then
  echo "== speed: $SPEED_RUNS runs each, alternating"
  printf '%-8s %-4s %8s %8s %8s  %s\n' tool run wall user+sys 'cpu/wall' loadavg
  speed_ok=1
  for i in $(seq "$SPEED_RUNS"); do
    for side in stock dartgo; do
      la=$(uptime | sed 's/.*load averages*: //' | awk '{print $1}')
      if [[ $side == stock ]]; then
        /usr/bin/time -p -o "$work/t" flutter test --no-pub "${jobs_flag[@]}" ${extra[@]+"${extra[@]}"} > /dev/null 2>&1
      else
        /usr/bin/time -p -o "$work/t" "$dg" test --no-pub "${jobs_flag[@]}" ${extra[@]+"${extra[@]}"} > /dev/null 2>&1
      fi
      code=$?
      if [[ $code -eq 137 || $code -eq 9 ]]; then
        echo "GATE FAIL: $side speed run $i was killed (possible OOM, exit $code)"; exit 1
      fi
      if [[ $code -ne $stock_exit ]]; then
        bad "$side speed run $i exited $code, stock baseline exit $stock_exit"
        speed_ok=0
        break 2
      fi
      read -r wall user sys < <(awk '/^real/{r=$2} /^user/{u=$2} /^sys/{s=$2} END{print r, u, s}' "$work/t")
      if [[ -z "$wall" || -z "$user" || -z "$sys" ]]; then
        bad "$side speed run $i produced incomplete timing data"
        speed_ok=0
        break 2
      fi
      cpu=$(awk -v u="$user" -v s="$sys" 'BEGIN{print u+s}')
      printf '%-8s %-4s %8.1f %8.1f %8.1f  %s\n' "$side" "$i" "$wall" "$cpu" "$(awk -v c="$cpu" -v w="$wall" 'BEGIN{print c/w}')" "$la"
      echo "$wall $cpu" >> "$work/speed.$side"
    done
  done
  if [[ $speed_ok -eq 1 ]]; then
    for side in stock dartgo; do
      mw=$(awk '{print $1}' "$work/speed.$side" | sort -n | awk '{a[NR]=$1} END{print a[int((NR+1)/2)]}')
      mc=$(awk '{print $2}' "$work/speed.$side" | sort -n | awk '{a[NR]=$1} END{print a[int((NR+1)/2)]}')
      echo "median $side: wall ${mw}s cpu ${mc}s"
      eval "med_$side=$mw"
    done
    if [[ "$SPEED_TARGET" != 0 ]] && awk -v m="$med_dartgo" -v t="$SPEED_TARGET" 'BEGIN{exit !(m>t)}'; then
      bad "median wall ${med_dartgo}s exceeds target ${SPEED_TARGET}s"
    fi
  fi
fi

if [[ $fail -eq 0 ]]; then echo "GATE PASS"; else echo "GATE FAILED"; fi
exit $fail
