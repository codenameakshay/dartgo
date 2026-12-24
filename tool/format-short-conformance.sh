#!/bin/bash
# Compares the native short style formatter with the real `dart format`.
# usage: tool/format-short-conformance.sh <root>...
#
# Takes every distinct .dart file below the roots (hidden directories too), and formats
# copies of them at the language versions 2.12, 3.0 and 3.6 with `dart format` and with
# `dartgo fmtref rewrite`, which never runs dart. Compares the bytes of every file, the
# error messages and the exit status. Files that are not UTF-8 are left out: dart
# stops at them.
#
# The files are formatted in groups; a group's exit status is the worst of its files, and
# the messages say which file they are for. What dart makes of a group is kept in the work
# directory, so a second run over the same files only runs dartgo.
#
# FORMAT_SHORT_DIR   work directory (default /tmp/format-short)
# FORMAT_SHORT_JOBS  number of dart processes at the same time (default 4)
# FORMAT_SHORT_VERSIONS  language versions (default "2.12 3.0 3.6")
# FORMAT_SHORT_WIDTH  page width (default 80)
#
# Prints the number of files and every mismatch. Exit 0 only when there is none.
set -euo pipefail
cd "$(dirname "$0")/.."
[ $# -gt 0 ] || { echo "usage: tool/format-short-conformance.sh <root>..." >&2; exit 64; }
work=${FORMAT_SHORT_DIR:-/tmp/format-short}
jobs=${FORMAT_SHORT_JOBS:-4}
versions=${FORMAT_SHORT_VERSIONS:-2.12 3.0 3.6}
width=${FORMAT_SHORT_WIDTH:-80}
dart=$(readlink -f "$(command -v "${DARTGO_DART:-dart}")")
group_size=1000
mkdir -p out "$work"
work=$(cd "$work" && pwd)
go build -o out/dartgo ./cmd/dartgo

# The distinct files, as `sha256  path`, sorted.
find "$@" -name '*.dart' -type f -print0 | xargs -0 -r -P 8 -n 200 sha256sum > "$work/all.txt"
total=$(wc -l < "$work/all.txt")
sort -u -k1,1 "$work/all.txt" > "$work/files.txt"
unique=$(wc -l < "$work/files.txt")

# The reference is valid for one list of files and one dart.
key=$({ cut -c1-64 "$work/files.txt"; "$dart" --version; echo "$group_size"; } 2>&1 | sha256sum | cut -c1-16)
tree=$work/$key
if [ ! -e "$tree/source/done" ]; then
  rm -rf "$tree"
  mkdir -p "$tree/source"
  n=0
  : > "$tree/names.txt"
  while read -r sum path; do
    if ! iconv -f UTF-8 -t UTF-8 "$path" > /dev/null 2>&1; then
      echo "not UTF-8, left out: $path"
      continue
    fi
    group=$(printf 'g%03d' $((n / group_size)))
    [ $((n % group_size)) != 0 ] || mkdir "$tree/source/$group"
    name=$(printf '%s/f%06d.dart' "$group" "$n")
    cp "$path" "$tree/source/$name"
    chmod u+w "$tree/source/$name"
    echo "$name $path" >> "$tree/names.txt"
    n=$((n + 1))
  done < "$work/files.txt"
  touch "$tree/source/done"
fi

# run <version> <group>: format one group with both and compare.
run() {
  local version=$1 group=$2 ref=$tree/$1-$width/dart/$2 got=$tree/$1-$width/go/$2 rc
  if [ ! -e "$ref.rc" ]; then
    rm -rf "$ref"
    mkdir -p "$(dirname "$ref")"
    cp -r "$tree/source/$group" "$ref"
    rc=0
    (cd "$ref" && "$dart" format --language-version="$version" --page-width="$width" --show=none --summary=none . > "$ref.out" 2> "$ref.err") || rc=$?
    echo "$rc" > "$ref.rc"
  fi
  rm -rf "$got"
  mkdir -p "$(dirname "$got")"
  cp -r "$tree/source/$group" "$got"
  rc=0
  (cd "$got" && "$repo/out/dartgo" fmtref rewrite . "$version" "$width" > "$got.out" 2> "$got.err") || rc=$?
  echo "$rc" > "$got.rc"

  # Compare the lines of the messages, whose files may be in another order.
  sort "$ref.err" > "$ref.cmp"
  sort "$got.err" > "$got.cmp"
  {
    diff -rq "$ref" "$got" | sed -n 's/^Files .*\/\(f[0-9]*\.dart\) and .*/bytes \1/p; /^Only/p' || true
    diff "$ref.cmp" "$got.cmp" | sed -n 's/^[<>]/messages &/p' || true
    cmp -s "$ref.rc" "$got.rc" || echo "exit status: dart $(cat "$ref.rc"), dartgo $(cat "$got.rc")"
  } | sed "s|^|$version $group |" > "$got.diff"
  rm -rf "$got"
}
export -f run
export tree dart width
export repo=$PWD

groups=$(cd "$tree/source" && ls -d g*)
for version in $versions; do
  for group in $groups; do
    echo "$version $group"
  done
done | xargs -P "$jobs" -L 1 bash -c 'run "$0" "$1"'

mismatches=0
for version in $versions; do
  cat "$tree/$version-$width"/go/*.diff > "$work/mismatches-$version.txt"
  count=$(wc -l < "$work/mismatches-$version.txt")
  mismatches=$((mismatches + count))
  failed=$(cat "$tree/$version-$width"/dart/*.err | grep -c '^Could not format because' || true)
  echo "$version: $(wc -l < "$tree/names.txt") files compared ($failed with syntax errors), $count mismatches"
  while read -r v group kind rest; do
    path=
    [ "$kind" != bytes ] || path=$(sed -n "s|^$group/$rest ||p" "$tree/names.txt")
    echo "  $v $group $kind $rest $path"
  done < "$work/mismatches-$version.txt"
done
echo "$total files below the roots, $unique distinct"
[ "$mismatches" = 0 ]
