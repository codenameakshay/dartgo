#!/usr/bin/env bash
# Run a command and record wall time, CPU time and peak resident memory of its
# whole process tree.
#
#   tool/measure.sh <result file> -- <command> [args...]
#
# The result file gets one line: wall=<s> user=<s> sys=<s> cpu=<s>
# peak_rss_mb=<MB> compiler_rss_mb=<MB> tester_rss_mb=<MB> load=<1 min average
# at start> exit=<code>. The command's own output goes to this script's stdout
# and stderr. The peaks are the largest sums of RSS over the tree, sampled
# twice a second: all processes, the frontend servers, and the flutter_tester
# processes.
set -uo pipefail

out=${1:?usage: measure.sh <result file> -- <command> [args...]}
shift
[[ ${1:-} == -- ]] && shift
[[ $# -gt 0 ]] || { echo "measure.sh: no command" >&2; exit 2; }

load=$(uptime | sed 's/.*load averages*: //' | awk '{print $1}' | tr -d ,)
tf=$(mktemp /tmp/measure.XXXXXX)
/usr/bin/time -p -o "$tf" "$@" &
pid=$!
peak=0 peak_c=0 peak_t=0
while kill -0 "$pid" 2>/dev/null; do
  read -r kb ckb tkb < <(ps -axo pid=,ppid=,rss=,command= | awk -v root="$pid" '
    { parent[$1] = $2; rss[$1] = $3; cmd[$1] = $0 }
    END {
      for (p in parent) {
        q = p
        while (q != "" && q != 0) {
          if (q == root) {
            sum += rss[p]
            if (cmd[p] ~ /frontend_server/) c += rss[p]
            if (cmd[p] ~ /flutter_tester/) t += rss[p]
            break
          }
          q = parent[q]
        }
      }
      print sum + 0, c + 0, t + 0
    }')
  (( kb > peak )) && peak=$kb
  (( ckb > peak_c )) && peak_c=$ckb
  (( tkb > peak_t )) && peak_t=$tkb
  sleep 0.5
done
wait "$pid"
code=$?
read -r wall user sys < <(awk '/^real/{r=$2} /^user/{u=$2} /^sys/{s=$2} END{print r, u, s}' "$tf")
rm -f "$tf"
printf 'wall=%s user=%s sys=%s cpu=%s peak_rss_mb=%d compiler_rss_mb=%d tester_rss_mb=%d load=%s exit=%d\n' "$wall" "$user" "$sys" \
  "$(awk -v u="$user" -v s="$sys" 'BEGIN{printf "%.2f", u+s}')" $(( peak / 1024 )) $(( peak_c / 1024 )) $(( peak_t / 1024 )) "$load" "$code" > "$out"
exit "$code"
