// Dart to Go emitter for the parser sources. Expressions and types.
import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/token.dart' as t;
import 'package:analyzer/dart/element/element.dart';
import 'package:analyzer/dart/element/nullability_suffix.dart';
import 'package:analyzer/dart/element/type.dart';

import 'goapi.dart';
import 'model.dart';
import 'names.dart';
import 'scanner_api.dart';
import 'stmt.dart';

enum Origin { core, scanner, ours, ast, parserPkg, other }

class Todo {
  static final List<String> notes = [];
}

class Emitter {
  final ScannerApi api;
  final Model model;
  final Set<String> skipClasses;
  Emitter(this.api, this.model, this.skipClasses);

  final Set<String> imports = {};

  // Builder mode translates the analyzer's AST builder: AST types come from
  // internal/ast and parser types are qualified with the parser package.
  final Set<String> skipMembers = {};
  GoApi? goApi;
  bool get builderMode => goApi != null;

  // Current function context.
  ClassInfo? cls;
  String recv = 'this';
  Set<Element> usedLocals = {};
  bool inStaticOrTop = true;
  DartType? retType;
  final List<String> templateInits = [];
  final Map<int, Element> declared = {};
  Set<String> curParams = {};
  Map<String, String> typeSubst = {};
  final Map<Element, String> renames = {};

  // ---------------------------------------------------------------- origins

  Origin origin(Element? e) {
    if (e == null) return Origin.other;
    final uri = e.library?.uri.toString() ?? '';
    if (uri.startsWith('dart:')) return Origin.core;
    if (builderMode) {
      if (e is InterfaceElement && model.infos.containsKey(e)) return Origin.ours;
      if (uri.startsWith('package:_fe_analyzer_shared/src/scanner/')) return Origin.scanner;
      if (uri == 'package:analyzer/src/dart/ast/ast.dart' || uri.startsWith('package:analyzer/dart/ast/') && !uri.endsWith('token.dart')) return Origin.ast;
      if (uri.startsWith('package:_fe_analyzer_shared')) return Origin.parserPkg;
      return Origin.other;
    }
    if (uri.contains('/scanner/')) return Origin.scanner;
    if (uri.startsWith('package:_fe_analyzer_shared')) return Origin.ours;
    return Origin.other;
  }

  void todo(String s) {
    Todo.notes.add(s);
  }

  // ------------------------------------------------------------------ types

  List<FormalParameterElement> canonEl(Iterable<FormalParameterElement> ps) =>
      canonParams<FormalParameterElement>(ps, (p) => p.isNamed, (p) => p.name ?? '');

  bool isNullablePrim(DartType? t) =>
      t is InterfaceType && isNullable(t) && origin(t.element) == Origin.core && const {'int', 'bool'}.contains(t.element.name);

  bool isNullable(DartType t) => t.nullabilitySuffix == NullabilitySuffix.question;

  String type(DartType? t) {
    if (t == null) return 'any';
    if (t is VoidType) return '';
    if (t is DynamicType || t is InvalidType) return 'any';
    if (t is NeverType) return 'any';
    if (t is FunctionType) {
      final ps = [for (final p in canonEl(t.formalParameters)) '${localName(p.name ?? '_')} ${type(p.type)}'];
      final r = type(t.returnType);
      return 'func(${ps.join(', ')}) $r'.trimRight();
    }
    if (t is TypeParameterType) return builderMode ? (typeSubst[t.element.name!] ?? t.element.name!) : 'any';
    if (t is RecordType) {
      final fs = <String>[];
      for (var i = 0; i < t.positionalFields.length; i++) {
        fs.add('F$i ${type(t.positionalFields[i].type)}');
      }
      for (final f in t.namedFields) {
        fs.add('${capitalize(f.name)} ${type(f.type)}');
      }
      return 'struct{ ${fs.join('; ')} }';
    }
    if (t is InterfaceType) return interfaceType(t);
    todo('type ${t.runtimeType} $t');
    return 'any /*${t.getDisplayString()}*/';
  }

  String interfaceType(InterfaceType t) {
    final el = t.element;
    final nullable = isNullable(t);
    switch (origin(el)) {
      case Origin.core:
        switch (el.name) {
          case 'int':
            return nullable ? '*int' : 'int';
          case 'double':
          case 'num':
            return 'float64';
          case 'bool':
            return nullable ? '*bool' : 'bool';
          case 'String':
            return nullable ? '*string' : 'string';
          case 'Object':
            return 'any';
          case 'List':
          case 'Iterable':
            return '[]${type(t.typeArguments.first)}';
          case 'Set':
            return 'map[${type(t.typeArguments.first)}]struct{}';
          case 'Map':
            return 'map[${type(t.typeArguments[0])}]${type(t.typeArguments[1])}';
          case 'StringBuffer':
            imports.add('strings');
            return '*strings.Builder';
          case 'Function':
            return 'any';
          case 'Null':
            return 'any';
          case 'Uri':
            return builderMode && nullable ? '*string' : 'string';
          case 'StackTrace':
            return 'any';
        }
        todo('core type ${el.name}');
        return 'any /*${el.name}*/';
      case Origin.scanner:
        switch (el.name) {
          case 'TokenType':
          case 'Keyword':
            imports.add('scanner');
            return '*scanner.TokenType';
          case 'ScannerConfiguration':
            imports.add('scanner');
            return '*scanner.ScannerConfiguration';
          case 'Scanner':
            return 'any';
        }
        imports.add('scanner');
        return '*scanner.Token';
      case Origin.ours:
        return oursType(t);
      case Origin.ast:
        return astType(t);
      case Origin.parserPkg:
        return parserType(t);
      case Origin.other:
        return otherType(t);
    }
  }

  static const otherTypes = {
    'Uri': 'string',
    'Version': 'features.Version',
    'FeatureSet': '*features.FeatureSet',
    'LibraryLanguageVersion': 'features.LibraryLanguageVersion',
    'LineInfo': '*ast.LineInfo',
    'FastaErrorReporter': '*FastaErrorReporter',
    'ParameterKind': 'ast.ParameterKind',
    'DiagnosticReporter': '*diagnostic.Reporter',
    'Diagnostic': '*diagnostic.Diagnostic',
    'LocatedDiagnostic': '*diagnostic.Located',
    'LocatableDiagnostic': 'diagnostic.Locatable',
    'DiagnosticWithoutArguments': '*diagnostic.Code',
    'DiagnosticCode': '*diagnostic.Code',
    'DiagnosticWithArguments': 'any',
    'Feature': '*features.Feature',
    'ExperimentalFeature': '*features.Feature',
    'ExperimentalFeatures': '*features.Feature',
  };

  String otherType(InterfaceType t) {
    final n = t.element.name!;
    final m = n == 'Uri' && isNullable(t) ? '*string' : otherTypes[n];
    if (m != null) {
      if (m.startsWith('features.')) imports.add('features');
      if (m.startsWith('*features.')) imports.add('features');
      if (m.contains('ast.')) imports.add('ast');
      if (m.contains('diagnostic.')) imports.add('diagnostic');
      return m;
    }
    todo('other type $n');
    return 'any /*$n*/';
  }

  String astName(String dart) {
    final n = dart.endsWith('Impl') ? dart.substring(0, dart.length - 4) : dart;
    return n == 'AstNode' ? 'Node' : n;
  }

  String astType(InterfaceType t) {
    final api = goApi!;
    final n = t.element.name!;
    imports.add('ast');
    if (n == 'NodeListImpl' || n == 'NodeList') return '*ast.NodeList[${type(t.typeArguments.first)}]';
    if (n == 'ParameterKind') return 'ast.ParameterKind';
    final g = astName(n);
    if (g == 'Node') return 'ast.Node';
    if (api.astStructs.contains(g)) return '*ast.$g';
    if (api.astInterfaces.contains(g)) return 'ast.$g';
    todo('ast type $n');
    return 'any /*$n*/';
  }

  String parserType(InterfaceType t) {
    final api = goApi!;
    final n = t.element.name!;
    if (t.element is EnumElement) {
      imports.add('parser');
      return 'parser.${ClassInfo.goTypeName(n)}';
    }
    if (n == 'Message' || n == 'MessageCode') {
      imports.add('diag');
      return '*diag.Message';
    }
    if (n == 'Code') {
      imports.add('diag');
      return '*diag.Code';
    }
    const local = {'NullValue': '*NullValue', 'LocatedMessage': 'any', 'SyntacticEntity': 'any', 'ValueKind': 'any'};
    if (local.containsKey(n)) return local[n]!;
    final kind = api.parserTypes[n];
    if (kind == null) {
      todo('parser type $n');
      return 'any /*$n*/';
    }
    imports.add('parser');
    return kind == 'struct' ? '*parser.$n' : 'parser.$n';
  }

  String oursType(InterfaceType t) {
    final el = t.element;
    final ci = model.of(el);
    final uri = el.library?.uri.toString() ?? '';
    final nm = el.name!;
    if (el is EnumElement) return ClassInfo.goTypeName(nm);
    if (nm == 'Message' || nm == 'MessageCode') {
      imports.add('diag');
      return '*diag.Message';
    }
    if (nm == 'Code') {
      imports.add('diag');
      return '*diag.Code';
    }
    if (nm == 'Template') {
      imports.add('diag');
      final fn = t.typeArguments.first;
      return '*diag.Template[${type(fn)}]';
    }
    if (nm == 'Listener') return 'Listener';
    if (nm == 'ExperimentalFeatures') return 'ExperimentalFeatures';
    if (nm == 'Link') return '*Link[${t.typeArguments.map(type).join(', ')}]';
    if (nm == 'ExperimentalFlag') return 'ExperimentalFlag';
    if (ci == null) {
      if (builderMode) return parserType(t);
      todo('untranslated class $nm ($uri)');
      return 'any /*$nm*/';
    }
    if (ci.hasChildren || ci.implementers.isNotEmpty) return ci.typeName;
    return '*${ci.typeName}';
  }

  static const plainClasses = <String>{};

  // --------------------------------------------------------------- literals

  String quote(String s) {
    final b = StringBuffer('"');
    for (final r in s.runes) {
      switch (r) {
        case 0x22:
          b.write('\\"');
        case 0x5c:
          b.write('\\\\');
        case 0x0a:
          b.write('\\n');
        case 0x0d:
          b.write('\\r');
        case 0x09:
          b.write('\\t');
        default:
          if (r < 0x20 || r == 0x7f) {
            b.write('\\x${r.toRadixString(16).padLeft(2, '0')}');
          } else {
            b.writeCharCode(r);
          }
      }
    }
    b.write('"');
    return b.toString();
  }

  String stringOf(Expression e) {
    final ty = e.staticType;
    final s = expr(e);
    if (ty is InterfaceType && !isNullable(ty)) {
      final n = ty.element.name;
      if (origin(ty.element) == Origin.core) {
        if (n == 'String') return s;
        if (n == 'int') {
          imports.add('strconv');
          return 'strconv.Itoa($s)';
        }
        if (n == 'bool') {
          imports.add('strconv');
          return 'strconv.FormatBool($s)';
        }
      }
    }
    return 'dartStr($s)';
  }

  // ------------------------------------------------------------ expressions

  String expr(Expression e) {
    if (e is ParenthesizedExpression) return '(${expr(e.expression)})';
    if (e is IntegerLiteral) return '${e.value ?? e.literal.lexeme}';
    if (e is DoubleLiteral) return e.literal.lexeme;
    if (e is BooleanLiteral) return e.value ? 'true' : 'false';
    if (e is NullLiteral) return 'nil';
    if (e is SimpleStringLiteral) return quote(e.value);
    if (e is AdjacentStrings) return e.strings.map(expr).join(' + ');
    if (e is StringInterpolation) return interpolation(e);
    if (e is SimpleIdentifier) return identifier(e);
    if (e is PrefixedIdentifier) return prefixed(e);
    if (e is PropertyAccess) return propertyAccess(e);
    if (e is MethodInvocation) return methodInvocation(e);
    if (e is FunctionExpressionInvocation) return functionExpressionInvocation(e);
    if (e is InstanceCreationExpression) return creation(e);
    if (e is BinaryExpression) return binary(e);
    if (e is PrefixExpression) return prefix(e);
    if (e is PostfixExpression) return postfix(e);
    if (e is AssignmentExpression) return assignmentExpr(e);
    if (e is ConditionalExpression) return conditional(e);
    if (e is ThisExpression) return recv;
    if (e is IndexExpression) return index(e);
    if (e is ListLiteral) return listLiteral(e);
    if (e is SetOrMapLiteral) return setOrMap(e);
    if (e is IsExpression) return isExpr(e);
    if (e is AsExpression) return asExpr(e);
    if (e is CascadeExpression) return cascade(e);
    if (e is ThrowExpression) return 'func() ${type(e.staticType)} { ${throwStmt(e)} }()'.replaceAll('func()  {', 'func() {');
    if (e is FunctionExpression) return functionExpression(e);
    if (e is SwitchExpression) return switchExpression(e);
    if (e is RecordLiteral) return recordLiteral(e);
    if (e is SuperExpression) return recv;
    if (e is ConstructorReference) return constructorReference(e);
    if (e is SimpleIdentifier) return identifier(e);
    todo('expr ${e.runtimeType}: $e');
    return '/*${e.runtimeType}*/nil';
  }

  String throwStmt(ThrowExpression e) {
    final v = e.expression;
    return 'panic(${stringOrAny(v)})';
  }

  String stringOrAny(Expression v) => expr(v);

  String interpolation(StringInterpolation e) {
    final parts = <String>[];
    for (final el in e.elements) {
      if (el is InterpolationString) {
        if (el.value.isNotEmpty) parts.add(quote(el.value));
      } else if (el is InterpolationExpression) {
        parts.add(stringOf(el.expression));
      }
    }
    if (parts.isEmpty) return '""';
    return parts.join(' + ');
  }

  String recordLiteral(RecordLiteral e) {
    if (e.fields.any((f) => f is RecordLiteralNamedField)) {
      var i = 0;
      final fs = [
        for (final f in e.fields)
          if (f is RecordLiteralNamedField) '${capitalize(f.name.lexeme)}: ${expr(f.fieldExpression)}' else 'F${i++}: ${expr(f as Expression)}',
      ];
      return '${type(e.staticType)}{${fs.join(', ')}}';
    }
    final fs = e.fields.map((f) => expr(f as Expression));
    return '${type(e.staticType)}{${fs.join(', ')}}';
  }

  String constructorReference(ConstructorReference e) {
    todo('constructor tear-off ${e}');
    return 'nil';
  }

  String listLiteral(ListLiteral e) {
    final ty = e.staticType;
    final elemType = ty is InterfaceType ? type(ty.typeArguments.first) : 'any';
    final els = <String>[];
    if (e.elements.any((x) => x is SpreadElement)) {
      final parts = <String>[];
      var run = <String>[];
      void flush() {
        if (run.isNotEmpty) parts.add('[]$elemType{${run.join(', ')}}');
        run = [];
      }
      for (final x in e.elements) {
        if (x is SpreadElement) {
          flush();
          final et = x.expression.staticType;
          final s = expr(x.expression);
          parts.add(et is InterfaceType && origin(et.element) == Origin.ast ? '$s.Slice()' : s);
        } else if (x is Expression) {
          run.add(expr(x));
        } else {
          todo('list element ${x.runtimeType}');
        }
      }
      flush();
      return 'concat[$elemType](${parts.join(', ')})';
    }
    for (final x in e.elements) {
      if (x is Expression) {
        els.add(expr(x));
      } else {
        todo('list element ${x.runtimeType}');
      }
    }
    return '[]$elemType{${els.join(', ')}}';
  }

  String setOrMap(SetOrMapLiteral e) {
    final ty = e.staticType;
    if (ty is! InterfaceType) return 'nil';
    final tn = type(ty);
    final els = <String>[];
    for (final x in e.elements) {
      if (x is MapLiteralEntry) {
        els.add('${expr(x.key)}: ${expr(x.value)}');
      } else if (x is Expression) {
        els.add('${expr(x)}: {}');
      } else {
        todo('map element ${x.runtimeType}');
      }
    }
    return '$tn{${els.join(', ')}}';
  }

  bool isAstOrOurs(InterfaceType t) {
    final o = origin(t.element);
    return o == Origin.ast || o == Origin.ours && model.of(t.element) != null;
  }

  bool isConcretePtrNullable(DartType? t) =>
      t is InterfaceType && isNullable(t) && (origin(t.element) == Origin.ours && model.of(t.element) != null || origin(t.element) == Origin.ast) && type(t).startsWith('*');

  /// A nil *Leaf stored in an interface would not compare equal to nil.
  String conv(String s, Expression e, DartType? target) {
    final from = e.staticType;
    if (builderMode && from is InterfaceType && target is InterfaceType && origin(from.element) == Origin.core && origin(target.element) == Origin.core && from.element.name == 'List' && target.element.name == 'List' && from.typeArguments.isNotEmpty && target.typeArguments.isNotEmpty) {
      final ft = type(from.typeArguments.first), tt = type(target.typeArguments.first);
      if (ft != tt && tt != 'any') return 'castSlice[$tt]($s)';
    }
    if (builderMode && from is InterfaceType && origin(from.element) == Origin.ast && (from.element.name == 'NodeListImpl' || from.element.name == 'NodeList') && target is InterfaceType && origin(target.element) == Origin.core && const {'List', 'Iterable'}.contains(target.element.name)) {
      return '$s.Slice()';
    }
    if (target is InterfaceType && (model.of(target.element) != null || origin(target.element) == Origin.ast) && !type(target).startsWith('*') && isConcretePtrNullable(from) && (from as InterfaceType).element != target.element) {
      return 'nilSafe[${type(target)}]($s)';
    }
    return s;
  }

  String exprAs(Expression e, DartType? expected) {
    if (e is ParenthesizedExpression) return exprAs(e.expression, expected);
    if (e is ConditionalExpression && expected is InterfaceType && model.of(expected.element) != null) {
      final ty = type(expected);
      return 'func() $ty { if ${expr(e.condition)} { return ${exprAs(e.thenExpression, expected)} }; return ${exprAs(e.elseExpression, expected)} }()';
    }
    return conv(expr(e), e, expected);
  }

  String conditional(ConditionalExpression e) {
    final ty = type(e.staticType);
    return 'func() $ty { if ${expr(e.condition)} { return ${expr(e.thenExpression)} }; return ${expr(e.elseExpression)} }()';
  }

  String isExpr(IsExpression e) {
    final target = e.type.type;
    final v = expr(e.expression);
    final neg = e.notOperator != null;
    String test;
    if (target == null) {
      test = 'false';
    } else if (target is InterfaceType && origin(target.element) == Origin.scanner) {
      final n = target.element.name;
      switch (n) {
        case 'ErrorToken':
          test = '$v.IsErrorToken()';
        case 'BeginToken':
          test = '$v.IsBeginToken()';
        case 'Token':
          test = 'func() bool { _, ok := any($v).(*scanner.Token); return ok }()';
        case 'StringToken':
          test = '$v.IsStringToken()';
        case 'KeywordToken':
          test = '$v.IsKeywordToken()';
        case 'CommentToken':
          test = '$v.IsCommentToken()';
        case 'UnmatchedToken':
          test = '($v.IsErrorToken() && $v.ErrorCode().Name == "UnmatchedToken")';
        case 'SyntheticToken':
        case 'SyntheticStringToken':
        case 'SyntheticBeginToken':
        case 'SyntheticKeywordToken':
          test = '$v.IsSyntheticToken()';
        default:
          test = '($v != nil /*is $n*/)';
          todo('is $n');
      }
    } else if (target is InterfaceType && isNull(target)) {
      test = '$v == nil';
    } else if (builderMode && target is InterfaceType && origin(target.element) == Origin.core && target.element.name == 'List' && type(target) == '[]any') {
      test = 'isList($v)';
    } else if (builderMode && target is InterfaceType && (origin(target.element) == Origin.ast || origin(target.element) == Origin.ours) && !isNullable(target)) {
      test = 'func() bool { _, ok := any($v).(${type(target)}); return ok }()';
    } else {
      final ty = type(target);
      test = 'func() bool { _, ok := any($v).($ty); return ok }()';
    }
    return neg ? '!($test)' : test;
  }

  bool isNull(InterfaceType t) => t.element.name == 'Null';

  String asExpr(AsExpression e) {
    final target = e.type.type;
    final v = expr(e.expression);
    if (builderMode && target != null) {
      final from = e.expression.staticType;
      final nullable = isNullable(target);
      if (target is InterfaceType && origin(target.element) == Origin.core && const {'List', 'Iterable'}.contains(target.element.name)) {
        return '${nullable ? 'castSliceNil' : 'castSlice'}[${type(target.typeArguments.first)}]($v)';
      }
      if (target is InterfaceType && origin(target.element) == Origin.core && const {'int', 'bool', 'String'}.contains(target.element.name) && !nullable) {
        return 'cast[${type(target)}]($v)';
      }
      if (target is InterfaceType && origin(target.element) == Origin.core && const {'int', 'bool', 'String'}.contains(target.element.name)) {
        return 'castNil[${type(target)}]($v)';
      }
      if (target is InterfaceType && target.element.name == 'Object') return v;
      if (target is InterfaceType && origin(target.element) != Origin.core) {
        final ty = type(target);
        final fromSame = from is InterfaceType && from.element == target.element;
        if (fromSame) return v;
        return '${nullable ? 'castNil' : 'cast'}[$ty]($v)';
      }
    }
    if (target is InterfaceType && origin(target.element) == Origin.ours) {
      final ci = model.of(target.element);
      if (ci != null) {
        final ty = type(target);
        return 'any($v).($ty)';
      }
    }
    return v;
  }

  String cascade(CascadeExpression e) {
    final ty = type(e.staticType);
    final saved = recv;
    final b = StringBuffer('func() $ty { _c := ${expr(e.target)}; ');
    for (final s in e.cascadeSections) {
      b.write(cascadeSection(s, '_c'));
      b.write('; ');
    }
    b.write('return _c }()');
    recv = saved;
    return b.toString();
  }

  String cascadeSection(Expression s, String target) {
    if (s is AssignmentExpression) {
      final lhs = s.leftHandSide;
      if (lhs is PropertyAccess || lhs is PrefixedIdentifier || lhs is SimpleIdentifier) {
        final el = lhs is PropertyAccess
            ? lhs.propertyName.element
            : lhs is PrefixedIdentifier
            ? lhs.identifier.element
            : (lhs as SimpleIdentifier).element;
        return assignTo(target, s.writeElement ?? el, s.rightHandSide, s.operator.lexeme, lhs);
      }
    }
    if (s is MethodInvocation) {
      return methodCallOn(target, s);
    }
    if (s is PropertyAccess) {
      return target;
    }
    todo('cascade section ${s.runtimeType}');
    return '/*cascade*/';
  }

  String index(IndexExpression e) {
    final t = e.realTarget;
    final tt = t.staticType;
    final tgt = expr(t);
    if (tt is InterfaceType && origin(tt.element) == Origin.core && tt.element.name == 'String') {
      return 'string($tgt[${expr(e.index)}])';
    }
    if (builderMode && tt is InterfaceType && (origin(tt.element) == Origin.ast || tt.element.name == 'Stack')) return '$tgt.At(${expr(e.index)})';
    return '$tgt[${expr(e.index)}]';
  }

  static const goPrec = {
    '||': 1, '&&': 2, '==': 3, '!=': 3, '<': 3, '<=': 3, '>': 3, '>=': 3,
    '+': 4, '-': 4, '|': 4, '^': 4, '*': 5, '/': 5, '%': 5, '<<': 5, '>>': 5, '&': 5, '~/': 5,
  };

  String operand(Expression x, String parentOp, {required bool left}) {
    final s = expr(x);
    var inner = x;
    while (inner is ParenthesizedExpression) {
      inner = inner.expression;
    }
    if (x is ParenthesizedExpression) return s;
    if (inner is BinaryExpression) {
      final op = inner.operator.lexeme;
      if (op == '??') return s;
      final cp = goPrec[op] ?? 0, pp = goPrec[parentOp] ?? 0;
      if (cp > pp || (cp == pp && left)) return s;
      return '($s)';
    }
    if (inner is ConditionalExpression || inner is AssignmentExpression) return '($s)';
    return s;
  }

  String codeOf(Expression e) {
    final t = e.staticType;
    final n = t is InterfaceType ? t.element.name : null;
    if (n == 'Message' || n == 'MessageCode') return '${expr(e)}.Code';
    if (n == 'Template') return '&${expr(e)}.Code';
    return expr(e);
  }

  String eqExpr(Expression l, Expression r, String op) {
    if (builderMode) {
      final lt = l.staticType, rt = r.staticType;
      if (lt is InterfaceType && lt.element.name == 'Code' || rt is InterfaceType && rt.element.name == 'Code') {
        return '${codeOf(l)} $op ${codeOf(r)}';
      }
    }
    if (r is NullLiteral && builderMode && expr(l).startsWith('pseudoCode(')) return '${expr(l)} $op -1';
    if (r is NullLiteral && builderMode && type(l.staticType) == 'any') return '${op == '!=' ? '!' : ''}isNil(${expr(l)})';
    if (r is NullLiteral) return '${expr(l)} $op nil';
    if (l is NullLiteral) return 'nil $op ${expr(r)}';
    final lt = l.staticType, rt = r.staticType;
    final ln = lt is InterfaceType && isNullable(lt) && lt.element.name == 'String';
    final rn = rt is InterfaceType && isNullable(rt) && rt.element.name == 'String';
    if (ln || rn) {
      final f = (op == '==') ? 'strEq' : '!strEq';
      return '$f(${strPtr(l)}, ${strPtr(r)})';
    }
    final lp = isNullablePrim(lt), rp = isNullablePrim(rt);
    if (lp != rp) {
      final f = (op == '==') ? 'ptrEq' : '!ptrEq';
      return lp ? '$f(${expr(l)}, ${expr(r)})' : '$f(${expr(r)}, ${expr(l)})';
    }
    return '${operand(l, op, left: true)} $op ${operand(r, op, left: false)}';
  }

  String binary(BinaryExpression e) {
    final op = e.operator.lexeme;
    final l = e.leftOperand, r = e.rightOperand;
    switch (op) {
      case '~/':
        return '${operand(l, '/', left: true)} / ${operand(r, '/', left: false)}';
      case '??':
        final ty = type(e.staticType);
        final lt = l.staticType;
        final deref = lt is InterfaceType && (origin(lt.element) == Origin.core && const {'int', 'bool', 'String'}.contains(lt.element.name) || builderMode && (lt.element.name == 'Uri' || lt.element.name == 'Version')) && !ty.startsWith('*');
        return 'func() $ty { if _v := ${expr(l)}; _v != nil { return ${deref ? '*_v' : '_v'} }; return ${builderMode ? exprAs(r, e.staticType) : expr(r)} }()';
      case '==':
      case '!=':
        return eqExpr(l, r, op);
    }
    final lt = l.staticType;
    if (lt is InterfaceType && lt.element.name == 'bool' && origin(lt.element) == Origin.core && (op == '|' || op == '&' || op == '^')) {
      return '${const {'|': 'boolOr', '&': 'boolAnd', '^': 'boolXor'}[op]}(${expr(l)}, ${expr(r)})';
    }
    return '${operand(l, op, left: true)} $op ${operand(r, op, left: false)}';
  }

  String strPtr(Expression e) {
    final ty = e.staticType;
    if (ty is InterfaceType && isNullable(ty)) return expr(e);
    return 'strp(${expr(e)})';
  }

  String prefix(PrefixExpression e) {
    final op = e.operator.lexeme;
    final o = e.operand;
    if (op == '++' || op == '--') {
      final l = lhsRead(o, e.readElement);
      final w = lhsWrite(o, e.readElement, e.writeElement);
      return 'func() ${type(e.staticType)} { $w${op == '++' ? '++' : '--'}; return $l }()';
    }
    if (op == '~') return '^${expr(o)}';
    return '$op${expr(o)}';
  }

  String postfix(PostfixExpression e) {
    final op = e.operator.lexeme;
    if (op == '!') {
      final ot = e.operand.staticType;
      if (ot is InterfaceType && isNullable(ot) && origin(ot.element) == Origin.core && const {'int', 'bool', 'String'}.contains(ot.element.name)) {
        return '(*${expr(e.operand)})';
      }
      if (ot is InterfaceType && origin(ot.element) != Origin.core && ot.element.name != 'Link') return 'nonNull(${expr(e.operand)})';
      return expr(e.operand);
    }
    final l = lhsRead(e.operand, e.readElement);
    final w = lhsWrite(e.operand, e.readElement, e.writeElement);
    return 'func() ${type(e.staticType)} { _p := $l; $w${op == '++' ? '++' : '--'}; return _p }()';
  }

  /// Target of ++/--: a public field of an interface-backed class is written as the raw field.
  String lhsWrite(Expression lhs, Element? readEl, Element? writeEl) {
    final el = writeEl ?? readEl;
    final owner = el is PropertyAccessorElement ? el.enclosingElement : (el is FieldElement ? el.enclosingElement : null);
    final ci = model.of(owner);
    final fname = el is PropertyAccessorElement ? el.variable.name! : (el is FieldElement ? el.name : null);
    if (ci != null && fname != null && ci.hierarchical && !fname.startsWith('_') && lhs is SimpleIdentifier) {
      return fieldAccess(ci, fname, recv, write: true);
    }
    return lhsRead(lhs, readEl);
  }

  /// Read of an assignment target: its own element is null in compound forms.
  String lhsRead(Expression lhs, Element? el) {
    if (lhs is SimpleIdentifier) return identifier(lhs, el);
    if (lhs is PrefixedIdentifier && el != null && lhs.prefix.element is! PrefixElement && lhs.prefix.element is! InterfaceElement) {
      return memberOf(expr(lhs.prefix), el, lhs.identifier, lhs.prefix.staticType);
    }
    if (lhs is PropertyAccess && el != null && lhs.realTarget is! SuperExpression) {
      return memberOf(expr(lhs.realTarget), el, lhs.propertyName, lhs.realTarget.staticType);
    }
    return expr(lhs);
  }

  String assignmentExpr(AssignmentExpression e) {
    if (e.operator.lexeme == '=') {
      final rt = e.rightHandSide.staticType;
      final isNull = rt == null || (rt is InterfaceType && rt.element.name == 'Null');
      final from = isNull ? e.writeType : rt;
      final vty = type(from);
      final s = assignmentStmtWith(e, '_v', from);
      return 'func() $vty { var _v $vty = ${expr(e.rightHandSide)}; $s; return _v }()';
    }
    final ty = type(e.writeType);
    final s = assignmentStmt(e);
    final lhs = lhsRead(e.leftHandSide, e.readElement ?? e.writeElement);
    return 'func() $ty { $s; return $lhs }()';
  }

  /// Assignment as a statement (no trailing semicolon).
  String assignmentStmt(AssignmentExpression e) => assignmentStmtWith(e, null, null);

  String assignmentStmtWith(AssignmentExpression e, String? rStr, DartType? rType) {
    final lhs = e.leftHandSide;
    final op = e.operator.lexeme;
    if (builderMode && op == '??=' && e.rightHandSide is ThrowExpression) {
      return 'if ${expr(lhs)} == nil { ${throwStmt(e.rightHandSide as ThrowExpression)} }';
    }
    Element? el;
    String? target;
    if (lhs is PropertyAccess) {
      el = e.writeElement ?? lhs.propertyName.element;
      target = expr(lhs.realTarget);
    } else if (lhs is PrefixedIdentifier) {
      el = e.writeElement ?? lhs.identifier.element;
      target = expr(lhs.prefix);
      if (lhs.prefix.element is InterfaceElement) target = null;
    } else if (lhs is SimpleIdentifier) {
      el = e.writeElement ?? lhs.element;
      target = null;
    } else if (lhs is IndexExpression) {
      final l = expr(lhs);
      final r = rStr ?? expr(e.rightHandSide);
      return compound(l, op, r, e);
    }
    return assignTo(target, el, e.rightHandSide, op, lhs, rStr: rStr, rType: rType);
  }

  String compound(String l, String op, String r, Object? e) {
    switch (op) {
      case '=':
        return '$l = $r';
      case '??=':
        return 'if $l == nil { $l = $r }';
      case '~/=':
        return '$l /= $r';
      case '|=':
        return '$l = $l || $r';
      case '&=':
        return '$l = $l && $r';
      default:
        return '$l $op $r';
    }
  }

  DartType? varType(Element? el) {
    if (el is LocalVariableElement) return el.type;
    if (el is FormalParameterElement) return el.type;
    if (el is FieldElement) return el.type;
    if (el is PropertyAccessorElement) return el.variable.type;
    return null;
  }

  String assignTo(String? target, Element? el, Expression rhs, String op, Expression lhsNode, {String? rStr, DartType? rType}) {
    final vt = varType(el);
    var r = rStr != null ? (vt == null ? rStr : wrapFor(rStr, rType, vt)) : (vt == null ? expr(rhs) : valueFor(rhs, vt));
    // Setter or field on a translated class.
    if (el is SetterElement || el is FieldElement || el is PropertyAccessorElement) {
      final dynamic ed = el;
      final v = el is PropertyAccessorElement ? el.variable : (el as FieldElement);
      final owner = ed.enclosingElement as Element?;
      final ci = model.of(owner);
      final isExplicitSetter = el is SetterElement && !el.isOriginVariable;
      if (builderMode && origin(el) == Origin.ast) {
        final fname = v.name!;
        final tt = target ?? recv;
        if (op != '=') {
          final cur = '$tt.${capitalize(fname)}()';
          final nv = op == '??=' ? 'func() ${type(v.type)} { if $cur != nil { return $cur }; return $r }()' : '$cur ${op.substring(0, op.length - 1)} $r';
          return '$tt.Set${capitalize(fname)}($nv)';
        }
        return '$tt.Set${capitalize(fname)}($r)';
      }
      if (origin(el) == Origin.scanner) {
        final name = (ed.name as String).replaceAll('=', '');
        final goName = scannerMemberName(name, write: true);
        if (goName.endsWith('()')) {
          final m = goName.substring(0, goName.length - 2);
          final tt = target ?? recv;
          return '$tt.$m($r)';
        }
        final tt = target ?? recv;
        return compound('$tt.$goName', op, r, null as dynamic);
      }
      if (ci != null) {
        final fname = v.name!;
        final tt = target ?? ((ed.isStatic as bool) ? '' : recv);
        if (ed.isStatic as bool) {
          final sn = staticName(ci, fname);
          return compound(sn, op, r, null as dynamic);
        }
        if (isExplicitSetter) {
          return '$tt.Set${capitalize(memberGoName(fname).replaceFirstMapped(RegExp(r'^.'), (m) => m[0]!.toUpperCase()))}($r)';
        }
        if (ci.hierarchical && !fname.startsWith('_') && target != null && target != recv) {
          final cur = '$target.${capitalize(fname)}()';
          final nv = op == '=' ? r : op == '??=' ? 'func() ${type(v.type)} { if $cur != nil { return $cur }; return $r }()' : '$cur ${op.substring(0, op.length - 1)} $r';
          return '$target.Set${capitalize(fname)}($nv)';
        }
        final access = fieldAccess(ci, fname, tt, write: true);
        return compound(access, op, r, null as dynamic);
      }
    }
    if (el is LocalVariableElement || el is FormalParameterElement) {
      return compound(renames[el] ?? localName(el!.name!), op, r, null as dynamic);
    }
    if (el is TopLevelVariableElement) {
      return compound(topLevelName(el.name!), op, r, null as dynamic);
    }
    if (el == null && lhsNode is SimpleIdentifier) {
      return compound(localName(lhsNode.name), op, r, null as dynamic);
    }
    if (builderMode && lhsNode is PropertyAccess && lhsNode.propertyName.name == 'last') {
      final t = expr(lhsNode.realTarget);
      return '$t[len($t)-1] = $r';
    }
    if (builderMode && lhsNode is PrefixedIdentifier && lhsNode.identifier.name == 'last') {
      final t = expr(lhsNode.prefix);
      return '$t[len($t)-1] = $r';
    }
    todo('assign to ${el.runtimeType} $lhsNode');
    return '/*assign*/ ${expr(lhsNode)} = $r';
  }

  String fieldAccess(ClassInfo ci, String dartName, String target, {bool write = false}) {
    final isPublic = !dartName.startsWith('_');
    if (ci.hierarchical && isPublic && !plainClasses.contains(ci.name)) {
      // Public fields of hierarchy classes are unexported with accessor methods.
      if (write) return '$target.${lower(dartName)}';
      return '$target.${capitalize(dartName)}()';
    }
    return '$target.${memberGoName(dartName)}';
  }

  String staticName(ClassInfo ci, String name) {
    final base = ci.typeName;
    if (name.startsWith('_')) return '${lower(base)}${capitalize(name.substring(1))}';
    return '${capitalize(base)}${capitalize(name)}';
  }

  String currentPkg = 'parser';

  String topLevelName(String name) {
    if (currentPkg == 'diag') return memberGoName(name);
    final n = name.startsWith('_') ? name.substring(1) : name;
    return goKeywords.contains(n) ? '${n}_' : n;
  }

  // ----------------------------------------------------------- identifiers

  String identifier(SimpleIdentifier n, [Element? forced]) {
    final el = forced ?? n.element;
    if (el == null) {
      return localName(n.name);
    }
    if (el is LocalVariableElement || el is FormalParameterElement) {
      usedLocals.add(el);
      final base = renames[el] ?? localName(el.name!);
      final dt = (el as dynamic).type as DartType;
      final st = forced == null ? n.staticType : null;
      if (st is InterfaceType && dt is InterfaceType) {
        if (isNullable(dt) && !isNullable(st) && origin(dt.element) == Origin.core && const {'int', 'bool', 'String'}.contains(dt.element.name)) {
          return '(*$base)';
        }
        if (dt.element != st.element && model.of(st.element) != null && model.of(dt.element) != null) {
          return '$base.(${type(st)})';
        }
        if (builderMode && st.element.name == 'List' && origin(st.element) == Origin.core && type(st) == '[]any' && dt.element.name == 'Object') {
          return 'anyList($base)';
        }
        if (builderMode && dt.element != st.element && (isAstOrOurs(st) || origin(st.element) == Origin.scanner || origin(st.element) == Origin.core && const {'List'}.contains(st.element.name)) && (isAstOrOurs(dt) || dt.element.name == 'Object' || dt.element.name == 'SyntacticEntity')) {
          return '$base.(${type(st)})';
        }
      }
      return base;
    }
    if (el is LocalFunctionElement) return localName(el.name!);
    if (el is PropertyAccessorElement && el.enclosingElement is LibraryElement) {
      final s = originName(el, el.variable.name!);
      return el.isOriginVariable ? s : '$s()';
    }
    if (el is PropertyAccessorElement || el is FieldElement || el is MethodElement) {
      final owner = el.enclosingElement;
      final isStatic = (el as dynamic).isStatic as bool;
      if (origin(el) == Origin.scanner) {
        if (isStatic) return scannerStatic(el);
        return '$recv.${scannerMemberName(el.name!)}';
      }
      final ci = model.of(owner);
      if (ci != null) {
        final name = el is PropertyAccessorElement ? el.variable.name! : el.name!;
        if (isStatic) {
          if (el is MethodElement || (el is GetterElement && !el.isOriginVariable)) return '${staticName(ci, name)}()';
          return staticName(ci, name);
        }
        if (el is MethodElement) {
          return methodRef(ci, el, recv);
        }
        if (el is GetterElement && !el.isOriginVariable) {
          final c = cls;
          final virt = c != null && c.hasChildren && recv == 'this' && c.overriddenBelow(el.name!);
          return '$recv.${virt ? '${c.selfField}.' : ''}${memberGoName(el.name!)}()';
        }
        return fieldAccess(ci, name, recv);
      }
      if (owner is EnumElement) {
        if (el is GetterElement && !el.isOriginVariable) return '$recv.${memberGoName(el.name!)}()';
        if (el is MethodElement) return '$recv.${methodGoName(el.name!)}';
        if (el.name == 'name') return '$recv.Name()';
        if (el.name == 'index') return '$recv.Index()';
        return '$recv.${memberGoName(el.name!)}()';
      }
      if (el.name == 'runtimeType') return 'dartTypeName($recv)';
      todo('identifier ${el.runtimeType} ${el.name} in ${owner?.name}');
    }
    if (el is TopLevelVariableElement) {
      return originName(el, el.name!);
    }
    if (el is GetterElement && el.enclosingElement is LibraryElement) {
      final v = el.variable.name!;
      return originName(el, v);
    }
    if (el is TopLevelFunctionElement) return originName(el, el.name!);
    if (el is ClassElement || el is EnumElement) return (el as InterfaceElement).name!;
    todo('identifier ${el.runtimeType} ${n.name}');
    return localName(n.name);
  }

  String originName(Element el, String name) {
    if (builderMode && (el.library?.uri.toString() ?? '').startsWith('package:analyzer/src/diagnostic/diagnostic')) {
      imports.add('diagnostic');
      return 'diagnostic.${capitalize(name)}';
    }
    if (origin(el) == Origin.scanner) {
      imports.add('scanner');
      if (name.startsWith(r'$')) return 'scanner.C_${name.substring(1)}';
      return 'scanner.${capitalize(name)}';
    }
    final uri = el.library?.uri.toString() ?? '';
    if (uri.contains('/messages/')) {
      imports.add('diag');
      return 'diag.${memberGoName(name)}';
    }
    return topLevelName(name);
  }

  String methodRef(ClassInfo ci, MethodElement m, String target) {
    // A method value (tear-off) used without a call.
    return '$target.${memberGoName(m.name!)}';
  }

  String scannerStatic(Element el) {
    imports.add('scanner');
    final owner = el.enclosingElement!.name!;
    final name = el is PropertyAccessorElement ? el.variable.name! : el.name!;
    if (owner == 'TokenType') return 'scanner.TokenType${camelFromScreaming(name)}';
    if (owner == 'Keyword') {
      if (name == 'values') return 'scanner.KeywordValues';
      return 'scanner.Keyword${camelFromScreaming(name)}';
    }
    return 'scanner.$owner${capitalize(name)}';
  }

  String scannerMemberName(String dartName, {bool write = false, bool isType = false}) {
    const special = {
      'isEof': 'IsEOF()',
      'beforeSynthetic': 'BeforeSynthetic()',
      'endGroup': 'EndGroup()',
      'precedingComments': 'PrecedingComments()',
      'lexeme': 'Lexeme()',
      'isA': 'IsA',
    };
    if (write) {
      const w = {
        'precedingComments': 'SetPrecedingComments()',
        'beforeSynthetic': 'SetBeforeSynthetic()',
        'endGroup': 'SetEndGroup()',
      };
      if (w.containsKey(dartName)) return w[dartName]!;
    }
    final cap = capitalize(dartName);
    if (isType) {
      if (api.typeFields.contains(cap)) return cap;
      if (api.typeMethods.contains(cap)) return '$cap()';
    } else {
      if (api.tokenFields.contains(cap)) return cap;
      if (special.containsKey(dartName)) return special[dartName]!;
      if (api.tokenMethods.contains(cap)) return '$cap()';
    }
    if (api.tokenFields.contains(cap) || api.typeFields.contains(cap)) return cap;
    if (special.containsKey(dartName)) return special[dartName]!;
    if (api.tokenMethods.contains(cap) || api.typeMethods.contains(cap)) return '$cap()';
    todo('scanner member $dartName');
    return '$cap /*scanner?*/';
  }

  String prefixed(PrefixedIdentifier n) {
    final el = n.identifier.element;
    final pre = n.prefix.element;
    if (pre is PrefixElement) {
      return identifier(n.identifier);
    }
    if (pre is InterfaceElement && (el is PropertyAccessorElement || el is FieldElement || el is MethodElement)) {
      // Static access: Class.member
      return identifierStatic(el!, pre);
    }
    return memberOf(expr(n.prefix), el, n.identifier, n.prefix.staticType);
  }

  String identifierStatic(Element el, InterfaceElement owner) {
    if (origin(el) == Origin.scanner) return scannerStatic(el);
    final ci = model.of(owner);
    if (owner is EnumElement) {
      final name = el is PropertyAccessorElement ? el.variable.name! : el.name!;
      var q = '';
      if (builderMode && ci == null) {
        final u = owner.library.uri.toString();
        q = u.contains('/messages/') ? 'diag.' : 'parser.';
        imports.add(u.contains('/messages/') ? 'diag' : 'parser');
      }
      if (name == 'values') return '$q${ClassInfo.goTypeName(owner.name!)}Values';
      return '$q${ClassInfo.goTypeName(owner.name!)}${capitalize(name)}';
    }
    if (ci != null) {
      final name = el is PropertyAccessorElement ? el.variable.name! : el.name!;
      if (el is MethodElement || (el is GetterElement && !el.isOriginVariable)) return '${staticName(ci, name)}()';
      return staticName(ci, name);
    }
    final nm = owner.name!;
    final name = el is PropertyAccessorElement ? el.variable.name! : el.name!;
    if (builderMode && origin(owner) == Origin.parserPkg) {
      imports.add('parser');
      if (el is MethodElement || (el is GetterElement && !el.isOriginVariable)) return 'parser.$nm${capitalize(name)}()';
      return 'parser.$nm${capitalize(name)}';
    }
    if (builderMode && nm == 'ExperimentStatus' && name == 'currentVersion') {
      imports.add('features');
      return 'features.CurrentVersion';
    }
    if (builderMode && (nm == 'Feature' || nm == 'ExperimentalFeatures')) {
      imports.add('features');
      return 'features.Feature${capitalize(name)}';
    }
    if (builderMode && nm == 'ParameterKind') {
      imports.add('ast');
      return 'ast.ParameterKind${camelFromScreaming(name)}';
    }
    if (nm == 'ExperimentalFlag') return 'ExperimentalFlag${capitalize(name)}';
    if (origin(owner) == Origin.core) {
      todo('static core $nm.$name');
    }
    return '$nm${capitalize(name)}';
  }

  String propertyAccess(PropertyAccess e) {
    final tgt = e.realTarget;
    final nullAware = e.isNullAware;
    final el = e.propertyName.element;
    if (tgt is SuperExpression) {
      return memberOf(superRecv(el), el, e.propertyName, tgt.staticType);
    }
    final s = memberOf(expr(tgt), el, e.propertyName, tgt.staticType);
    if (nullAware) {
      final ty = type(e.staticType);
      final tv = expr(tgt);
      var inner = memberOf('_t', el, e.propertyName, tgt.staticType);
      if (ty == '*string' || ty == '*int' || ty == '*bool') inner = 'ptr($inner)';
      return 'func() $ty { if _t := $tv; _t != nil { return $inner }; return ${zeroOf(e.staticType)} }()';
    }
    return s;
  }

  String zeroOf(DartType? t) {
    if (t == null) return 'nil';
    final ty = type(t);
    if (ty == 'int') return '0';
    if (ty == 'bool') return 'false';
    if (ty == 'string') return '""';
    if (ty == 'float64') return '0';
    if (ty.startsWith('*') || ty.startsWith('[]') || ty.startsWith('map') || ty == 'any') return 'nil';
    if (t is InterfaceType && t.element is EnumElement) return '0';
    if (t is InterfaceType && model.of(t.element) != null) return 'nil';
    return 'nil';
  }

  String superRecv(Element? el) {
    final ci = cls;
    if (ci?.parent != null) return '$recv.${ci!.parent!.structName}';
    return recv;
  }

  /// Member read (property / getter / field) on an already translated target.
  String memberOf(String target, Element? el, SimpleIdentifier id, DartType? targetType) {
    if (el == null) {
      todo('unresolved member ${id.name}');
      return '$target.${memberGoName(id.name)}';
    }
    final name = el is PropertyAccessorElement ? el.variable.name! : el.name!;
    if (targetType is InterfaceType && origin(targetType.element) == Origin.core) {
      return coreProperty(target, targetType, name, el);
    }
    if (targetType is RecordType) {
      if (targetType.namedFields.any((f) => f.name == name)) return '$target.${capitalize(name)}';
      return '$target.F${name.substring(1).isEmpty ? 0 : int.parse(name.substring(1)) - 1}';
    }
    if (name == 'assertionMessage') return 'AssertionMessage($target)';
    if (origin(el) == Origin.scanner || (targetType is InterfaceType && origin(targetType.element) == Origin.scanner)) {
      return '$target.${scannerMemberName(name, isType: isTypeLike(targetType))}';
    }
    if (builderMode && name == 'pseudoSharedCode') return 'pseudoCode($target)';
    if (builderMode && el.enclosingElement?.name == 'Stack' && el is! MethodElement) return '$target.${capitalize(name)}()';
    if (builderMode && (origin(el) == Origin.ast || targetType is InterfaceType && origin(targetType.element) == Origin.ast)) {
      return astMember(target, el, name);
    }
    if (builderMode && origin(el) == Origin.parserPkg && el.enclosingElement is InterfaceElement) {
      final owner = el.enclosingElement!.name!;
      final cn = capitalize(name);
      final methods = goApi!.parserMethods[owner] ?? {};
      if (el is MethodElement) return '$target.$cn';
      return methods.contains(cn) ? '$target.$cn()' : '$target.$cn';
    }
    final owner = el.enclosingElement;
    final ci = model.of(owner);
    if (targetType is InterfaceType && targetType.element is EnumElement) {
      if (name == 'name') return '$target.Name()';
      if (name == 'index') return '$target.Index()';
      if (el is MethodElement) return '$target.${methodGoName(name)}';
      return '$target.${memberGoName(name)}()';
    }
    if (ci != null) {
      if (el is MethodElement) return '$target.${methodGoName(el.name!)}';
      if (el is GetterElement && !el.isOriginVariable) return '$target.${memberGoName(el.name!)}()';
      if (owner is EnumElement) {
        if (name == 'name') return '$target.Name()';
        if (name == 'index') return '$target.Index()';
      }
      return fieldAccess(ci, name, target);
    }
    if (owner is EnumElement) {
      if (name == 'name') return '$target.Name()';
      if (name == 'index') return '$target.Index()';
      if (el is MethodElement) return '$target.${memberGoName(name)}';
      if (el is GetterElement && !el.isOriginVariable) return '$target.${memberGoName(name)}()';
    }
    final on = owner?.name;
    if (on == 'Message' || on == 'MessageCode' || on == 'Code' || on == 'Template') {
      return '$target.${capitalize(name)}';
    }
    if (on == 'ExperimentalFlag') return '$target.${capitalize(name)}';
    if (on == 'Link') {
      if (name == 'isEmpty') return '$target.IsEmpty()';
      if (name == 'isNotEmpty') return '$target.IsNotEmpty()';
      return '$target.${capitalize(name)}';
    }
    todo('member $name on ${owner?.name} (${targetType})');
    return '$target.${capitalize(name)}';
  }

  String astMember(String target, Element el, String name) {
    switch (name) {
      case 'length':
        return '$target.Len()';
      case 'isEmpty':
        return '$target.IsEmpty()';
      case 'isNotEmpty':
        return '!$target.IsEmpty()';
      case 'first':
        return '$target.First()';
      case 'last':
        return '$target.Last()';
      case 'runtimeType':
        return 'dartTypeName($target)';
      case 'childEntities':
        imports.add('ast');
        return 'ast.EntitiesOf($target)';
    }
    if (el is MethodElement) return '$target.${capitalize(name)}';
    return '$target.${capitalize(name)}()';
  }

  bool isTypeLike(DartType? t) =>
      t is InterfaceType && origin(t.element) == Origin.scanner && (t.element.name == 'TokenType' || t.element.name == 'Keyword');

  String coreProperty(String target, InterfaceType tt, String name, Element el) {
    final tn = tt.element.name;
    switch (name) {
      case 'length':
        return 'len($target)';
      case 'isEmpty':
        return '(len($target) == 0)';
      case 'isNotEmpty':
        return '(len($target) > 0)';
      case 'first':
        return '$target[0]';
      case 'last':
        return '$target[len($target)-1]';
      case 'runtimeType':
        return 'dartStr($target)';
      case 'name':
        if (tn == 'Enum') return '$target.Name()';
      case 'firstOrNull':
        return 'firstOrNull($target)';
      case 'lastOrNull':
        return 'lastOrNull($target)';
      case 'singleOrNull':
        return 'singleOrNull($target)';
      case 'flattenedToList':
        return 'flatten($target)';
      case 'nonNulls':
        return 'nonNulls($target)';
      case 'reversed':
        return 'reversed($target)';
    }
    todo('core property $tn.$name');
    return '$target.${capitalize(name)}';
  }

  // ------------------------------------------------------------------ calls

  String functionExpressionInvocation(FunctionExpressionInvocation e) {
    final fn = e.function;
    final ft = fn.staticType;
    final params = ft is FunctionType ? ft.formalParameters : <FormalParameterElement>[];
    return '${expr(fn)}(${args(e.argumentList, params)})';
  }

  String methodInvocation(MethodInvocation e) {
    final tgt = e.realTarget;
    final mel = e.methodName.element;
    if (builderMode && mel is MethodElement && !mel.isStatic && mel.typeParameters.isNotEmpty) {
      final targs = (e.typeArgumentTypes ?? []).map(type).join(', ');
      final targTypes = e.typeArgumentTypes ?? [];
      typeSubst = {for (var i = 0; i < mel.typeParameters.length && i < targTypes.length; i++) mel.typeParameters[i].name!: type(targTypes[i])};
      final a = args(e.argumentList, mel.formalParameters);
      typeSubst = {};
      final r = tgt == null || tgt is SuperExpression ? recv : expr(tgt);
      return '${methodGoName(mel.name!)}[$targs]($r${a.isEmpty ? '' : ', $a'})';
    }
    if (tgt == null) {
      return implicitCall(e);
    }
    if (tgt is SuperExpression) {
      final el = e.methodName.element;
      return methodCallOn(superRecv(el), e, isSuper: true);
    }
    if (e.isNullAware) {
      final ty = type(e.staticType);
      final tv = expr(tgt);
      var inner = methodCallOn('_t', e);
      if (ty.isEmpty) return 'func() { if _t := $tv; _t != nil { $inner } }()';
      if (ty.startsWith('*') && ty != '*scanner.Token' && ty != '*scanner.TokenType' && ty.length <= 8) inner = 'ptr($inner)';
      return 'func() $ty { if _t := $tv; _t != nil { return $inner }; return ${zeroOf(e.staticType)} }()';
    }
    // Static call: Class.method(...) or prefix.function(...)
    final tel = tgt is SimpleIdentifier ? tgt.element : (tgt is PrefixedIdentifier ? tgt.identifier.element : null);
    if (tel is PrefixElement) {
      return implicitCall(e, prefixed: true);
    }
    if (tel is InterfaceElement && (tgt is SimpleIdentifier || tgt is PrefixedIdentifier)) {
      return staticCall(tel, e);
    }
    return methodCallOn(expr(tgt), e, targetNode: tgt);
  }

  String staticCall(InterfaceElement owner, MethodInvocation e) {
    final el = e.methodName.element;
    final params = el is ExecutableElement ? el.formalParameters : <FormalParameterElement>[];
    final a = args(e.argumentList, params);
    if (origin(owner) == Origin.scanner) {
      imports.add('scanner');
      return 'scanner.${owner.name}${capitalize(e.methodName.name)}($a)';
    }
    if (origin(owner) == Origin.core) return coreStatic(owner, e, a);
    final ci = model.of(owner);
    if (owner is EnumElement) return '${owner.name}${capitalize(e.methodName.name)}($a)';
    if (ci != null) return '${staticName(ci, e.methodName.name)}($a)';
    todo('static call ${owner.name}.${e.methodName.name}');
    return '${owner.name}${capitalize(e.methodName.name)}($a)';
  }

  String coreStatic(InterfaceElement owner, MethodInvocation e, String a) {
    final n = '${owner.name}.${e.methodName.name}';
    switch (n) {
      case 'List.filled':
        return 'dartFilled($a)';
      case 'double.parse':
        return 'dartDoubleParse($a)';
    }
    todo('core static $n');
    return '/*$n*/($a)';
  }

  /// Call without a target: method on this, top-level function, local function or closure.
  String implicitCall(MethodInvocation e, {bool prefixed = false}) {
    final el = e.methodName.element;
    final name = e.methodName.name;
    final params = el is ExecutableElement
        ? el.formalParameters
        : (e.methodName.staticType is FunctionType ? (e.methodName.staticType as FunctionType).formalParameters : <FormalParameterElement>[]);
    final a = args(e.argumentList, params);
    if (name == 'identical') {
      final xs = e.argumentList.arguments;
      return '(${eqExpr(xs[0] as Expression, xs[1] as Expression, '==')})';
    }
    if (builderMode && name == 'internalProblem') return 'internalProblem($a)';
    if (el is MethodElement && !el.isStatic) {
      final ci = model.of(el.enclosingElement);
      if (origin(el) == Origin.scanner) return '$recv.${scannerMemberName(name)}($a)'.replaceAll('()($a)', '($a)');
      return methodCallOnClass(recv, ci, el, a);
    }
    if (el is MethodElement && el.isStatic) {
      final ci = model.of(el.enclosingElement);
      if (ci != null) return '${staticName(ci, name)}($a)';
    }
    if (el is LocalFunctionElement) return '${localName(name)}($a)';
    if (el is FormalParameterElement || el is LocalVariableElement) return '${localName(name)}($a)';
    if (el is TopLevelFunctionElement) {
      if (origin(el) == Origin.scanner) {
        imports.add('scanner');
        return 'scanner.${capitalize(name)}($a)';
      }
      if (origin(el) == Origin.core) return coreFunction(name, a, e);
      final uri = el.library.uri.toString();
      if (uri.contains('/messages/')) {
        imports.add('diag');
        return 'diag.${memberGoName(name)}($a)';
      }
      if (builderMode && origin(el) == Origin.parserPkg && !localFuncs.contains(name)) {
        imports.add('parser');
        return 'parser.${capitalize(name)}($a)';
      }
      return '${topLevelName(name)}($a)';
    }
    if (el is GetterElement) {
      // calling a getter's result
      return '${identifier(e.methodName)}($a)';
    }
    todo('implicit call ${el.runtimeType} $name');
    return '${memberGoName(name)}($a)';
  }

  String coreFunction(String name, String a, MethodInvocation e) {
    switch (name) {
      case 'print':
        imports.add('fmt');
        return 'fmt.Println($a)';
      case 'min':
      case 'max':
        return '$name($a)';
    }
    todo('core function $name');
    return '$name($a)';
  }

  static const localFuncs = {'intFromToken', 'doubleFromToken', 'internalProblem'};

  String methodGoName(String n) => n == 'toString' ? 'String' : memberGoName(n);

  String methodCallOnClass(String target, ClassInfo? ci, MethodElement el, String a) {
    final name = el.name!;
    final c = cls;
    if (c != null && c.hasChildren && target == recv && recv == 'this' && c.overriddenBelow(name)) {
      return '$target.${c.selfField}.${methodGoName(name)}($a)';
    }
    return '$target.${methodGoName(name)}($a)';
  }

  String methodCallOn(String target, MethodInvocation e, {Expression? targetNode, bool isSuper = false}) {
    final el = e.methodName.element;
    final name = e.methodName.name;
    final tt = targetNode?.staticType;
    // Function-typed field or getter being called: obj.field(args)
    final ftype = e.methodName.staticType;
    final params = el is ExecutableElement
        ? el.formalParameters
        : (ftype is FunctionType ? ftype.formalParameters : <FormalParameterElement>[]);
    if (tt is InterfaceType && origin(tt.element) == Origin.core) {
      return coreMethod(target, tt, e, targetNode!);
    }
    final a = args(e.argumentList, params);
    if (el is MethodElement && origin(el) == Origin.scanner || (tt is InterfaceType && origin(tt.element) == Origin.scanner)) {
      final m = scannerMemberName(name, isType: isTypeLike(tt));
      return '$target.${m.endsWith('()') ? m.substring(0, m.length - 2) : m}($a)';
    }
    if (builderMode && name == 'withArguments') return '$target.WithArguments($a)';
    if (builderMode && el is MethodElement && el.enclosingElement is ExtensionElement && (el.enclosingElement as ExtensionElement).extendedType is InterfaceType && origin(((el.enclosingElement as ExtensionElement).extendedType as InterfaceType).element) == Origin.ast) {
      imports.add('ast');
      return 'ast.${capitalize(name)}($target${a.isEmpty ? '' : ', $a'})';
    }
    if (el is MethodElement) {
      final ci = model.of(el.enclosingElement);
      if (isSuper) return '$target.${memberGoName(name)}($a)';
      if (el.enclosingElement is EnumElement || tt is InterfaceType && tt.element is EnumElement) {
        return '$target.${memberGoName(name)}($a)';
      }
      return methodCallOnClass(target, ci, el, a);
    }
    if (el is GetterElement || el is FieldElement || el == null) {
      // obj.callableField(args)
      final owner = el?.enclosingElement;
      final ci = model.of(owner);
      final nm = el is PropertyAccessorElement ? el.variable.name! : name;
      if (owner?.name == 'Template' && nm == 'withArguments') return '$target.WithArguments($a)';
      if (ci != null) return '${fieldAccess(ci, nm, target)}($a)';
      if (el is PropertyAccessorElement && origin(el) == Origin.ours) return '$target.${capitalize(nm)}($a)';
    }
    todo('method call ${el.runtimeType} $name on ${tt}');
    return '$target.${memberGoName(name)}($a)';
  }

  /// The assignable form of a list expression: the raw field behind an accessor, the variable behind a promotion.
  String lvalueOf(Expression tnode, String target) {
    Element? el;
    String? owner;
    if (tnode is SimpleIdentifier) {
      el = tnode.element;
      owner = recv;
      if (el is LocalVariableElement || el is FormalParameterElement) return renames[el] ?? localName(el!.name!);
    } else if (tnode is PrefixedIdentifier) {
      el = tnode.identifier.element;
      owner = expr(tnode.prefix);
    } else if (tnode is PropertyAccess) {
      el = tnode.propertyName.element;
      owner = expr(tnode.realTarget);
    }
    final f = el is PropertyAccessorElement ? el.variable : el;
    if (f is FieldElement && !f.isStatic) {
      final ci = model.of(f.enclosingElement);
      if (ci != null && ci.hierarchical && owner != recv && !f.name!.startsWith('_') && (tnode is PrefixedIdentifier ? tnode.prefix.staticType : tnode is PropertyAccess ? tnode.realTarget.staticType : null) is InterfaceType && model.of(((tnode is PrefixedIdentifier ? tnode.prefix.staticType : (tnode as PropertyAccess).realTarget.staticType) as InterfaceType).element)?.hasChildren == true) {
        return 'SET:$owner|${capitalize(f.name!)}';
      }
      if (ci != null) return fieldAccess(ci, f.name!, owner!, write: true);
    }
    return target;
  }

  String coreMethod(String target, InterfaceType tt, MethodInvocation e, Expression tnode) {
    final tn = tt.element.name;
    final name = e.methodName.name;
    final xs = [for (final a in e.argumentList.arguments) a is NamedArgument ? a.argumentExpression : a as Expression];
    String x(int i) => expr(xs[i]);
    if (tn == 'Uri' && name == 'isScheme') return 'uriIsScheme($target, ${x(0)})';
    if (tn == 'String') {
      switch (name) {
        case 'startsWith':
          imports.add('strings');
          return 'strings.HasPrefix($target, ${x(0)})';
        case 'endsWith':
          imports.add('strings');
          return 'strings.HasSuffix($target, ${x(0)})';
        case 'contains':
          imports.add('strings');
          return 'strings.Contains($target, ${x(0)})';
        case 'substring':
          return xs.length == 1 ? '$target[${x(0)}:]' : '$target[${x(0)}:${x(1)}]';
        case 'codeUnitAt':
          return 'int($target[${x(0)}])';
        case 'indexOf':
          imports.add('strings');
          return 'strings.Index($target, ${x(0)})';
        case 'toLowerCase':
          imports.add('strings');
          return 'strings.ToLower($target)';
        case 'toUpperCase':
          imports.add('strings');
          return 'strings.ToUpper($target)';
        case 'toString':
          return target;
        case 'trim':
          imports.add('strings');
          return 'strings.TrimSpace($target)';
        case 'split':
          imports.add('strings');
          return 'strings.Split($target, ${x(0)})';
        case 'replaceAll':
          imports.add('strings');
          return 'strings.ReplaceAll($target, ${x(0)}, ${x(1)})';
        case 'padLeft':
          return 'dartPadLeft($target, ${x(0)}, ${xs.length > 1 ? x(1) : '" "'})';
      }
    }
    final lv = builderMode ? lvalueOf(tnode, target) : target;
    if (builderMode && lv.startsWith('SET:')) {
      final parts = lv.substring(4).split('|');
      String set(String v) => '/*stmt*/ ${parts[0]}.Set${parts[1]}($v)';
      switch (name) {
        case 'add':
          return set('append($target, ${x(0)})');
        case 'addAll':
          return set('append($target, ${x(0)}...)');
        case 'insert':
          return set('dartInsert($target, ${x(0)}, ${x(1)})');
      }
    }
    if (tn == 'List' || tn == 'Iterable') {
      switch (name) {
        case 'add':
          return '/*stmt*/ $lv = append($target, ${x(0)})';
        case 'addAll':
          return '/*stmt*/ $lv = append($target, ${x(0)}...)';
        case 'contains':
          return 'dartContains($target, ${x(0)})';
        case 'insert':
          return '/*stmt*/ $lv = dartInsert($target, ${x(0)}, ${x(1)})';
        case 'removeLast':
          if (builderMode) return 'dartRemoveLast(&$lv)';
          return '/*stmt*/ $lv = $target[:len($target)-1]';
        case 'removeAt':
          return 'dartRemoveAt(&$lv, ${x(0)})';
        case 'clear':
          return '/*stmt*/ $lv = $target[:0]';
        case 'toList':
          return target;
        case 'join':
          if (builderMode) return 'dartJoin($target, ${x(0)})';
          imports.add('strings');
          return 'strings.Join($target, ${x(0)})';
      }
    }
    if (tn == 'StringBuffer') {
      switch (name) {
        case 'write':
          return '$target.WriteString(${stringOf(xs[0])})';
        case 'writeln':
          return xs.isEmpty ? '$target.WriteString("\\n")' : '$target.WriteString(${stringOf(xs[0])} + "\\n")';
        case 'toString':
          return '$target.String()';
      }
    }
    if (tn == 'Set') {
      switch (name) {
        case 'contains':
          return 'func() bool { _, ok := $target[${x(0)}]; return ok }()';
        case 'add':
          if (builderMode) return 'setAdd($target, ${x(0)})';
          return '/*stmt*/ $target[${x(0)}] = struct{}{}';
      }
    }
    if (tn == 'Map') {
      switch (name) {
        case 'containsKey':
          return 'func() bool { _, ok := $target[${x(0)}]; return ok }()';
      }
    }
    if (name == 'toString') return 'dartStr($target)';
    todo('core method $tn.$name');
    return '$target.${capitalize(name)}(${xs.map(expr).join(', ')})';
  }

  String creation(InstanceCreationExpression e) {
    final c = e.constructorName.element;
    final tyEl = c?.enclosingElement;
    final name = e.constructorName.name?.name;
    final params = c?.formalParameters ?? <FormalParameterElement>[];
    scannerCall = tyEl != null && origin(tyEl) == Origin.scanner;
    final a = args(e.argumentList, params);
    scannerCall = false;
    if (tyEl == null) {
      todo('creation unresolved ${e.constructorName}');
      return 'nil';
    }
    switch (origin(tyEl)) {
      case Origin.scanner:
        imports.add('scanner');
        var cn = tyEl.name!;
        if (cn == 'SimpleToken') cn = 'Token';
        var goName = name == null ? 'New$cn' : 'New$cn${capitalize(name)}';
        if (cn == 'Token' && name == 'eof') goName = 'NewEOFToken';
        if (cn == 'StringToken') goName = 'NewStringTokenImplFromString';
        return 'scanner.$goName($a)';
      case Origin.core:
        final n = tyEl.name;
        if (n == 'StringBuffer') {
          imports.add('strings');
          return '&strings.Builder{}';
        }
        if (n == 'List' && name == 'filled') {
          if (builderMode && e.staticType is InterfaceType) {
            final et = type((e.staticType as InterfaceType).typeArguments.first);
            final xs = e.argumentList.arguments.whereType<Expression>().toList();
            final fill = xs[1] is NullLiteral ? '*new($et)' : expr(xs[1]);
            return 'dartFilled[$et](${expr(xs[0])}, $fill)';
          }
          return 'dartFilled($a)';
        }
        if (n == 'StateError' || n == 'ArgumentError' || n == 'UnsupportedError' || n == 'Exception' || n == 'UnimplementedError') {
          return a.isEmpty ? '"error"' : a;
        }
        if (n == 'List' || n == 'Set' || n == 'Map') {
          return '${type(e.staticType)}{}';
        }
        todo('creation core $n');
        return 'nil';
      case Origin.ours:
        final nm = tyEl.name!;
        if (nm == 'Message' || nm == 'MessageCode' || nm == 'Template') return diagCreation(nm, e);
        if (nm == 'Link') return '(${type(e.staticType)})(nil)';
        final ci = model.of(tyEl);
        final base = ClassInfo.goTypeName(nm);
        if (name == null) return 'New${capitalize(base)}($a)';
        return 'New${capitalize(base)}${capitalize(name)}($a)';
      case Origin.ast:
        return astCreation(tyEl, e);
      case Origin.parserPkg:
        if (const {'NullValue', 'ParserRecovery'}.contains(tyEl.name)) return 'New${tyEl.name}($a)';
        imports.add('parser');
        return 'parser.New${capitalize(ClassInfo.goTypeName(tyEl.name!))}${name == null ? '' : capitalize(name)}($a)';
      case Origin.other:
        final on = tyEl.name!;
        if (on == 'LinkedHashMap' || on == 'HashMap') return '${type(e.staticType)}{}';
        if (builderMode && on == 'FastaErrorReporter') return 'New$on($a)';
        if (builderMode && on == 'Version') {
          imports.add('features');
          final xs = [for (final a in e.argumentList.arguments) expr(a as Expression)];
          return 'features.Version{Major: ${xs[0]}, Minor: ${xs[1]}, Patch: ${xs[2]}}';
        }
        todo('creation other $on');
        return 'nil';
    }
  }

  /// A node constructor: the arguments follow the Go constructor's parameters, which are the Dart ones sorted by name.
  String astCreation(Element tyEl, InstanceCreationExpression e) {
    final api = goApi!;
    imports.add('ast');
    final g = astName(tyEl.name!);
    final params = api.astCtors[g];
    if (params == null) {
      todo('ast creation $g');
      return 'nil';
    }
    final c = e.constructorName.element;
    final byName = {for (final p in c?.formalParameters ?? <FormalParameterElement>[]) p.name!: p};
    final named = <String, Expression>{};
    for (final a in e.argumentList.arguments) {
      if (a is NamedArgument) named[a.name.lexeme] = a.argumentExpression;
    }
    final out = <String>[];
    for (final gp in params) {
      final dn = gp.endsWith('_') ? gp.substring(0, gp.length - 1) : gp;
      final v = named[dn];
      final p = byName[dn];
      if (v == null) {
        todo('missing argument $dn for $g');
        out.add('nil');
      } else {
        out.add(argExpr(v, p!));
      }
    }
    return 'ast.New$g(${out.join(', ')})';
  }

  String diagCreation(String nm, InstanceCreationExpression e) {
    imports.add('diag');
    final pos = <Expression>[];
    final named = <String, Expression>{};
    for (final a in e.argumentList.arguments) {
      if (a is NamedArgument) {
        named[a.name.lexeme] = a.argumentExpression;
      } else {
        pos.add(a as Expression);
      }
    }
    String opt(String k) => named[k] == null ? '""' : expr(named[k]!);
    if (nm == 'MessageCode') {
      return 'diag.NewMessageCode(${expr(pos[0])}, ${opt('problemMessage')}, ${opt('correctionMessage')})';
    }
    if (nm == 'Template') {
      return 'diag.NewTemplate(${expr(pos[0])}, ${expr(named['withArguments']!)})';
    }
    final argsLit = named['arguments'];
    var al = 'nil';
    if (argsLit is SetOrMapLiteral) {
      al = '[]diag.Arg{${[for (final x in argsLit.elements) if (x is MapLiteralEntry) '{${expr(x.key)}, ${expr(x.value)}}'].join(', ')}}';
    }
    return 'diag.NewMessage(${expr(pos[0])}, ${opt('problemMessage')}, ${opt('correctionMessage')}, $al)';
  }

  /// Arguments in parameter order, with defaults filled in.
  String args(ArgumentList list, List<FormalParameterElement> params, {List<String> extraPositional = const [], Map<String, String> extraNamed = const {}}) {
    final positional = <Expression>[];
    final named = <String, Expression>{};
    for (final a in list.arguments) {
      if (a is NamedArgument) {
        named[a.name.lexeme] = a.argumentExpression;
      } else {
        positional.add(a as Expression);
      }
    }
    if (params.isEmpty) {
      return [...positional.map(expr), ...(named.keys.toList()..sort()).map((k) => expr(named[k]!))].join(', ');
    }
    final out = <String>[];
    var pi = 0;
    for (final p in canonEl(params)) {
      if (p.isPositional) {
        if (pi < positional.length) {
          out.add(argExpr(positional[pi], p));
          pi++;
        } else if (pi - positional.length < extraPositional.length) {
          out.add(extraPositional[pi - positional.length]);
          pi++;
        } else if (p.isOptional) {
          out.add(defaultOf(p));
        } else {
          out.add('/*missing*/nil');
        }
      } else {
        final v = named[p.name];
        if (v != null) {
          out.add(argExpr(v, p));
        } else if (extraNamed.containsKey(p.name)) {
          out.add(extraNamed[p.name]!);
        } else {
          out.add(defaultOf(p));
        }
      }
    }
    return out.join(', ');
  }

  String argExpr(Expression e, FormalParameterElement p) {
    final s = exprAs(e, p.type);
    // A nil literal for a pointer-like parameter is fine; string/int/bool literals to pointer params need a pointer.
    final pt = p.type;
    if (scannerCall && pt is InterfaceType && pt.element.name == 'int') return e is NullLiteral ? '-1' : s;
    if (pt is InterfaceType && isNullable(pt) && origin(pt.element) == Origin.core) {
      final n = pt.element.name;
      final st = e.staticType;
      if ((n == 'String' || n == 'int' || n == 'bool') && e is! NullLiteral && !(st is InterfaceType && isNullable(st))) {
        return 'ptr($s)';
      }
    }
    return s;
  }

  bool scannerCall = false;

  String defaultOf(FormalParameterElement p) {
    final d = p.defaultValueCode;
    if (d == null || d == 'null') {
      final t = p.type;
      if (scannerCall && t is InterfaceType && t.element.name == 'int') return '-1';
      return 'nil';
    }
    if (d == 'true' || d == 'false') return d;
    if (RegExp(r'^-?\d+$').hasMatch(d)) return d;
    if (d.startsWith("'") || d.startsWith('"')) return quote(d.substring(1, d.length - 1));
    if (d == 'const []') return 'nil';
    final dm = RegExp(r'^diag\.(\w+)$').firstMatch(d);
    if (dm != null) {
      imports.add('diag');
      return 'diag.${capitalize(dm[1]!)}';
    }
    final m = RegExp(r'^(\w+)\.(\w+)$').firstMatch(d);
    if (m != null) {
      for (final ci in model.infos.values) {
        if (ci.name == m[1]) return staticName(ci, m[2]!);
      }
      return '${m[1]}${capitalize(m[2]!)}';
    }
    if (RegExp(r'^[a-z]\w*$').hasMatch(d)) return topLevelName(d);
    final km = RegExp(r'^const (\w+)\(\)$').firstMatch(d);
    if (km != null) return 'nil';
    todo('default value $d');
    return '/*$d*/nil';
  }

  // ---------------------------------------------------------------- closures

  String functionExpression(FunctionExpression e) {
    final params = e.parameters?.parameters ?? [];
    final ps = [for (final p in params) '${localName(p.name?.lexeme ?? '_')} ${type(p.declaredFragment?.element.type)}'];
    final ft = e.staticType;
    final rt = ft is FunctionType ? ft.returnType : null;
    final ret = rt == null ? '' : type(rt);
    final savedRet = retType;
    retType = rt;
    final body = funcBodyStr(e.body, rt);
    retType = savedRet;
    return 'func(${ps.join(', ')}) $ret {\n$body}';
  }

  String switchExpression(SwitchExpression e) {
    final ty = type(e.staticType);
    final b = StringBuffer('func() $ty { switch ${expr(e.expression)} {\n');
    for (final c in e.cases) {
      final pat = c.guardedPattern.pattern;
      if (pat is ConstantPattern || pat is LogicalOrPattern) {
        b.write('case ${patternValues(pat).join(', ')}: return ${exprAs(c.expression, e.staticType)}\n');
      } else if (pat is WildcardPattern) {
        b.write('default: return ${exprAs(c.expression, e.staticType)}\n');
      } else {
        todo('switch expr pattern ${pat.runtimeType}');
      }
    }
    final hasDefault = e.cases.any((c) => c.guardedPattern.pattern is WildcardPattern);
    b.write(hasDefault ? '} }()' : '}; panic("unreachable") }()');
    return b.toString();
  }
}

