#!/bin/sh
# Damage the directive region of 300 files from a Flutter app and the Flutter packages in several ways and
# require the lean directive reader to agree with the full parse on every result it accepts.
# usage: tool/lean-damage.sh <app dir> [flutter packages dir]
set -eu
cd "$(dirname "$0")/.."
flutter=${2:-$HOME/fvm/versions/stable/packages/flutter}
DARTGO_LEAN_CORPUS="$1/lib:$flutter/lib" go test ./internal/libgraph -run 'TestLean' -count=1 -v
