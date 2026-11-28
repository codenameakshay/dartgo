#!/bin/sh
# Translate oracle/lib/vendor's element printer into internal/oracleprint/*_gen.go.
# Works in out/oracleprint-work (a private copy of out/portsrc plus the vendor files) so a
# concurrent portgen run that rebuilds out/portsrc cannot disturb it.
#   tool/oracleprint-regen.sh        run tool/portgen/mirror.sh first if out/portsrc is missing
set -eu
export PATH=/opt/homebrew/bin:$PATH
repo=$(cd "$(dirname "$0")/.." && pwd)
work=$repo/out/oracleprint-work
[ -d "$repo/out/portsrc" ] || "$repo/tool/portgen/mirror.sh"
rm -rf "$work"
mkdir -p "$work/out"
cp -R "$repo/out/portsrc" "$work/out/portsrc"
mkdir -p "$work/out/portsrc/lib/vendor"
for f in tree_string_sink element_printer element_text; do
  cp "$repo/oracle/lib/vendor/$f.dart" "$work/out/portsrc/lib/vendor/$f.dart"
done
cd "$repo/tool/portgen"
dart pub get --offline >/dev/null
dart run bin/trsem.dart "$work" "$repo/tool/portgen/units/oracleprint.json" 2>"$work/tr-todo.txt" || { cat "$work/tr-todo.txt" >&2; exit 1; }
tail -n 20 "$work/tr-todo.txt" >&2
dst=$repo/internal/oracleprint
mkdir -p "$dst"
rm -f "$dst"/*_gen.go
for f in tree_string_sink element_printer element_text; do
  src=$work/out/portgen/oracleprint/$f.go.txt
  [ -f "$src" ] || continue
  if [ "$f" = tree_string_sink ]; then cp "$src" "$dst/${f}_gen.go"; continue; fi
  awk '{print} /^package oracleprint$/ && !d {print "\nimport . \"github.com/codenameakshay/dartgo/internal/model\""; d=1}' "$src" > "$dst/${f}_gen.go"
done
cp "$work/out/portgen/oracleprint/portrt.go.txt" "$dst/portrt_gen.go"
# The translator types the list conversions of these accessors by their Impl overrides; the model returns the public types.
perl -0pi -e '
  s/rtConvSlice\[(\w+), InternalFormalParameterElement\]\(/rtConvSlice[$1, FormalParameterElement](/g;
  s/rtConvSlice\[(\w+), LibraryFragment\]\(e\.Fragments\(\)\)/rtConvSlice[$1, Fragment](e.Fragments())/g;
  s/rtConvSlice\[(\w+), PrefixFragment\]\(e\.Fragments\(\)\)/rtConvSlice[$1, Fragment](e.Fragments())/g;
  s/rtConvSlice\[any, TypeParameterElementImpl\]\(e\.TypeParameters\(\)\)/rtConvSlice[any, TypeParameterElement](e.TypeParameters())/g;
  s/GetDisplayString\(true\)/GetDisplayString(false, true)/g;
  s/rtJoin\(rtMapSeq\(rtEntries\(map_\)/rtJoin(rtMapSeq(substitutionEntries(map_)/g;
  s/range rtEntries\(info\)/range nonPromotabilityEntries(info)/g;
  s/this\.f__sink\.Writeln\(rtStr\(rtTypeOf\(element\)\)\)/this.f__sink.Writeln(dartRuntimeType(element))/g;
' "$dst/element_text_gen.go" "$dst/element_printer_gen.go"
gofmt -w "$dst"
