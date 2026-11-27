#!/usr/bin/env bash
# Proof that dartgo-test matches stock `flutter test` on a package and is faster.
#
#   tool/testrunner-gate.sh <package dir>
#
# Environment:
#   STOCK_EVENTS   reuse this `flutter test --file-reporter json:` file as the stock baseline
#   STOCK_EXIT     stock's exit code for STOCK_EVENTS (default: 0 if its done event succeeded, else 1)
#   RUNS           correctness runs (default 3)
#   SPEED_RUNS     speed runs per side, alternating (default 3; 0 skips the speed gate)
#   SPEED_TARGET   median wall seconds allowed for dartgo-test (default 35; 0 reports only)
#   JOBS           value for -j (default: the runner's default)
#   KEEP           set to keep the work directory
set -uo pipefail

pkg=${1:?usage: testrunner-gate.sh <package dir>}
pkg=$(cd "$pkg" && pwd)
repo=$(cd "$(dirname "$0")/.." && pwd)
RUNS=${RUNS:-3}
SPEED_RUNS=${SPEED_RUNS:-3}
SPEED_TARGET=${SPEED_TARGET:-35}
jobs_flag=()
[[ -n "${JOBS:-}" ]] && jobs_flag=(-j "$JOBS")

work=$(mktemp -d /tmp/testrunner-gate.XXXXXX)
[[ -z "${KEEP:-}" ]] && trap 'rm -rf "$work"' EXIT
fail=0
bad() { echo "GATE FAIL: $*"; fail=1; }

echo "== build"
(cd "$repo" && go build -o "$work/dartgo-test" ./cmd/dartgo-test) || { echo "GATE FAIL: build"; exit 1; }
dgt="$work/dartgo-test"

cd "$pkg" || exit 1
echo "== package $pkg"
echo "load average at start: $(uptime | sed 's/.*load averages*: //')"

stock="${STOCK_EVENTS:-}"
if [[ -n "$stock" ]]; then
  if [[ -n "${STOCK_EXIT:-}" ]]; then stock_exit=$STOCK_EXIT
  elif tail -1 "$stock" | grep -q '"success":true'; then stock_exit=0
  else stock_exit=1; fi
else
  echo "== stock baseline (flutter test --no-pub)"
  stock="$work/stock.jsonl"
  flutter test --no-pub --file-reporter "json:$stock" > "$work/stock.out" 2>&1
  stock_exit=$?
fi
"$dgt" normalize "$stock" | grep -v '^$' | sort > "$work/stock.norm"
echo "stock: $(wc -l < "$work/stock.norm" | tr -d ' ') tests, $(grep -vc $'\tsuccess\t' "$work/stock.norm") not success, exit $stock_exit"

echo "== correctness: $RUNS runs vs stock"
for i in $(seq "$RUNS"); do
  "$dgt" ${jobs_flag[@]+"${jobs_flag[@]}"} --results "$work/run$i.res" > "$work/run$i.out" 2> "$work/run$i.err"
  code=$?
  grep -v '^$' "$work/run$i.res" | sort > "$work/run$i.norm"
  tail -1 "$work/run$i.out"
  if [[ $code -ne 0 && $stock_exit -eq 0 ]] || [[ $code -eq 0 && $stock_exit -ne 0 ]]; then
    bad "run $i exit $code, stock exit $stock_exit"
  fi
  if diff "$work/stock.norm" "$work/run$i.norm" > "$work/run$i.diff"; then
    echo "run $i: identical to stock ($(wc -l < "$work/run$i.norm" | tr -d ' ') tests), exit $code"
  else
    bad "run $i differs from stock:"; head -20 "$work/run$i.diff"
  fi
done

echo "== compile error exits nonzero"
copy="$work/pkgcopy"
mkdir -p "$copy"
rsync -a --include='/build/' --include='/build/unit_test_assets/***' --exclude='/build/*' "$pkg"/ "$copy"/
victim=$(find "$copy/test" -name '*_test.dart' | sort | head -1)
printf '\nint broken = ;\n' >> "$victim"
(cd "$copy" && perl -e 'alarm 300; exec @ARGV' "$dgt" > "$work/ce.out" 2> "$work/ce.err")
code=$?
if [[ $code -eq 0 || $code -eq 142 ]]; then bad "compile error: exit $code"
elif ! grep -q 'Error:' "$work/ce.out" "$work/ce.err"; then bad "compile error: no compiler message"
elif grep -q 'running [0-9]* test files' "$work/ce.err"; then bad "compile error: testers started"
else echo "ok: exit $code with compiler message"; grep -h -m1 'Error:' "$work/ce.out" "$work/ce.err"; fi

if [[ "$SPEED_RUNS" -gt 0 ]]; then
  echo "== speed: $SPEED_RUNS runs each, alternating"
  printf '%-8s %-4s %8s %8s %8s  %s\n' tool run wall user+sys 'cpu/wall' loadavg
  for i in $(seq "$SPEED_RUNS"); do
    for side in stock dartgo; do
      la=$(uptime | sed 's/.*load averages*: //' | awk '{print $1}')
      if [[ $side == stock ]]; then
        /usr/bin/time -p -o "$work/t" flutter test --no-pub > /dev/null 2>&1
      else
        /usr/bin/time -p -o "$work/t" "$dgt" ${jobs_flag[@]+"${jobs_flag[@]}"} > /dev/null 2>&1
      fi
      read -r wall user sys < <(awk '/^real/{r=$2} /^user/{u=$2} /^sys/{s=$2} END{print r, u, s}' "$work/t")
      cpu=$(awk -v u="$user" -v s="$sys" 'BEGIN{print u+s}')
      printf '%-8s %-4s %8.1f %8.1f %8.1f  %s\n' "$side" "$i" "$wall" "$cpu" "$(awk -v c="$cpu" -v w="$wall" 'BEGIN{print c/w}')" "$la"
      echo "$wall $cpu" >> "$work/speed.$side"
    done
  done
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

if [[ $fail -eq 0 ]]; then echo "GATE PASS"; else echo "GATE FAILED"; fi
exit $fail
