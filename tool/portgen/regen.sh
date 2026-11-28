#!/bin/sh
# Regenerate the translated Go from the SDK sources.
#   tool/portgen/regen.sh parser [path to the SDK checkout]   internal/parser (and its diag and testlistener packages)
#   tool/portgen/regen.sh builder [path to the SDK checkout]  internal/astbuilder: stack_listener.go and ast_builder.go
# The parser output is generated into out/gen only (the committed parser has hand
# fixes); the builder output replaces internal/astbuilder's two generated files.
# doc_comment_builder.go is a hand-maintained port of doc_comment_builder.dart
# (the machine translation of it does not compile: nullable named records, string
# repetition, StringScanner subclassing and the doc directive enum have no mapping).
set -eu
export PATH=/opt/homebrew/bin:$PATH
repo=$(cd "$(dirname "$0")/../.." && pwd)
which=${1:-builder}
sdk=${2:-}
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
esac
