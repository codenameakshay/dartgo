#!/bin/sh
# Regenerate V1 node expectations without changing the shared oracle sources.
set -eu
cd "$(dirname "$0")/../../.."
stage=$PWD/out/shape-oracle
mkdir -p "$stage"
cp -R oracle/lib "$stage/"
# Element text's writeNode uses accept2 in 3.14. Use the V1 visitor, as resolved.dart does.
sed -i 's/_createAstPrinter().writeNode(node);/node.accept(_createAstPrinter());/' "$stage/lib/vendor/element_text.dart"
python3 - "$stage" <<'PY'
import json, pathlib, sys
stage = pathlib.Path(sys.argv[1])
config = json.load(open('oracle/.dart_tool/package_config.json'))
# Package URIs are relative to the original config; make all of them absolute.
base = pathlib.Path('oracle/.dart_tool').resolve().as_uri() + '/'
from urllib.parse import urljoin
for package in config['packages']:
    package['rootUri'] = (stage.as_uri() + '/') if package['name'] == 'dartgo_oracle' else urljoin(base, package['rootUri'])
(stage / 'package_config.json').write_text(json.dumps(config))
PY
dart --packages="$stage/package_config.json" internal/oracleprint/testdata/shape.dart
