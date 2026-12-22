#!/bin/sh
# Set up the reference checkouts the oracle, the generators and the gate scripts read:
# the Dart SDK at the version dartgo ports, and dart_style. Then point oracle/ and
# tool/astgen/ at them with pubspec_overrides.yaml and fetch their packages.
# usage: tool/dev-setup.sh        DARTGO_CACHE defaults to ~/.cache/dartgo
set -eu
cd "$(dirname "$0")/.."
cache=${DARTGO_CACHE:-$HOME/.cache/dartgo}
sdk_tag=3.14.4
dart_style_rev=5a9534fad9ff2faba89596a70323d2b1f1bcf163
mkdir -p "$cache"
cache=$(cd "$cache" && pwd)
cache_yaml=$(printf '%s' "$cache" | sed "s/'/''/g")
[ -e "$cache/sdk/.git" ] || git clone --filter=blob:none --no-checkout https://github.com/dart-lang/sdk "$cache/sdk"
git -C "$cache/sdk" fetch -q --filter=blob:none origin tag "$sdk_tag"
git -C "$cache/sdk" checkout -q "$sdk_tag"
[ -e "$cache/dart_style/.git" ] || git clone --filter=blob:none --no-checkout https://github.com/dart-lang/dart_style "$cache/dart_style"
git -C "$cache/dart_style" checkout -q "$dart_style_rev"
cat > oracle/pubspec_overrides.yaml <<YAML
dependency_overrides:
  dart_style:
    path: '$cache_yaml/dart_style'
  _fe_analyzer_shared:
    path: '$cache_yaml/sdk/pkg/_fe_analyzer_shared'
  analyzer:
    path: '$cache_yaml/sdk/pkg/analyzer'
  linter:
    path: '$cache_yaml/sdk/pkg/linter'
YAML
cat > tool/astgen/pubspec_overrides.yaml <<YAML
dependency_overrides:
  _fe_analyzer_shared:
    path: '$cache_yaml/sdk/pkg/_fe_analyzer_shared'
  analyzer:
    path: '$cache_yaml/sdk/pkg/analyzer'
YAML
(cd oracle && dart pub get)
(cd tool/astgen && dart pub get)
echo "reference checkouts ready in $cache"
