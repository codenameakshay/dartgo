#!/usr/bin/env bash
# Run a command and record wall time, CPU time and peak resident memory of its
# whole process tree.
#
#   tool/measure.sh <result file> -- <command> [args...]
#
# The result file gets one line: wall=<s> user=<s> sys=<s> cpu=<s> peak_rss_mb=<MB> exit=<code>.
# The command's own output goes to this script's stdout and stderr. Peak memory
# is the largest sum of RSS over the tree, sampled twice a second.
set -uo pipefail

out=${1:?usage: measure.sh <result file> -- <command> [args...]}
shift
[[ ${1:-} == -- ]] && shift
[[ $# -gt 0 ]] || { echo "measure.sh: no command" >&2; exit 2; }

tf=$(mktemp /tmp/measure.XXXXXX)
/usr/bin/time -p -o "$tf" "$@" &
pid=$!
peak=0
while kill -0 "$pid" 2>/dev/null; do
  kb=$(ps -axo pid=,ppid=,rss= | awk -v root="$pid" '
    { parent[$1] = $2; rss[$1] = $3 }
    END {
      for (p in parent) {
        q = p
        while (q != "" && q != 0) {
          if (q == root) { sum += rss[p]; break }
          q = parent[q]
        }
      }
      print sum + 0
    }')
  (( kb > peak )) && peak=$kb
  sleep 0.5
done
wait "$pid"
code=$?
read -r wall user sys < <(awk '/^real/{r=$2} /^user/{u=$2} /^sys/{s=$2} END{print r, u, s}' "$tf")
rm -f "$tf"
printf 'wall=%s user=%s sys=%s cpu=%s peak_rss_mb=%d exit=%d\n' "$wall" "$user" "$sys" \
  "$(awk -v u="$user" -v s="$sys" 'BEGIN{printf "%.2f", u+s}')" $(( peak / 1024 )) "$code" > "$out"
exit "$code"
