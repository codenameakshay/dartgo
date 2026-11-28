// Reference syntax trees with node properties from the official analyzer.
//
//   dart run bin/astprops.dart hash <root>
//   dart run bin/astprops.dart dump <file>
//
// The output of bin/ast.dart with, after each N line, one line per property:
//   P  name, value
// The properties are the bool properties and literal values the builder
// determines (isConst, isFinal, isLate, isCascaded, isNullAware, isAbstract,
// isStatic, isExternal, isGetter, isSetter, isOperator, the parameter kind, ...),
// listed by lib/props_g.dart, which tool/astgen/regen-props.sh generates.
// Bool values print as true or false, integers in decimal, doubles as the hex of
// their IEEE bits, strings as JSON and the parameter kind by its name.
// The Go port must print byte-identical output for hash and dump.
import 'package:dartgo_oracle/ast_dump.dart';

void main(List<String> args) => run('astprops', args, props: true);
