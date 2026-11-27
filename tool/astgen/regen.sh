#!/bin/sh
# Regenerate internal/ast/nodes_g.go and its test from the SDK's ast.dart.
# usage: tool/astgen/regen.sh [path to the SDK checkout]
set -eu
cd "$(dirname "$0")/../.."
sdk=${1:-${DARTGO_SDK:-$HOME/.cache/dartgo/sdk}}
export PATH=/opt/homebrew/bin:$PATH
(cd tool/astgen && dart pub get --offline >/dev/null && dart run bin/astgen.dart "$sdk/pkg/analyzer/lib/src/dart/ast/ast.dart" ../../internal/ast)
gofmt -w internal/ast
