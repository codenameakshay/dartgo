#!/bin/sh
# Copy the SDK packages the ported sources import into out/portsrc and write a
# package config for them, so the analyzer can resolve the sources there while
# the SDK checkout stays untouched.
# usage: tool/portgen/mirror.sh [path to the SDK checkout]
set -eu
cd "$(dirname "$0")/../.."
sdk=${1:-${DARTGO_SDK:-$HOME/.cache/dartgo/sdk}}
export PATH=/opt/homebrew/bin:$PATH
dst=$PWD/out/portsrc
(cd oracle && dart pub get --offline >/dev/null)
rm -rf "$dst"
mkdir -p "$dst/analyzer" "$dst/_fe_analyzer_shared" "$dst/.dart_tool"
cp -R "$sdk/pkg/analyzer/lib" "$dst/analyzer/lib"
cp "$sdk/pkg/analyzer/pubspec.yaml" "$dst/analyzer/pubspec.yaml"
cp -R "$sdk/pkg/_fe_analyzer_shared/lib" "$dst/_fe_analyzer_shared/lib"
cp "$sdk/pkg/_fe_analyzer_shared/pubspec.yaml" "$dst/_fe_analyzer_shared/pubspec.yaml"
sed -e "s#file://$sdk/pkg/analyzer#file://$dst/analyzer#" \
    -e "s#file://$sdk/pkg/_fe_analyzer_shared#file://$dst/_fe_analyzer_shared#" \
    oracle/.dart_tool/package_config.json > "$dst/.dart_tool/package_config.json"
