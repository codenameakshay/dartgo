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
    -e "s#file://$sdk/pkg/linter#file://$dst/linter#" \
    oracle/.dart_tool/package_config.json > "$dst/.dart_tool/package_config.json"
mkdir -p "$dst/linter"
cp -R "$sdk/pkg/linter/lib" "$dst/linter/lib"
cp "$sdk/pkg/linter/pubspec.yaml" "$dst/linter/pubspec.yaml"

# Printer units use the vendored oracle sources as well as the SDK mirror.
cp -R oracle/lib "$dst/lib"

# The analyzer's own type-system tests, with stand-ins for the test packages they import.
mkdir -p "$dst/analyzer/test/src/dart/element" "$dst/analyzer/test/generated" "$dst/shim"
cp "$sdk"/pkg/analyzer/test/src/dart/element/*_test.dart "$dst/analyzer/test/src/dart/element/"
cp "$sdk/pkg/analyzer/test/generated/type_system_base.dart" "$dst/analyzer/test/generated/"
cp -R tool/portgen/shim/* "$dst/shim/"
mv "$dst/shim/test_analysis_context.dart" "$dst/analyzer/test/generated/test_analysis_context.dart"
shim=""
for p in test test_reflective_loader analyzer_testing; do
  shim="$shim{\"name\": \"$p\", \"rootUri\": \"file://$dst/shim/$p\", \"packageUri\": \"lib/\", \"languageVersion\": \"3.3\"},"
done
sed -i.bak "s#\"packages\": \[#\"packages\": [$shim#" "$dst/.dart_tool/package_config.json"
rm -f "$dst/.dart_tool/package_config.json.bak"

# InheritanceManager3._combinedSignatures only feeds fine-grained manifests; the port drops it.
im="$dst/analyzer/lib/src/dart/element/inheritance_manager3.dart"
perl -0pi -e 's/  \/\/\/ Tracks signatures from superinterfaces that were combined\.\n.*?_combinedSignatures = \{\};\n//s; s/\n    var expandedCandidates = candidates;\n.*?\(_combinedSignatures\[targetClass\] \?\?= \{\}\)\[name\] = expandedCandidates;\n//s; s/_combinedSignatures\.remove\(element\) \?\? \{\}/const {}/g' "$im"
! grep -q _combinedSignatures "$im"

# Keep the V1 initializer storage API: the projection is identity in dartgo.
perl -0pi -e 's/  ExpressionImpl\? constantInitializer2;/  ExpressionImpl? constantInitializer2;\n\n  set constantInitializer(ExpressionImpl? value) { constantInitializer2 = value; }/' "$dst/analyzer/lib/src/dart/element/element.dart"
# The shared Go inference API keeps its V1-shaped node parameter name.
perl -0pi -e 's{(chooseTypes\(.*?\}\))}{my $s = $1; $s =~ s/astNodeForTesting/treeNodeForTesting/g; $s}gse' "$dst/_fe_analyzer_shared/lib/src/type_inference/type_analyzer_operations.dart"
perl -pi -e 's/astNodeForTesting/treeNodeForTesting/g' "$dst/analyzer/lib/src/dart/element/generic_inferrer.dart"
