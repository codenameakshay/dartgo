#!/usr/bin/env bash
# Prepare the comparison of dartgo with the real analyzer of a Dart SDK release: build this
# repo's oracle against that release's analyzer, and extract the fixtures of its own tests.
# usage: tool/older-sdk/setup.sh <dart tag> <dart-sdk dir>     for example
#        tool/older-sdk/setup.sh 3.12.2 ~/fvm/versions/3.44.4/bin/cache/dart-sdk
# Needs the reference checkouts of tool/dev-setup.sh. Writes to out/older-sdk/<dart tag>.
set -euo pipefail
cd "$(dirname "$0")/../.."
repo=$PWD tag=$1 sdk=$(cd "$2" && pwd)
cache=${DARTGO_CACHE:-$HOME/.cache/dartgo}
work=$repo/out/older-sdk/$tag
mkdir -p "$work"
git -C "$cache/sdk" fetch -q --filter=blob:none origin tag "$tag"
[ -d "$work/pkg" ] ||
  git -C "$cache/sdk" archive "$tag" pkg/analyzer pkg/_fe_analyzer_shared pkg/linter pkg/meta | tar -x -C "$work"
# The packages are outside the SDK's pub workspace here.
perl -ni -e 'print unless /^resolution: workspace/' "$work"/pkg/*/pubspec.yaml
mkdir -p "$work/oracle"
cp -R oracle/bin oracle/lib "$work/oracle/"
cp tool/older-sdk/batch.dart "$work/oracle/bin/"
cat >"$work/oracle/pubspec.yaml" <<'YAML'
name: dartgo_oracle
publish_to: none
environment: {sdk: ^3.11.0}
dependencies: {_fe_analyzer_shared: any, analyzer: any, linter: any, crypto: any, path: any, yaml: any}
dependency_overrides:
  _fe_analyzer_shared: {path: ../pkg/_fe_analyzer_shared}
  analyzer: {path: ../pkg/analyzer}
  linter: {path: ../pkg/linter}
  meta: {path: ../pkg/meta}
YAML
(cd "$work/oracle" && "$sdk/bin/dart" pub get >/dev/null && "$sdk/bin/dart" compile exe bin/batch.dart -o ../batch)
printf '%s\n' "$sdk" >"$work/sdk"
# The extractor parses tests with the analyzer of the newest SDK, which reads older tests too.
mkdir -p "$work/fixtures"
cp -R testdata/fixtures/_packages "$work/fixtures/"
(cd oracle && dart run bin/extract.dart "$work" "$work/fixtures")
echo "ready: tool/older-sdk/sweep.py all $tag"
