#!/bin/sh
# Regenerate the translated Go from the SDK sources.
#   tool/portgen/regen.sh parser [path to the SDK checkout]   internal/parser (and its diag and testlistener packages)
#   tool/portgen/regen.sh builder [path to the SDK checkout]  internal/astbuilder: stack_listener.go and ast_builder.go
#   tool/portgen/regen.sh lint_rest [path to the SDK checkout]  internal/lint/codes_rest_g.go
#   tool/portgen/regen.sh <unit> [path to the SDK checkout]   a semantic unit described by tool/portgen/units/<unit>.json:
#       model    internal/model: the element model, type system, mock SDK and the ported analyzer tests (hand files: *_hand.go, *_hand_test.go)
#       element  all of analyzer's dart/element, a dry run into out/portgen/element/*.go.txt (not compiled in)
#   tool/portgen/regen.sh --list                               the units
# parser, builder and model reproduce the committed code (builder and model byte for byte:
# `git status` is clean after regen.sh builder / model). resolve, link, flow, element and
# the other dry units only seed internal/<pkg>, which carries hand fixes
# (internal/resolve/build.sh gen applies its scripts and does not reproduce the committed files).
# The parser output is generated into out/gen only (the committed parser has hand
# fixes); the builder output replaces internal/astbuilder's two generated files.
# doc_comment_builder.go is a hand-maintained port of doc_comment_builder.dart
# (the machine translation of it does not compile: nullable named records, string
# repetition, StringScanner subclassing and the doc directive enum have no mapping).
set -eu
export PATH=/opt/homebrew/bin:$PATH
repo=$(cd "$(dirname "$0")/../.." && pwd)
which=${1:-builder}
if [ "$which" = --list ]; then
  echo parser builder
  (cd "$repo/tool/portgen/units" && ls *.json | sed 's/\.json$//')
  exit 0
fi
sdk=${2:-}
# Resolve against the same SDK analyzer as the oracle, not the hosted release.
cache=${DARTGO_CACHE:-$HOME/.cache/dartgo}
cache=$(cd "$cache" && pwd)
cache_yaml=$(printf '%s' "$cache" | sed "s/'/''/g")
cat > "$repo/tool/portgen/pubspec_overrides.yaml" <<YAML
dependency_overrides:
  _fe_analyzer_shared:
    path: '$cache_yaml/sdk/pkg/_fe_analyzer_shared'
  analyzer:
    path: '$cache_yaml/sdk/pkg/analyzer'
YAML
if [ "$which" = lint_rest ]; then
  sdk=$(cd "${sdk:-${DARTGO_SDK:-$HOME/.cache/dartgo/sdk}}" && pwd)
  mkdir -p "$repo/out"
  generated=$(mktemp "$repo/out/lint-rest-codes.XXXXXX")
  trap 'rm -f "$generated"' EXIT
  cd "$repo/tool/portgen"
  dart pub get --offline >/dev/null
  dart run bin/lintcodes.dart "$sdk/pkg" units/lint_rest.json > "$generated"
  gofmt -w "$generated"
  mv "$generated" "$repo/internal/lint/codes_rest_g.go"
  exit 0
fi
"$repo/tool/portgen/mirror.sh" $sdk
cd "$repo/tool/portgen"
dart pub get --offline >/dev/null
case "$which" in
  parser)
    # The committed parser carries hand fixes, so the output is only generated:
    # compare it with internal/parser (diff -r out/gen/parser internal/parser (ignoring the .txt)) and port differences by hand.
    rm -rf "$repo/out/gen"
    DARTGO_REPO=$repo dart run bin/tr.dart 2>"$repo/out/tr-todo.txt"
    # .go.txt keeps the unformatted output out of go build and gofmt
    find "$repo/out/gen" -name '*.go' -exec mv {} {}.txt \;
    echo "generated in $repo/out/gen as *.go.txt; not copied over internal/parser"
    ;;
  builder)
    rm -rf "$repo/out/genb"
    dart run bin/trbuilder.dart "$repo" "$repo/out/genb" stack_listener ast_builder 2>"$repo/out/trbuilder-todo.txt"
    cp "$repo/out/genb/stack_listener.go" "$repo/out/genb/ast_builder.go" "$repo/internal/astbuilder/"
    rm -rf "$repo/out/genb"
    cd "$repo" && gofmt -w internal/astbuilder
    ;;
  *)
    spec="$repo/tool/portgen/units/$which.json"
    [ -f "$spec" ] || { echo "regen.sh: no unit $which (see --list)" >&2; exit 2; }
    dart run bin/trsem.dart "$repo" "$spec"
    if [ "$which" = lint ]; then
      dart run bin/lintcodes.dart "$repo/out/portsrc" "$spec" > "$repo/internal/lint/codes_g.go"
      gofmt -w "$repo/internal/lint/codes_g.go"
    fi
    if grep -q '"dry": *true' "$spec"; then
      echo "dry run: out/portgen/$which/*.go.txt; tool/portgen/check.sh $which counts the compile errors"
    else
      out=$(sed -n 's/.*"outDir": *"\([^"]*\)".*/\1/p' "$spec")
      cd "$repo" && gofmt -w "$out" && go run ./tool/portgen/convelide "$out"
    fi
    ;;
esac
