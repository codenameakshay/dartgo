// Generates internal/ast/nodes_g.go and its test from the analyzer's ast.dart.
//
//   dart run bin/astgen.dart <ast.dart> <out dir>
//
// The node classes, their properties, constructor parameters and child entity
// order are read from the Dart source: every concrete node carries a
// @GenerateNodeImpl(childEntitiesOrder: [...]) annotation or a hand written
// _childEntities getter. Properties the resolver fills in (elements, types,
// scopes) are not generated.
import 'dart:io';
import 'v1.dart';

import 'package:analyzer/dart/analysis/utilities.dart';
import 'package:analyzer/dart/ast/ast.dart';

const skipClasses = {
  'ConstantContextForExpressionImpl', 'NodeListImpl', 'GenerateNodeImpl', 'AstNodeImpl',
  'RewrittenMethodInvocationImpl',
};

// Dart types of properties that are plain data, with their Go types.
const dataTypes = {
  'bool': 'bool',
  'int': 'int',
  'double': 'float64',
  'String': 'string',
  'ParameterKind': 'ParameterKind',
  'LineInfo': '*LineInfo',
  'FeatureSet': '*features.FeatureSet',
  'LibraryLanguageVersion': 'features.LibraryLanguageVersion',
  'MdCodeBlock': '*MdCodeBlock',
  'DocImport': '*DocImport',
  'DocDirective': 'DocDirective',
};

const ctorParamToProp = {'comment': 'documentationComment'};
const propRenames = {'functionTyped': 'functionTypedSuffix'};

// Methods whose body is not derived from the entity order.
const customBegin = {'Comment': 'n.tokens[0]'};
const customEnd = {'Comment': 'n.tokens[len(n.tokens)-1]'};
const customEntities = {'FormalParameterList'};
const customOffset = {'CompilationUnit'};

const goKeywords = {
  'break', 'case', 'chan', 'const', 'continue', 'default', 'defer', 'else', 'fallthrough', 'for', 'func',
  'go', 'goto', 'if', 'import', 'interface', 'map', 'package', 'range', 'return', 'select', 'struct',
  'switch', 'type', 'var', 'len', 'cap', 'new', 'make', 'copy', 'string', 'int', 'bool', 'nil', 'true',
  'false', 'append', 'error', 'any', 'print', 'min', 'max', 'clear', 'panic', 'recover', 'delete', 'close',
};

String cap(String s) => s[0].toUpperCase() + s.substring(1);
String low(String s) => s[0].toLowerCase() + s.substring(1);
String fieldName(String s) => goKeywords.contains(s) ? '${s}_' : s;
String strip(String n) => n.endsWith('Impl') ? n.substring(0, n.length - 4) : n;

class Cls {
  final String name;
  final bool isMixin;
  final bool isConcrete;
  final String? ext;
  final List<String> withs, impls, ons;
  final List<ClassMember> members;
  final bool annotated;
  final List<String> order;
  final Map<String, int> groups;
  Cls(this.name, this.isMixin, this.isConcrete, this.ext, this.withs, this.impls, this.ons, this.members, this.annotated, this.order, [this.groups = const {}]);

  Iterable<String> get supers => [if (ext != null) ext!, ...withs, ...impls, ...ons];
}

enum Kind { token, node, list, tokens, data }

class Prop {
  final String name;
  final Kind kind;
  final String goType; // element type for lists
  final bool nullable;
  final bool settable;
  String? ctorName;
  Prop(this.name, this.kind, this.goType, this.nullable, this.settable);
  String get field => fieldName(name);
  String get method => cap(name);
  // Go type of the struct field.
  String get fieldType => kind == Kind.list ? 'NodeList[$goType]' : kind == Kind.tokens ? '[]*scanner.Token' : goType;
  // Go type of a constructor parameter.
  String get paramType => kind == Kind.list ? '[]$goType' : fieldType;
  // Go type of the getter result.
  String get getType => kind == Kind.list ? '*NodeList[$goType]' : fieldType;
}

class Ent {
  final String kind, name, prop;
  Ent(this.kind, this.name, this.prop);
}

// Members of the public API the resolver-free tree still has: the category
// interface gets the signature and every member node the body.
class Extra {
  final String category, sig;
  final String Function(String node) body;
  Extra(this.category, this.sig, this.body);
}

// Getters whose Dart implementation overrides the stored property.
const overriddenGetters = {
  // VariableDeclarationImpl.documentationComment falls back to the declaration around it.
  'VariableDeclaration.DocumentationComment': 'return variableDeclarationDocumentationComment(n)',
};

final extras = [
  Extra('PrimaryConstructorDeclaration', 'IsComplete() bool', (n) => 'return n.propIsComplete()'),
  Extra('RegularFormalParameter', 'IsDeclaringFieldTypeInferred() bool', (n) => 'return n.propIsDeclaringFieldTypeInferred()'),
  Extra('Argument', 'ArgumentExpression() Expression', (n) => n == 'NamedArgument' ? 'return n.argumentExpression' : 'return n'),
  Extra('RecordLiteralField', 'FieldExpression() Expression', (n) => n == 'RecordLiteralNamedField' ? 'return n.expression' : 'return n'),
  Extra('Expression', 'IsAssignable() bool', (n) => 'return ${const {'SimpleIdentifier', 'PrefixedIdentifier', 'IndexExpression', 'PropertyAccess'}.contains(n)}'),
  for (final m in ['IsNamed', 'IsOptional', 'IsOptionalNamed', 'IsOptionalPositional', 'IsPositional', 'IsRequired', 'IsRequiredNamed', 'IsRequiredPositional'])
    Extra('FormalParameter', '$m() bool', (n) => 'return n.kind.$m()'),
  // What the formatter reads through the interfaces. A node that already has the
  // member as a property keeps it; the others get the body here.
  Extra('AnnotatedNode', 'Metadata() *NodeList[*Annotation]', (n) => 'return &n.metadata'),
  Extra('AnnotatedNode', 'DocumentationComment() *Comment', (n) => 'return n.documentationComment'),
  Extra('FunctionBody', 'Keyword() *scanner.Token', (n) => 'return nil'),
  Extra('FunctionBody', 'Star() *scanner.Token', (n) => 'return nil'),
  Extra('FunctionBody', 'IsAsynchronous() bool', (n) => 'return n.propIsAsynchronous()'),
  Extra('FunctionBody', 'IsGenerator() bool', (n) => 'return n.propIsGenerator()'),
  Extra('ClassBody', 'Members() *NodeList[ClassMember]', (n) => 'return &emptyClassMembers'),
  Extra('EnumBody', 'Constants() *NodeList[*EnumConstantDeclaration]', (n) => 'return &emptyEnumConstants'),
  Extra('EnumBody', 'Members() *NodeList[ClassMember]', (n) => 'return &emptyClassMembers'),
  Extra('ClassNamePart', 'TypeName() *scanner.Token', (n) => 'return n.typeName'),
  Extra('ClassNamePart', 'TypeParameters() *TypeParameterList', (n) => 'return n.typeParameters'),
  Extra('RecordTypeAnnotationField', 'Name() *scanner.Token', (n) => 'return n.name'),
  Extra('Identifier', 'Name() string', (n) => n == 'SimpleIdentifier' ? 'return n.token.Lexeme()' : 'return n.prefix.Name() + "." + n.identifier.Name()'),
  Extra('StringLiteral', 'StringValue() *string', (n) => const {
        'SimpleStringLiteral': 'return &n.value',
        'AdjacentStrings': 'return adjacentStringsValue(n)',
      }[n] ?? 'return nil'),
  Extra('SingleStringLiteral', 'IsMultiline() bool', (n) => 'return hand${n}_isMultiline(n)'),
  Extra('Expression', 'ToSource() string', (n) => 'return nodeToSource(n)'),
  Extra('Expression', 'InConstantContext() bool', (n) => 'return n.propInConstantContext()'),
  Extra('Expression', 'UnParenthesized() Expression', (n) => n == 'ParenthesizedExpression' ? 'return unParenthesizedExpression(n)' : 'return n'),
  Extra('Expression', 'Precedence() Precedence', (n) => 'return expressionPrecedence(n)'),
  Extra('DartPattern', 'UnParenthesized() DartPattern', (n) => n == 'ParenthesizedPattern' ? 'return unParenthesizedPattern(n)' : 'return n'),
  Extra('DartPattern', 'Precedence() PatternPrecedence', (n) => 'return patternPrecedence(n)'),
];

// State the linker writes on nodes, by Go node name: field name and its model type.
const resolutionFields = {
  'Annotation': [('elementAnnotation', 'ElementAnnotationImpl'), ('element', 'Element')],
  'PrimaryConstructorBody': [('formalParameterInitializerScope', 'Scope')],
  'Comment': [('nameScope', 'Scope')],
  'ClassDeclaration': [('declaredFragment', 'ClassFragmentImpl'), ('nameScope', 'Scope'), ('bodyScope', 'Scope')],
  'ClassTypeAlias': [('declaredFragment', 'ClassFragmentImpl'), ('typeParameterScope', 'Scope')],
  'CompilationUnit': [('declaredFragment', 'LibraryFragmentImpl'), ('nameScope', 'Scope')],
  'ConstructorDeclaration': [('declaredFragment', 'ConstructorFragmentImpl'), ('formalParameterInitializerScope', 'Scope'), ('notInitializedFields', '[]model.FieldElement')],
  'EnumConstantDeclaration': [('declaredFragment', 'FieldFragmentImpl'), ('constructorElement', 'InternalConstructorElement')],
  'EnumDeclaration': [('declaredFragment', 'EnumFragmentImpl'), ('nameScope', 'Scope'), ('bodyScope', 'Scope')],
  'ExtensionDeclaration': [('declaredFragment', 'ExtensionFragmentImpl'), ('nameScope', 'Scope'), ('bodyScope', 'Scope')],
  'ExtensionTypeDeclaration': [('declaredFragment', 'ExtensionTypeFragmentImpl'), ('nameScope', 'Scope'), ('bodyScope', 'Scope')],
  'FieldFormalParameter': [('declaredFragment', 'FormalParameterFragmentImpl'), ('scope', 'Scope')],
  'RegularFormalParameter': [('declaredFragment', 'FormalParameterFragmentImpl'), ('scope', 'Scope')],
  'SuperFormalParameter': [('declaredFragment', 'FormalParameterFragmentImpl'), ('scope', 'Scope')],
  'FunctionDeclaration': [('declaredFragment', 'ExecutableFragmentImpl'), ('nameScope', 'Scope')],
  'FunctionExpression': [('declaredFragment', 'ExecutableFragmentImpl')],
  'MethodDeclaration': [('declaredFragment', 'ExecutableFragmentImpl'), ('nameScope', 'Scope'), ('typeParameterScope', 'Scope')],
  'FunctionTypeAlias': [('declaredFragment', 'TypeAliasFragmentImpl')],
  'GenericTypeAlias': [('declaredFragment', 'TypeAliasFragmentImpl'), ('nameScope', 'Scope')],
  'GenericFunctionType': [('declaredFragment', 'GenericFunctionTypeFragmentImpl'), ('type', 'TypeImpl'), ('nameScope', 'Scope')],
  'MixinDeclaration': [('declaredFragment', 'MixinFragmentImpl'), ('nameScope', 'Scope'), ('bodyScope', 'Scope')],
  'PrimaryConstructorDeclaration': [('declaredFragment', 'ConstructorFragmentImpl'), ('notInitializedFields', '[]model.FieldElement')],
  'TypeParameter': [('declaredFragment', 'TypeParameterFragmentImpl')],
  'VariableDeclaration': [('declaredFragment', 'VariableFragmentImpl'), ('initializerScope', 'Scope')],
  'NamedType': [('element', 'Element'), ('type', 'TypeImpl')],
  'RecordTypeAnnotation': [('type', 'TypeImpl')],
  'ImportPrefixReference': [('element', 'Element')],
  'SimpleIdentifier': [('element', 'Element'), ('staticType', 'TypeImpl'), ('tearOffTypeArgumentTypes', '[]model.TypeImpl'), ('scopeLookupResult', 'ScopeLookupResult')],
  'SuperConstructorInvocation': [('element', 'InternalConstructorElement')],
  'LibraryDirective': [('element', 'LibraryElement')],
  'ExportDirective': [('libraryExport', 'LibraryExportImpl')],
  'ImportDirective': [('libraryImport', 'LibraryImportImpl')],
  'PartDirective': [('partInclude', 'PartIncludeImpl')],
  'AnonymousBlockBody': [('bodyContext', 'any')],
  'AnonymousMethodInvocation': [('declaredFragment', 'LocalFunctionFragmentImpl')],
  'AssignedVariablePattern': [('element', 'Element')],
  'AssignmentExpression': [('element', 'InternalMethodElement')],
  'BinaryExpression': [('element', 'MethodElement'), ('staticInvokeType', 'FunctionTypeImpl')],
  'BreakStatement': [('target', 'Node')],
  'ContinueStatement': [('target', 'Node')],
  'CatchClauseParameter': [('declaredFragment', 'LocalVariableFragmentImpl')],
  'Configuration': [('resolvedUri', 'DirectiveUri')],
  'ConstructorFieldInitializer': [('fieldElement', 'FieldElementImpl')],
  'ConstructorName': [('element', 'InternalConstructorElement')],
  'DeclaredIdentifier': [('declaredFragment', 'LocalVariableFragmentImpl')],
  'DeclaredVariablePattern': [('declaredFragment', 'BindPatternVariableFragmentImpl')],
  'DotShorthandConstructorInvocation': [('element', 'ConstructorElementImpl')],
  'ExtensionOverride': [('element', 'ExtensionElementImpl'), ('typeArgumentTypes', '[]model.DartType'), ('extendedType', 'TypeImpl')],
  'ForEachPartsWithIdentifier': [('write', 'NamedWriteResolution')],
  'ForEachPartsWithPattern': [('variables', '[]model.BindPatternVariableElementImpl')],
  'FunctionExpressionInvocation': [('element', 'ExecutableElement')],
  'FunctionReference': [('typeArgumentTypes', '[]model.TypeImpl')],
  'GuardedPattern': [('variables', '*model.OrderedMap[string, model.PatternVariableElementImpl]')],
  'ImplicitCallReference': [('element', 'MethodElement'), ('typeArgumentTypes', '[]model.DartType')],
  'IndexExpression': [('element', 'MethodElement')],
  'Label': [('declaredFragment', 'LabelFragmentImpl')],
  'LabelReference': [('element', 'LabelElement')],
  'ListPattern': [('requiredType', 'TypeImpl')],
  'MapPattern': [('requiredType', 'TypeImpl')],
  'MethodInvocation': [('methodNameType', 'DartType')],
  'PatternAssignment': [('patternTypeSchema', 'TypeImpl')],
  'PatternField': [('element', 'Element')],
  'PatternVariableDeclaration': [('patternTypeSchema', 'TypeImpl'), ('elements', '[]model.BindPatternVariableElementImpl')],
  'PostfixExpression': [('element', 'MethodElement')],
  'PrefixExpression': [('element', 'MethodElement')],
  'RedirectingConstructorInvocation': [('element', 'ConstructorElementImpl')],
  'RelationalPattern': [('element', 'MethodElement')],
  'SetOrMapLiteral': [('resolvedKind', 'SetOrMapKind'), ('contextType', 'InterfaceType')],
};

// Resolution state of an abstract class or mixin, given to every concrete
// node that inherits it. A node's own entry above wins on a name clash.
const resolutionInherited = {
  'StatementImpl': [('mayCompleteNormally', 'bool')],
  'ExpressionImpl': [('staticType', 'TypeImpl')],
  'InvocationExpressionImpl': [('typeArgumentTypes', '[]model.TypeImpl'), ('staticInvokeType', 'TypeImpl')],
  'CompoundAssignmentExpressionImpl': [('readElement', 'Element'), ('writeElement', 'Element'), ('readType', 'TypeImpl'), ('writeType', 'TypeImpl')],
  'DartPatternImpl': [('matchedValueType', 'TypeImpl')],
  'FunctionBodyImpl': [('localVariableInfo', '*LocalVariableInfo'), ('bodyContext', 'any')],
  'FormalParameterImpl': [('explicitFragmentType', 'TypeImpl')],
  'AstNodeWithNameScopeMixin': [('nameScope', 'Scope')],
};

// Resolution state with hand written accessors (internal/ast/resolution.go).
const resolutionPrivate = {
  'ArgumentList': [('correspondingStaticParameters', '[]model.InternalFormalParameterElement')],
  'SwitchStatement': [('memberGroups', '[]*SwitchStatementCaseGroup')],
};

// Getters of resolution fields that the analyzer computes, by node and field.
const resolutionGetters = {
  'Annotation': {'element': 'return handAnnotation_element(n)'},
};

// Go type of a resolution field: a bare name is a model type.
String resType(String t) =>
    t.contains('.') || t.startsWith('[]') || t.startsWith('*') || const {'Node', 'any', 'bool', 'NamedWriteResolution', 'SetOrMapKind'}.contains(t) ? t : 'model.$t';

// Accessors the category interfaces of those nodes share.
const resolutionCategories = {
  'Statement': ['MayCompleteNormally() bool', 'SetMayCompleteNormally(bool)'],
  'FormalParameter': ['DeclaredFragment() model.FormalParameterFragmentImpl', 'SetDeclaredFragment(model.FormalParameterFragmentImpl)', 'Scope() model.Scope', 'SetScope(model.Scope)', 'ExplicitFragmentType() model.TypeImpl', 'SetExplicitFragmentType(model.TypeImpl)'],
  'TypeAnnotation': ['Type() model.TypeImpl', 'SetType(model.TypeImpl)'],
  'Expression': ['StaticType() model.TypeImpl', 'SetStaticType(model.TypeImpl)'],
  'InvocationExpression': ['TypeArgumentTypes() []model.TypeImpl', 'SetTypeArgumentTypes([]model.TypeImpl)', 'StaticInvokeType() model.TypeImpl', 'SetStaticInvokeType(model.TypeImpl)'],
  'DartPattern': ['MatchedValueType() model.TypeImpl', 'SetMatchedValueType(model.TypeImpl)'],
  'FunctionBody': ['LocalVariableInfo() *LocalVariableInfo', 'SetLocalVariableInfo(*LocalVariableInfo)', 'BodyContext() any', 'SetBodyContext(any)'],
};

final problems = <String>[];
final classes = <String, Cls>{};
final concrete = <String>[]; // Dart names, source order

String typeName(NamedType t) => t.name.lexeme;

void main(List<String> args) {
  final src = File(args[0]).readAsStringSync();
  final outDir = args[1];
  final unit = parseString(content: src, throwIfDiagnostics: false).unit;
  for (final d in unit.declarations) {
    if (d is ClassDeclaration) {
      if (isV2(d)) continue;
      final name = d.namePart.typeName.lexeme;
      final isConcrete = d.finalKeyword != null && d.abstractKeyword == null && d.sealedKeyword == null && name.endsWith('Impl');
      final ann = d.metadata.where((m) => m.name.name == 'GenerateNodeImpl').toList();
      final order = <String>[];
      final groups = <String, int>{};
      if (ann.isNotEmpty) {
        final text = ann.first.toSource();
        for (final part in text.split('GenerateNodeProperty(').skip(1)) {
          final name = v1Name(RegExp(r"^\s*'(\w+)'").firstMatch(part)![1]!);
          order.add(name);
          final g = RegExp(r'tokenGroupId:\s*(\d+)').firstMatch(part.split(RegExp(r'\)\s*,\s*GenerateNodeProperty|\)\s*,?\s*\]'))[0]);
          if (g != null) groups[name] = int.parse(g[1]!);
        }
      }
      classes[name] = Cls(
        name, false, isConcrete, d.extendsClause?.superclass.name.lexeme,
        [for (final w in d.withClause?.mixinTypes ?? <NamedType>[]) typeName(w)],
        [for (final w in d.implementsClause?.interfaces ?? <NamedType>[]) typeName(w)],
        const [], v1Members(d), ann.isNotEmpty && !(d.body as BlockClassBody).members.any((m) => m is MethodDeclaration && m.name.lexeme == '_childEntities2'), order, groups,
      );
    } else if (d is MixinDeclaration) {
      final name = d.name.lexeme;
      classes[name] = Cls(
        name, true, false, null, const [],
        [for (final w in d.implementsClause?.interfaces ?? <NamedType>[]) typeName(w)],
        [for (final w in d.onClause?.superclassConstraints ?? <NamedType>[]) typeName(w)],
        (d.body as BlockClassBody).members.where(v1Member).toList(), false, const [],
      );
    }
  }
  for (final c in classes.values) {
    if (c.isConcrete && !skipClasses.contains(c.name) && isNode(c.name)) concrete.add(c.name);
  }

  final g = Gen();
  g.run();
  g.genGeneralizing(File(args[0].replaceFirst('lib/src/dart/ast/ast.dart', 'lib/dart/ast/visitor.g.dart')).readAsStringSync());
  if (problems.isNotEmpty) {
    stderr.writeln(problems.toSet().join('\n'));
    exit(1);
  }
  File('$outDir/nodes_g.go').writeAsStringSync(g.out.toString());
  File('$outDir/nodes_g_test.go').writeAsStringSync(g.test.toString());
  File('$outDir/visit_g.go').writeAsStringSync(genVisit(concrete.map(strip).toList()..sort()));
}

final _isNodeMemo = <String, bool>{};
bool isNode(String name) {
  return _isNodeMemo.putIfAbsent(name, () {
    if (name == 'AstNodeImpl') return true;
    final c = classes[name];
    if (c == null) return false;
    return c.supers.any(isNode);
  });
}

// Whether [name] (Dart, with or without Impl) is a node class or category.
String? classFor(String name) {
  if (classes.containsKey('${strip(name)}Impl') && isNode('${strip(name)}Impl')) return '${strip(name)}Impl';
  if (classes.containsKey(name) && isNode(name)) return name;
  return null;
}

final isConcreteName = (String n) => concrete.contains(n.endsWith('Impl') ? n : '${n}Impl');

class Gen {
  final out = StringBuffer();
  final test = StringBuffer();

  String goNodeType(String dartName) {
    final c = classFor(dartName);
    if (c == null) throw 'unknown node type $dartName';
    final base = strip(c);
    if (base == 'AstNode') return 'Node';
    return concrete.contains(c) ? '*$base' : base;
  }

  // Own properties of one class, in declaration order.
  final _own = <String, List<Prop>>{};
  List<Prop> ownProps(String cname) {
    return _own.putIfAbsent(cname, () {
      final c = classes[cname]!;
      final props = <Prop>[];
      for (final m in c.members) {
        if (m is MethodDeclaration && m.isGetter && m.returnType is NamedType &&
            !c.members.whereType<FieldDeclaration>().any((f) => f.fields.variables.any((v) => v.name.lexeme.replaceFirst(RegExp(r'^_'), '') == m.name.lexeme)) &&
            (ownEntities(cname) ?? const <Ent>[]).any((e) => e.prop == m.name.lexeme)) {
          final t = m.returnType as NamedType;
          final tn = typeName(t);
          if (tn == 'Token') {
            props.add(Prop(m.name.lexeme, Kind.token, '*scanner.Token', t.question != null, true));
          } else if (classFor(tn) != null) {
            props.add(Prop(m.name.lexeme, Kind.node, goNodeType(tn), t.question != null, true));
          }
        }
        if (m is! FieldDeclaration || m.isStatic) continue;
        final t = m.fields.type;
        if (t is! NamedType) continue;
        final tn = typeName(t);
        final nullable = t.question != null;
        for (final v in m.fields.variables) {
          var raw = v.name.lexeme;
          var name = raw.startsWith('_') ? raw.substring(1) : raw;
          name = propRenames[name] ?? name;
          final settable = !m.fields.isFinal && !m.fields.isConst;
          Prop? p;
          if (tn == 'Token') {
            p = Prop(name, Kind.token, '*scanner.Token', nullable, settable);
          } else if (tn == 'List' && t.typeArguments?.arguments.length == 1 && (t.typeArguments!.arguments[0] as NamedType).name.lexeme == 'Token') {
            p = Prop(name, Kind.tokens, '*scanner.Token', false, false);
          } else if (tn == 'NodeListImpl') {
            final e = (t.typeArguments!.arguments[0] as NamedType).name.lexeme;
            if (classFor(e) != null) p = Prop(name, Kind.list, goNodeType(e), false, false);
          } else if (tn == 'List' && t.typeArguments?.arguments.length == 1) {
            final e = (t.typeArguments!.arguments[0] as NamedType).name.lexeme;
            if (dataTypes.containsKey(e)) {
              p = Prop(name, Kind.data, '[]${dataTypes[e]}', false, false);
            } else if (classFor(e) != null && cname == 'CompilationUnitImpl') {
              p = Prop(name, Kind.data, '[]${goNodeType(e)}', false, false);
            }
          } else if (dataTypes.containsKey(tn)) {
            p = Prop(name, Kind.data, tn == 'int' && nullable ? '*int' : dataTypes[tn]!, false, settable);
          } else if (classFor(tn) != null && tn != 'AstNodeImpl' && tn != 'AstNode') {
            p = Prop(name, Kind.node, goNodeType(tn), nullable, true);
          }
          if (p != null && !(name == 'parent')) props.add(p);
        }
      }
      return props;
    });
  }

  // Classes from the root down to [cname], mixins after the class that applies them.
  List<String> lineage(String cname) {
    final c = classes[cname]!;
    return [
      if (c.ext != null && classes.containsKey(c.ext)) ...lineage(c.ext!),
      for (final w in c.withs) if (classes.containsKey(w)) ...lineage(w),
      cname,
    ];
  }

  List<Prop> allProps(String cname) {
    final seen = <String>{};
    final out = <Prop>[];
    for (final l in lineage(cname)) {
      for (final p in ownProps(l)) {
        if (seen.add(p.name)) out.add(p);
      }
    }
    return out;
  }

  ConstructorDeclaration? ctorOf(String cname) {
    for (final m in classes[cname]!.members) {
      if (m is ConstructorDeclaration && m.name == null && m.factoryKeyword == null) return m;
    }
    return null;
  }

  // Constructor parameters of a concrete class by Dart name.
  List<MapEntry<String, Prop>> ctorParams(String cname) {
    final props = {for (final p in allProps(cname)) p.name: p};
    final ctor = ctorOf(cname);
    if (ctor == null) {
      final out = [for (final p in props.values) MapEntry(p.name, p)];
      out.sort((a, b) => a.key.compareTo(b.key));
      return out;
    }
    final out = <MapEntry<String, Prop>>[];
    for (final p in ctor.parameters.parameters) {
      final pn = v1Name(p.name!.lexeme);
      if (cname == 'PrimaryConstructorBodyImpl' && pn == 'augmentKeyword') continue;
      var propName = ctorParamToProp[pn] ?? propRenames[pn] ?? pn;
      final prop = props[propName] ?? props[pn];
      if (prop == null) {
        stderr.writeln('note: ctor param $pn of $cname is not generated (resolver state)');
        continue;
      }
      out.add(MapEntry(pn, prop));
    }
    out.sort((a, b) => a.key.compareTo(b.key));
    return out;
  }

  // Entities in the order the class reports them, for each class that defines _childEntities.
  final _ents = <String, List<Ent>>{};
  List<Ent>? ownEntities(String cname) {
    for (final m in classes[cname]!.members) {
      if (m is MethodDeclaration && m.isGetter && m.name.lexeme == '_childEntities') {
        return _ents.putIfAbsent(cname, () => parseEntities(cname, m));
      }
    }
    return null;
  }

  List<Ent> parseEntities(String cname, MethodDeclaration m) {
    Expression? e;
    final body = m.body;
    if (body is ExpressionFunctionBody) {
      e = body.expression;
    } else if (body is BlockFunctionBody && body.block.statements.length == 1 && body.block.statements.first is ReturnStatement) {
      e = (body.block.statements.first as ReturnStatement).expression;
    }
    if (e == null) return [];
    final out = <Ent>[];
    final sections = <MethodInvocation>[];
    while (e is CascadeExpression) {
      sections.addAll(e.cascadeSections.cast<MethodInvocation>());
      e = e.target;
    }
    final result = <Ent>[];
    if (e is PropertyAccess && e.propertyName.name == '_childEntities') {
      result.addAll(superEntities(cname));
    } else if (e is! MethodInvocation || e.methodName.name != 'ChildEntities') {
      throw 'unexpected entity base in $cname: $e';
    }
    for (final s in sections) {
      final a = s.argumentList.arguments;
      final n = (a[0] as StringLiteral).stringValue!;
      final prop = (a[1] as Expression).toSource().replaceAll('_', '');
      result.add(Ent(s.methodName.name, n, prop));
    }
    out.addAll(result);
    return out;
  }

  List<Ent> superEntities(String cname) {
    final c = classes[cname]!;
    for (final w in c.withs.reversed) {
      final r = ownEntities(w);
      if (r != null) return r;
    }
    if (c.ext != null && classes.containsKey(c.ext)) {
      return entities(c.ext!);
    }
    return [];
  }

  List<Ent> entities(String cname) {
    if (customEntities.contains(strip(cname))) {
      final props = {for (final p in allProps(cname)) p.name: p};
      return [
        for (final n in classes[cname]!.order)
          if (props[n] != null)
            Ent(const {Kind.token: 'addToken', Kind.node: 'addNode', Kind.list: 'addNodeList', Kind.tokens: 'addTokenList'}[props[n]!.kind] ?? 'addToken', n, n),
      ];
    }
    return ownEntities(cname) ?? superEntities(cname);
  }

  // Every category (Dart name without Impl) a concrete class belongs to.
  Set<String> categoriesOf(String cname) {
    final out = <String>{};
    final seen = <String>{};
    void visit(String n) {
      final c = classFor(n);
      if (c == null || !seen.add(c)) return;
      final s = strip(c);
      final cl = classes[c]!;
      if (const {'FlowAnalysisRoot', 'InstanceReceiver', 'NamedReceiver', 'TopLevelDeclarationV1OrV2'}.contains(s)) return;
      if (!concrete.contains(c) && !c.startsWith('_') && s != 'AstNode' && (!c.endsWith('Mixin') || c == 'DotShorthandMixin') && c != 'AstNodeWithNameScopeMixin') out.add(s);
      for (final sup in cl.supers) {
        visit(sup);
      }
      // the public interface of the same name
      final pub = classes[s];
      if (pub != null && pub != cl && seen.add(s)) {
        for (final sup in pub.supers) {
          visit(sup);
        }
      }
    }
    visit(cname);
    out.remove(strip(cname));
    return out;
  }

  void run() {
    // All categories in use.
    final cats = <String, Set<String>>{};
    for (final c in concrete) {
      cats[c] = categoriesOf(c);
    }
    final categories = <String>{for (final s in cats.values) ...s}.toList()..sort();
    final names = concrete.map(strip).toList()..sort();

    out.write('''// Code generated by tool/astgen from analyzer ast.dart; DO NOT EDIT.

package ast

import (
	"sync"

	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

''');

    out.write('// NodeKind is the node class, without the Dart Impl suffix.\ntype NodeKind int\n\nconst (\n');
    for (var i = 0; i < names.length; i++) {
      out.write('\tKind${names[i]}${i == 0 ? ' NodeKind = iota' : ''}\n');
    }
    out.write(')\n\nvar kindNames = [...]string{${names.map((n) => '"$n"').join(', ')}}\n\n');
    out.write('func (k NodeKind) String() string { return kindNames[k] }\n\n');
    out.write('// NodeKinds lists every node kind.\nvar NodeKinds = []NodeKind{${names.map((n) => 'Kind$n').join(', ')}}\n\n');

    // Category interfaces.
    for (final cat in categories) {
      final cname = classFor(cat)!;
      final accessors = <String>[];
      for (final p in ownProps(cname)) {
        accessors.add('\t${p.method}() ${p.getType}');
        if (p.kind == Kind.node || ((p.kind == Kind.data || p.kind == Kind.token) && p.settable)) accessors.add('\tSet${p.method}(${p.fieldType})');
      }
      final supers = categoriesOf(cname).toList()..sort();
      for (final e in extras) {
        if (e.category == cat) accessors.add('\t${e.sig}');
      }
      if (cat == 'AnnotatedNode') accessors.add('\tFirstTokenAfterCommentAndMetadata() *scanner.Token');
      for (final a in resolutionCategories[cat] ?? const <String>[]) {
        accessors.add('\t$a');
      }
      out.write('type $cat interface {\n\tNode\n${supers.map((x) => '\t$x\n').join()}\tis$cat()\n${accessors.toSet().join('\n')}${accessors.isEmpty ? '' : '\n'}}\n\n');
    }

    for (final cn in concrete) {
      genClass(cn, cats[cn]!);
    }

    genNewByKind(names);
    genTest(names, cats);
  }

  void genClass(String cn, Set<String> cats) {
    final n = strip(cn);
    final props = allProps(cn);
    final ents = entities(cn);
    final cls = classes[cn]!;
    for (final p in props) {
      for (final reserved in ['parent', 'offset', 'end', 'length', 'nodeKind']) {
        if (p.name == reserved) throw 'property $reserved clashes in $cn';
      }
    }
    out.write('type $n struct {\n\tnodeBase\n');
    for (final p in props) {
      out.write('\t${p.field} ${p.fieldType}\n');
    }
    final res = [...resolutionFields[n] ?? const <(String, String)>[],
      if (const {'AnonymousMethodInvocation', 'DotShorthandConstructorInvocation', 'DotShorthandInvocation', 'DotShorthandPropertyAccess', 'FunctionExpressionInvocation', 'FunctionReference', 'IndexExpression', 'MethodInvocation', 'PostfixExpression', 'PropertyAccess'}.contains(n)) ('isDotShorthand', 'bool'),
    ];
    for (final l in lineage(cn)) {
      for (final f in resolutionInherited[l] ?? const <(String, String)>[]) {
        if (!res.any((r) => r.$1 == f.$1)) res.add(f);
      }
    }
    for (final (name, type) in [...res, ...resolutionPrivate[n] ?? const <(String, String)>[]]) {
      out.write('\t${fieldName(name)} ${resType(type)}\n');
    }
    out.write('}\n\n');
    for (final (name, type) in res) {
      final getter = resolutionGetters[n]?[name] ?? 'return n.${fieldName(name)}';
      out.write('func (n *$n) ${cap(name)}() ${resType(type)} { $getter }\n\n');
      out.write('func (n *$n) Set${cap(name)}(v ${resType(type)}) { n.${fieldName(name)} = v }\n\n');
    }

    // constructor
    final params = ctorParams(cn);
    out.write('func New$n(${[for (final e in params) '${fieldName(e.key)} ${e.value.paramType}'].join(', ')}) *$n {\n\tn := &$n{}\n');
    final given = {for (final e in params) e.value.name: e.key};
    for (final p in props) {
      final a = given[p.name];
      if (a == null) continue;
      final arg = fieldName(a);
      switch (p.kind) {
        case Kind.node:
          out.write('\tif $arg != nil {\n\t\tn.${p.field} = $arg\n\t\t$arg.setParent(n)\n\t}\n');
        case Kind.list:
          out.write('\tn.${p.field}.init(n, $arg)\n');
        default:
          out.write('\tn.${p.field} = $arg\n');
      }
    }
    for (final p in props) {
      if (p.kind == Kind.list && !given.containsKey(p.name)) out.write('\tn.${p.field}.init(n, nil)\n');
    }
    if (cats.contains('Statement')) out.write('\tn.mayCompleteNormally = true\n');
    out.write('\treturn n\n}\n\n');

    out.write('func (n *$n) NodeKind() NodeKind { return Kind$n }\n\n');
    out.write('func (n *$n) Accept(visitor any) any { return dispatchVisit(visitor, n) }\n\n');
    final walksFields = !customEntities.contains(n) && ents.isNotEmpty;
    if (walksFields) {
      out.write('func (n *$n) VisitChildren(visitor any) {\n\tif n.childrenInOrder() {\n\t\tn.acceptChildren(visitor)\n\t\treturn\n\t}\n\tvisitChildren(visitor, n)\n}\n\n');
    } else {
      out.write('func (n *$n) VisitChildren(visitor any) { visitChildren(visitor, n) }\n\n');
    }
    for (final cat in cats) {
      out.write('func (n *$n) is$cat() {}\n\n');
    }
    for (final e in extras) {
      final mname = e.sig.substring(0, e.sig.indexOf('('));
      if ((cats.contains(e.category) || e.category == n) && !props.any((p) => p.method == mname)) {
        out.write('func (n *$n) ${e.sig} {\n\t${e.body(n)}\n}\n\n');
      }
    }
    // accessors
    for (final p in props) {
      if (p.kind == Kind.list) {
        out.write('func (n *$n) ${p.method}() ${p.getType} { return &n.${p.field} }\n\n');
        continue;
      }
      final getter = overriddenGetters['$n.${p.method}'] ?? 'return n.${p.field}';
      out.write('func (n *$n) ${p.method}() ${p.getType} { $getter }\n\n');
      if (p.kind == Kind.node) {
        out.write('func (n *$n) Set${p.method}(v ${p.fieldType}) {\n\tn.${p.field} = v\n\tif v != nil {\n\t\tv.setParent(n)\n\t}\n}\n\n');
      } else if ((p.kind == Kind.data || p.kind == Kind.token) && p.settable) {
        out.write('func (n *$n) Set${p.method}(v ${p.fieldType}) { n.${p.field} = v }\n\n');
      }
    }

    // tokens
    final hasBegin = props.any((p) => p.name == 'beginToken');
    final hasEnd = props.any((p) => p.name == 'endToken');
    if (!hasBegin) {
      out.write('func (n *$n) BeginToken() *scanner.Token {\n');
      out.write(customBegin.containsKey(n) ? '\treturn ${customBegin[n]}\n' : beginBody(cn, cls, props, ents));
      out.write('}\n\n');
    }
    if (!hasEnd) {
      out.write('func (n *$n) EndToken() *scanner.Token {\n');
      out.write(customEnd.containsKey(n) ? '\treturn ${customEnd[n]}\n' : endBody(cn, cls, props, ents));
      out.write('}\n\n');
    }
    if (lineage(cn).contains('_AnnotatedNodeMixin')) {
      out.write('func (n *$n) FirstTokenAfterCommentAndMetadata() *scanner.Token {\n');
      out.write(beginBody(cn, cls, props, ents, skipComment: true));
      out.write('}\n\n');
    }
    if (customOffset.contains(n)) {
      out.write('func (n *$n) Offset() int { return 0 }\n\nfunc (n *$n) Length() int { return n.endToken.End() }\n\nfunc (n *$n) End() int { return n.Length() }\n\n');
    } else {
      out.write('func (n *$n) Offset() int { return n.BeginToken().Offset }\n\nfunc (n *$n) End() int { return n.EndToken().End() }\n\nfunc (n *$n) Length() int { return n.End() - n.Offset() }\n\n');
    }

    // child entities
    if (!customEntities.contains(n)) {
      if (ents.isEmpty) {
        out.write('func (n *$n) ChildEntities() []Entity { return nil }\n\n');
      } else {
        out.write('func (n *$n) ChildEntities() []Entity { return sourceOrdered(n.namedChildEntities()) }\n\n');
        out.write('func (n *$n) namedChildEntities() []Entity {\n');
        out.write('\tvar es []Entity\n');
        final byName = {for (final p in props) p.name: p};
        for (final e in ents) {
          final p = byName[e.prop] ?? (throw 'entity ${e.prop} of $cn has no property');
          switch (e.kind) {
            case 'addToken':
              out.write('\tif n.${p.field} != nil {\n\t\tes = append(es, Entity{Name: "${e.name}", Token: n.${p.field}})\n\t}\n');
            case 'addNode':
              out.write('\tif n.${p.field} != nil {\n\t\tes = append(es, Entity{Name: "${e.name}", Node: n.${p.field}})\n\t}\n');
            case 'addNodeList':
              out.write('\tfor _, c := range n.${p.field}.elems {\n\t\tes = append(es, Entity{Name: "${e.name}", Node: c})\n\t}\n');
            case 'addTokenList':
              out.write('\tfor _, t := range n.${p.field} {\n\t\tes = append(es, Entity{Name: "${e.name}", Token: t})\n\t}\n');
            default:
              throw 'unknown entity kind ${e.kind}';
          }
        }
        out.write('\treturn es\n}\n\n');
        final order = StringBuffer(), accept = StringBuffer();
        for (final e in ents) {
          final f = byName[e.prop]!.field;
          switch (e.kind) {
            case 'addToken':
              order.write('\tif n.$f != nil {\n\t\tc.token(n.$f)\n\t}\n');
            case 'addNode':
              order.write('\tif n.$f != nil {\n\t\tc.node(n.$f)\n\t}\n');
              accept.write('\tif n.$f != nil {\n\t\tn.$f.Accept(visitor)\n\t}\n');
            case 'addNodeList':
              order.write('\tfor _, e := range n.$f.elems {\n\t\tc.node(e)\n\t}\n');
              accept.write('\tfor _, e := range n.$f.elems {\n\t\te.Accept(visitor)\n\t}\n');
            case 'addTokenList':
              order.write('\tfor _, t := range n.$f {\n\t\tc.token(t)\n\t}\n');
          }
        }
        out.write('func (n *$n) childrenInOrder() bool {\n\tvar c offsetOrder\n$order\treturn !c.unordered\n}\n\n');
        out.write('func (n *$n) acceptChildren(visitor any) {\n$accept}\n\n');
      }
    }

    // ReplaceChild
    out.write('func (n *$n) ReplaceChild(old, replacement Node) {\n');
    for (final p in props) {
      if (p.kind == Kind.node) {
        out.write('\tif Node(n.${p.field}) == old {\n\t\tn.Set${p.method}(replacement.(${p.goType}))\n\t\treturn\n\t}\n');
      } else if (p.kind == Kind.list) {
        out.write('\tif n.${p.field}.replaceChild(old, replacement) {\n\t\treturn\n\t}\n');
      }
    }
    out.write('\trejectReplacement(old, replacement)\n}\n\n');
  }

  String beginBody(String cn, Cls cls, List<Prop> props, List<Ent> ents, {bool skipComment = false}) {
    final byName = {for (final p in props) p.name: p};
    final own = ownPart(cn, ents);
    final b = StringBuffer();
    if (!skipComment && lineage(cn).contains('_AnnotatedNodeMixin')) {
      b.write('\tif t := commentAndMetadataBegin(n.documentationComment, &n.metadata); t != nil {\n\t\treturn t\n\t}\n');
    }
    for (var i = 0; i < own.length; i++) {
      final e = own[i];
      final p = byName[e.prop] ?? (throw 'missing ${e.prop} in $cn');
      final gid = cls.groups[e.prop];
      if (gid != null) {
        final grp = [e];
        while (i + 1 < own.length && cls.groups[own[i + 1].prop] == gid) {
          grp.add(own[++i]);
        }
        b.write('\tif t := lexicallyFirst(${grp.map((x) => 'n.${byName[x.prop]!.field}').join(', ')}); t != nil {\n\t\treturn t\n\t}\n');
        continue;
      }
      final req = !p.nullable && p.kind != Kind.list;
      final get = p.kind == Kind.token ? 'n.${p.field}' : 'n.${p.field}.BeginToken()';
      if (p.kind == Kind.token || p.kind == Kind.node) {
        if (p.nullable) {
          b.write('\tif n.${p.field} != nil {\n\t\treturn $get\n\t}\n');
        } else {
          b.write('\treturn $get\n');
          return b.toString();
        }
      } else if (p.kind == Kind.list) {
        b.write('\tif t := n.${p.field}.BeginToken(); t != nil {\n\t\treturn t\n\t}\n');
      } else if (p.kind == Kind.tokens) {
        b.write('\treturn n.${p.field}[0]\n');
        return b.toString();
      }
      if (req) return b.toString();
    }
    b.write('\tpanic("ast: expected at least one non-null child")\n');
    return b.toString();
  }

  String endBody(String cn, Cls cls, List<Prop> props, List<Ent> ents) {
    final byName = {for (final p in props) p.name: p};
    final own = ownPart(cn, ents).reversed.toList();
    final b = StringBuffer();
    for (final e in own) {
      final p = byName[e.prop] ?? (throw 'missing ${e.prop} in $cn');
      final get = p.kind == Kind.token ? 'n.${p.field}' : 'n.${p.field}.EndToken()';
      if (p.kind == Kind.token || p.kind == Kind.node) {
        if (p.nullable) {
          b.write('\tif n.${p.field} != nil {\n\t\treturn $get\n\t}\n');
        } else {
          b.write('\treturn $get\n');
          return b.toString();
        }
      } else if (p.kind == Kind.list) {
        b.write('\tif t := n.${p.field}.EndToken(); t != nil {\n\t\treturn t\n\t}\n');
      } else if (p.kind == Kind.tokens) {
        b.write('\treturn n.${p.field}[len(n.${p.field})-1]\n');
        return b.toString();
      }
    }
    b.write('\tpanic("ast: expected at least one non-null child")\n');
    return b.toString();
  }

  // Entities after the inherited comment and metadata.
  List<Ent> ownPart(String cn, List<Ent> ents) {
    if (lineage(cn).contains('_AnnotatedNodeMixin')) {
      return ents.where((e) => e.prop != 'documentationComment' && e.prop != 'metadata').toList();
    }
    return ents;
  }

  void genNewByKind(List<String> names) {}

  // The visit method GeneralizingAstVisitor.visit<X> falls back to, by X.
  void genGeneralizing(String visitorSrc) {
    final start = visitorSrc.indexOf('class GeneralizingAstVisitor');
    final body = visitorSrc.substring(start, visitorSrc.indexOf('\n}\n', start)).replaceAll(RegExp(r'\s+'), ' ');
    final parents = <String, String>{};
    for (final m in RegExp(r'R\? visit(\w+)\(\w+ node\) => visit(\w+)\(node\);').allMatches(body)) {
      parents[m[1]!] = m[2]!;
    }
    if (!body.contains('R? visitFunctionDeclaration(FunctionDeclaration node) { if (node.parent is FunctionDeclarationStatement) { return visitNode(node); } return visitCompilationUnitMember(node); }')) {
      throw 'GeneralizingAstVisitor.visitFunctionDeclaration changed';
    }
    parents['FunctionDeclaration'] = 'CompilationUnitMember';
    final keys = parents.keys.toList()..sort();
    out.write('// generalizingParent is the method GeneralizingAstVisitor.visit<key> calls.\n');
    out.write('var generalizingParent = sync.OnceValue(func() map[string]string {\n\treturn map[string]string{\n');
    for (final k in keys) {
      out.write('\t\t"$k": "${parents[k]}",\n');
    }
    out.write('\t}\n})\n');
  }

  // ---------------------------------------------------------------- test

  void genTest(List<String> names, Map<String, Set<String>> cats) {
    // default concrete implementer of each category: the shallowest tree
    final depth = <String, int>{};
    final choice = <String, String>{}; // category -> concrete Go name
    var changed = true;
    int dOf(String goType) {
      final t = goType.startsWith('*') ? goType.substring(1) : goType;
      if (concrete.contains('${t}Impl')) return depth['${t}Impl'] ?? 1 << 20;
      final c = choice[t];
      return c == null ? 1 << 20 : depth['${c}Impl']!;
    }
    final members = <String, List<String>>{};
    for (final c in concrete) {
      for (final cat in cats[c]!) {
        members.putIfAbsent(cat, () => []).add(strip(c));
      }
    }
    members['Node'] = concrete.map(strip).toList();
    while (changed) {
      changed = false;
      for (final c in concrete) {
        var d = 1;
        for (final p in allProps(c)) {
          if (p.kind == Kind.node && !p.nullable) {
            final x = dOf(p.goType);
            if (x >= 1 << 20) {
              d = 1 << 20;
              break;
            }
            if (x + 1 > d) d = x + 1;
          }
        }
        if (d < (depth[c] ?? 1 << 20)) {
          depth[c] = d;
          changed = true;
        }
      }
      for (final e in members.entries) {
        String? best;
        var bd = 1 << 20;
        for (final m in e.value) {
          final d = depth['${m}Impl'] ?? 1 << 20;
          if (d < bd || (d == bd && best != null && m.compareTo(best) < 0)) {
            bd = d;
            best = m;
          }
        }
        if (best != null && choice[e.key] != best) {
          choice[e.key] = best;
          changed = true;
        }
      }
    }

    test.write('''// Code generated by tool/astgen from analyzer ast.dart; DO NOT EDIT.

package ast

import (
	"reflect"
	"testing"

	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

var dummyOffset int

func dummyToken() *scanner.Token {
	dummyOffset += 2
	return scanner.NewToken(scanner.TokenTypeIdentifier, dummyOffset, nil)
}

''');
    // dummies by category
    String dummyCall(String goType) {
      final t = goType.startsWith('*') ? goType.substring(1) : goType;
      final c = concrete.contains('${t}Impl') ? t : choice[t];
      return 'dummy$c(false)';
    }

    for (final c in concrete) {
      final n = strip(c);
      final params = ctorParams(c);
      final args = <String>[];
      for (final e in params) {
        final p = e.value;
        switch (p.kind) {
          case Kind.token:
            args.add(p.nullable ? 'optToken(full)' : 'dummyToken()');
          case Kind.node:
            args.add(p.nullable ? 'optNode(full, func() ${p.goType} { return ${dummyCall(p.goType)} })' : dummyCall(p.goType));
          case Kind.list:
            args.add('list(full, func() ${p.goType} { return ${dummyCall(p.goType)} })');
          case Kind.tokens:
            args.add('[]*scanner.Token{dummyToken(), dummyToken()}');
          case Kind.data:
            args.add('zero[${p.goType}]()');
        }
      }
      if (n == 'PrimaryConstructorBody') {
        test.write('func dummy$n(full bool) *$n {\n\tn := New$n(${args.join(', ')})\n\tn.augmentKeyword = optToken(full)\n\treturn n\n}\n\n');
      } else {
        test.write('func dummy$n(full bool) *$n {\n\treturn New$n(${args.join(', ')})\n}\n\n');
      }
    }
    test.write('''func zero[T any]() T {
	var z T
	return z
}

func optToken(full bool) *scanner.Token {
	if full {
		return dummyToken()
	}
	return nil
}

func optNode[T Node](full bool, f func() T) T {
	var zero T
	if full {
		return f()
	}
	return zero
}

func list[T Node](full bool, f func() T) []T {
	if full {
		return []T{f()}
	}
	return nil
}

''');
    // expected order table
    test.write('var wantOrder = map[NodeKind][]string{\n');
    for (final c in concrete) {
      final ents = entities(c);
      // the annotation is an independent source for the order of the class's own children
      final cls = classes[c]!;
      if (cls.annotated) {
        final own = ownPart(c, ents).map((e) => e.prop).toList();
        final known = {for (final p in allProps(c)) if (p.kind != Kind.data) p.name};
        final order = cls.order.where(known.contains).toList();
        if (own.join(',') != order.join(',')) {
          throw 'childEntitiesOrder of $c is $order but _childEntities is $own';
        }
      }
      final names = <String>[];
      for (final e in ents) {
        if (names.isEmpty || names.last != e.name) names.add(e.name);
      }
      if (customEntities.contains(strip(c))) continue;
      test.write('\tKind${strip(c)}: {${names.map((e) => '"$e"').join(', ')}},\n');
    }
    test.write('}\n\n');
    test.write('''func dummyOfKind(k NodeKind, full bool) Node {
	switch k {
${[for (final c in concrete) '\tcase Kind${strip(c)}:\n\t\treturn dummy${strip(c)}(full)'].join('\n')}
	}
	panic("unknown kind")
}

// TestNamedChildEntities checks that the grammar order matches the analyzer and
// that each child's parent is the node. Dummy offsets do not follow that order.
func TestNamedChildEntities(t *testing.T) {
	for _, k := range NodeKinds {
		n := dummyOfKind(k, true)
		if n.NodeKind() != k {
			t.Fatalf("%v: dummy has kind %v", k, n.NodeKind())
		}
		children, ok := n.(interface{ namedChildEntities() []Entity })
		if !ok {
			continue
		}
		var got []string
		for _, e := range children.namedChildEntities() {
			if len(got) == 0 || got[len(got)-1] != e.Name {
				got = append(got, e.Name)
			}
			if e.Node != nil && e.Node.Parent() != n {
				t.Errorf("%v: child %s has the wrong parent", k, e.Name)
			}
		}
		want, ok := wantOrder[k]
		if !ok || len(want) == 0 && len(got) == 0 {
			continue
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%v: children %v, want %v", k, got, want)
		}
	}
}

// TestTokensOfMinimalNodes checks the begin and end tokens of nodes built
// with only their required children.
func TestTokensOfMinimalNodes(t *testing.T) {
	for _, k := range NodeKinds {
		n := dummyOfKind(k, false)
		func() {
			defer func() { _ = recover() }()
			if n.BeginToken() == nil || n.EndToken() == nil {
				t.Errorf("%v: nil begin or end token", k)
			}
		}()
	}
}
''');
  }
}

String genVisit(List<String> names) {
  final b = StringBuffer('// Code generated by tool/astgen from analyzer ast.dart; DO NOT EDIT.\n\npackage ast\n\nimport "reflect"\n\n');
  b.write('var fastVisit = [len(kindNames)]func(mt reflect.Type) visitFn{\n');
  for (final n in names) {
    b.write('\tKind$n: fastVisit$n,\n');
  }
  b.write('}\n\n');
  for (final n in names) {
    final m = 'Visit$n(*$n)';
    b.write("""func fastVisit$n(mt reflect.Type) visitFn {
	if mt.NumIn() != 2 || mt.In(1) != reflect.TypeFor[*$n]() {
		return nil
	}
	switch visitShapeOf(mt) {
	case shapeVoid:
		return func(v any, n Node) any {
			v.(interface{ $m }).Visit$n(n.(*$n))
			return nil
		}
	case shapeAny:
		return func(v any, n Node) any { return v.(interface{ $m any }).Visit$n(n.(*$n)) }
	case shapeBool:
		return func(v any, n Node) any { return v.(interface{ $m bool }).Visit$n(n.(*$n)) }
	}
	return nil
}

""");
  }
  return b.toString();
}
