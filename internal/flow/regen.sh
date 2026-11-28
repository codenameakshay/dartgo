#!/bin/sh
# Translate the flow analysis library and its test harness with tool/portgen.
#   internal/flow/regen.sh [path to the SDK checkout]
# The output goes to out/portgen/flow as *.go.txt (a dry run); internal/flow keeps hand-fixed copies.
set -eu
export PATH=/opt/homebrew/bin:$PATH
repo=$(cd "$(dirname "$0")/../.." && pwd)
sdk=${1:-${DARTGO_SDK:-$HOME/.cache/dartgo/sdk}}
"$repo/tool/portgen/mirror.sh" "$sdk"
mirror=$repo/out/portsrc
mkdir -p "$mirror/_fe_analyzer_shared/test"
cp -R "$sdk/pkg/_fe_analyzer_shared/test/flow_analysis" "$sdk/pkg/_fe_analyzer_shared/test/mini_"*.dart "$mirror/_fe_analyzer_shared/test/"
mkdir -p "$mirror/test_stub"
cp -R "$repo/internal/flow/dartstub/test/lib" "$mirror/test_stub/lib"
cfg=$mirror/.dart_tool/package_config.json
sed -i '' 's#"packages": \[#"packages": [{"name": "test", "rootUri": "file://'"$mirror"'/test_stub", "packageUri": "lib/", "languageVersion": "3.0"},#' "$cfg"
cd "$repo/tool/portgen"
dart pub get --offline >/dev/null
dart run bin/trsem.dart "$repo" "$repo/tool/portgen/units/flow.json"
