// Reference syntax trees from the official analyzer.
//
//   dart run bin/ast.dart hash <root>   one line per .dart file: path, line count, sha256
//   dart run bin/ast.dart dump <file>   the tree of one file
//
// The tree is printed by a generic preorder walk over childEntities.
//   N  depth, kind (runtime type without Impl), offset, end
//   T  depth, token type name, offset, flags (s = synthetic, - = none), lexeme (JSON)
// Offsets are UTF-16 code units, as in the analyzer.
// After the tree come the comment tokens of the token stream (C), the language
// version (V), the line starts (L) and every diagnostic in report order (E).
// A Comment node is followed by its code blocks (K), doc imports (I, then the
// import's subtree) and doc directives (R).
// If the analyzer throws, the output is the single line `// PARSER THREW`.
// The Go port must print byte-identical output for hash and dump.
import 'package:dartgo_oracle/ast_dump.dart';

void main(List<String> args) => run('ast', args, props: false);
