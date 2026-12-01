#!/bin/sh
# Copy the analyzer's own test printers into oracle/lib/vendor and point their imports at the
# local stand-ins (oracle/lib/vendor/tree_string_sink.dart and expect.dart, written by hand).
# usage: tool/oracle-vendor.sh [sdk-root]   default ~/.cache/dartgo/sdk
set -eu
cd "$(dirname "$0")/.."
sdk=${1:-$HOME/.cache/dartgo/sdk}
t=$sdk/pkg/analyzer/test
out=oracle/lib/vendor
for f in src/summary/element_text.dart src/summary/resolved_ast_printer.dart util/element_printer.dart src/dart/resolution/dart_object_printer.dart; do
  dst=$out/$(basename "$f")
  {
    echo "// Vendored from pkg/analyzer/test/$f by tool/oracle-vendor.sh. Do not edit."
    echo "// ignore_for_file: invalid_use_of_visible_for_testing_member, deprecated_member_use, unnecessary_import"
    sed \
      -e "s#^import 'package:analyzer_utilities/testing/tree_string_sink.dart';#import 'package:dartgo_oracle/vendor/tree_string_sink.dart';#" \
      -e "s#^import 'package:test/test.dart';#import 'package:dartgo_oracle/vendor/expect.dart';#" \
      -e "s#^import '\(\.\./\)*\(util/\)\{0,1\}\(element_printer\)\.dart';#import 'element_printer.dart';#" \
      "$t/$f"
  } > "$dst"
done

# dartgo models the analyzer's compatibility AST, not its V2 implementation.
# Keep this patch here so re-vendoring cannot silently switch the oracle view.
perl -pi \
  -e 's/_AstView _view = _AstView\.v2;/_AstView _view = _AstView.v1;/;' \
  -e 's/bool _includeInlineV1ChildEntities = true;/bool _includeInlineV1ChildEntities = false;/' \
  "$out/resolved_ast_printer.dart"
# Element initializers are stored as detached V2 expressions. Their IDs still
# refer to the stored expression, but the printed tree must use its V1 projection.
perl -pi -e 's/_writeNode\(expression\);/_writeNode(v1);/' "$out/element_text.dart"
