#!/bin/sh
# Translate the analyzer's ToSourceVisitor into out/portgen/tosource/to_source_visitor.go.txt.
# portgen has no mapping for StringSink.write, so the source is first rewritten to
# call a _w method (hand.go) and translated from that copy.
#   internal/tosource/gen.sh   then   python3 internal/tosource/postgen.py
set -eu
cd "$(dirname "$0")/../.."
export PATH=/opt/homebrew/bin:$PATH
tool/portgen/mirror.sh
src=out/portsrc/analyzer/lib/src/dart/ast
perl -pe 's/\bsink\.write\(/_w(/g; s/^(class ToSourceVisitor implements AstVisitor<void> \{)/$1\n  void _w(Object? o) {}/' "$src/to_source_visitor.dart" > "$src/to_source_visitor_w.dart"
cat > out/tosource-unit.json <<'J'
{"name": "tosource", "package": "tosource", "root": "analyzer/lib/src/dart/ast/", "dry": true, "files": [{"path": "to_source_visitor_w.dart", "out": "to_source_visitor"}]}
J
cd tool/portgen && dart pub get --offline >/dev/null && dart run bin/trsem.dart "$OLDPWD" "$OLDPWD/out/tosource-unit.json"
