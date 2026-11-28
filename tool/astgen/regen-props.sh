#!/bin/sh
# Regenerate oracle/lib/props_g.dart and internal/ast/props_g.go from the SDK's ast.dart.
# usage: tool/astgen/regen-props.sh [path to the SDK checkout]
set -eu
cd "$(dirname "$0")/../.."
sdk=${1:-${DARTGO_SDK:-$HOME/.cache/dartgo/sdk}}
export PATH=/opt/homebrew/bin:$PATH
(cd tool/astgen && dart pub get --offline >/dev/null && dart run bin/propgen.dart "$sdk/pkg/analyzer/lib/src/dart/ast/ast.dart" ../../oracle/lib ../../internal/ast 2>/dev/null)
gofmt -w internal/ast
dart format -o none oracle/lib/props_g.dart >/dev/null
