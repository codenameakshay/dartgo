#!/usr/bin/env python3
"""Third postgen pass: the hand fixes of single call sites, as literal replacements.

Run by build.sh gen after postgen.py and gofmt; each replacement must apply once
(an unapplied one is reported, which means the translation changed under it).
"""
import os
import re
import sys

ROOT = os.path.dirname(os.path.abspath(__file__))

# (file, old, new)
FIXES = [
    ('error_verifier.go', 'var languageVersionToken LanguageVersionToken = node.LanguageVersionToken()',
     'var languageVersionToken LanguageVersionToken = languageVersionToken(node)'),
    ('best_practices_verifier.go',
     'rtAsNil[Declaration](rtAsNil[ASTAstNode](expression.ThisOrAncestorMatching(func(e ASTAstNode) bool {\n\t\t\treturn rtIs[FunctionDeclaration](e) || rtIs[MethodDeclaration](e)\n\t\t})))',
     'ast.ThisOrAncestorMatching[Declaration](expression, func(e ast.Node) bool {\n\t\t\treturn rtIs[FunctionDeclaration](e) || rtIs[MethodDeclaration](e)\n\t\t})'),
    ('must_call_super_verifier.go', 'rtTodo[[]InterfaceElement]("core creation Queue.new")', 'nil'),
    ('error_verifier.go', 'rtStr(rtTodo[any]("core creation BigInt.from"))', 'nearestValidDoubleString(source)'),
    ('deprecated_functionality_verifier.go', 'len(rtTodo[[]Argument]("core method List.whereNotType"))',
     'len(rtWhere(superConstructorArguments, func(a Argument) bool { return !rtIs[NamedArgument](a) }))'),
    ('widget_preview_verifier.go', 'rtTodo[string]("core method String.replaceFirst")', 'strings.TrimLeft(node.Name(), "_")'),
    ('language_version_override_verifier.go', 'var match any = rtTodo[any]("core method RegExp.firstMatch")',
     'var match []int = LanguageVersionOverrideVerifier__overrideCommentLine().FindStringIndex(lexeme)'),
    ('language_version_override_verifier.go', 'rtTodo[int]("core property RegExpMatch.end")', 'match[1]'),
    ('duplicate_definition_verifier.go', 'scope.Add(variable.Node().Name(), variable.Node())',
     'scope.Add(variable.Node().(*ast.DeclaredVariablePattern).Name(), variable.Node().(*ast.DeclaredVariablePattern))'),
    ('getter_setter_types_verifier.go', 'var interfaceMap *rtOrderedMap[Name, InternalExecutableElement] = interface_.Map()',
     'var interfaceMap = interface_.Map()'),
    ('error_verifier.go', 'var feature ExperimentalFeature = Feature_private_named_parameters',
     'var feature = experimentalFeature{Feature_private_named_parameters, features.FeaturePrivate_named_parameters}'),
    ('error_verifier.go', 'this.f__constArgumentsVerifier.VisitFunctionReference(node)\n', ''),
    ('error_verifier.go', 'var inherited *rtOrderedMap[Name, InternalExecutableElement] = rtMapFromGo(this.f__inheritanceManager.GetInheritedMap(enclosingClass))',
     'var inherited = this.f__inheritanceManager.GetInheritedMap(enclosingClass)'),
    ('error_verifier.go', 'var constructors map[ConstructorElement]struct{} = rtSetFromGo(make(map[ConstructorElement]struct{}))',
     'var constructors = map[ConstructorElement]struct{}{}'),
    ('error_verifier.go', 'var parent ForLoop[ASTAstNode] = node.Parent().(ForLoop[ASTAstNode])', 'var parent ast.Node = node.Parent()'),
    ('unused_local_elements_verifier.go', 'element.(JoinPatternVariableElementImpl).TransitiveVariables())',
     'rtConvSlice[Element](element.(JoinPatternVariableElementImpl).TransitiveVariables()))'),
    # a map lookup with a key of another static type
    ('error_verifier.go', 'elementToNode.Get(boundType.Element().(TypeParameterElement))', 'mapGetAs[TypeParameterElement](elementToNode, boundType.Element())'),
    ('error_verifier.go', 'prefixToDirectivesMap.Get(element.(PrefixElement))', 'mapGetAs[PrefixElement](prefixToDirectivesMap, element)'),
    ('best_practices_verifier.go', 'this.f__parameters.Has(element.(FormalParameterElement))', 'setHasAs[FormalParameterElement](this.f__parameters, element)'),
    ('constructor_fields_verifier.go', 'this.f_fields.GetPtr(fieldElement.(FieldElement))', 'mapGetPtrAs[FieldElement](this.f_fields, fieldElement)'),
    # names in a set of String? (hashed by value)
    ('error_verifier.go', 'requiredNamedParameters.RemoveAll(rtConvSlice[*string, string](superParametersResult.NamedArgumentNames()))',
     'for _, n := range superParametersResult.NamedArgumentNames() {\n\t\trequiredNamedParameters.Remove(rtPtr(n))\n\t}'),
    # contains(element.name) with a null name is false
    ('unused_local_elements_verifier.go', 'rtSetHas[string](this.f__usedElements.UnresolvedReadMembers(), (*element.Name()))',
     'element.Name() != nil && rtSetHas[string](this.f__usedElements.UnresolvedReadMembers(), *element.Name())'),
    # lists the Dart code mutates through a second reference
    ('element_usage_frontier_detector.go', '''	for _, inElementStack := range this.f__inElementStacksArbitrary {
		rtRemoveLast(&inElementStack)
	}
	for _, inElementStack := range this.f__inElementStacksMetadataOnly {
		rtRemoveLast(&inElementStack)
	}''', '''	for i := range this.f__inElementStacksArbitrary {
		rtRemoveLast(&this.f__inElementStacksArbitrary[i])
	}
	for i := range this.f__inElementStacksMetadataOnly {
		rtRemoveLast(&this.f__inElementStacksMetadataOnly[i])
	}'''),
    ('unused_local_elements_verifier.go', 'patternVariableElements = append(patternVariableElements, declaredElement)',
     'this.f__patternVariableElements = append(this.f__patternVariableElements, declaredElement)'),
    ('unused_local_elements_verifier.go', '''		node.VisitChildren(this.self)
		var elementsToReport []BindPatternVariableElement''', '''		node.VisitChildren(this.self)
		patternVariableElements = this.f__patternVariableElements
		var elementsToReport []BindPatternVariableElement'''),
    ('error_verifier.go', 'elements = append(elements, directive.(ImportDirective))',
     'elements = append(elements, directive.(ImportDirective))\n\t\t\t\t\t\tprefixToDirectivesMap.Put(element.(PrefixElement), elements)'),
    # DartObjects are equal by value (HashSet in Dart)
    ('best_practices_verifier.go', 'var alreadySeen map[DartObject]struct{} = map[DartObject]struct{}{}', 'var alreadySeen = rtHashSetOf[DartObject]()'),
    ('best_practices_verifier.go', '!rtSetAdd[DartObject](alreadySeen, value)', '!alreadySeen.Add(value)'),
    ('best_practices_verifier.go', 'fullConstructorName + "." + rtStr(constructorName.Name())', 'fullConstructorName + "." + constructorName.Name().Name()'),
    ('best_practices_verifier.go', 'this.self._checkStrictInferenceInParameters(node.Parameters(), node.Body(), node.Initializers())',
     'this.self._checkStrictInferenceInParameters(node.Parameters(), node.Body(), rtNonNullList(node.Initializers().Slice()))'),
    # node.toString() is toSource
    ('best_practices_verifier.go', 'this.self._checkStrictInferenceReturnType(node.ReturnType(), node, rtStr(node))',
     'this.self._checkStrictInferenceReturnType(node.ReturnType(), node, tosource.ToSource(node))'),
    # only an editor's fixes read these, and a Go map does not hold its keys weakly: each
    # entry kept a whole analysis alive in the resident worker
    ('inheritance_override.go', '\t_missingOverrides.Set(this.f_node, elements)\n', ''),
    ('inheritance_override.go', '\t_missingMustBeOverridden.Set(this.f_node, rtCopy(notOverridden))\n', ''),
]

# (file, method): methods dropped with their interface lines; analysis-options
# diagnostics are not the verifiers' business.
DROP = [
    ('diagnostic_factory.go', 'IncompatibleLint'),
    ('diagnostic_factory.go', 'IncompatibleLintFiles'),
    ('diagnostic_factory.go', 'IncompatibleLintIncluded'),
]

# (file, regex, replacement)
FILE_REGEX = [
    # the reporter's source is internal/diagnostic's
    ('diagnostic_factory.go', r'\bsource Source\b', 'source diagnostic.Source'),
    ('inheritance_override.go', r'\bunit\.FeatureSet\(\)', 'library.FeatureSet()'),
    # setOfOn is passed on as a Set<InstanceElement> and added to: one set, not a copy
    ('error_verifier.go', r'rtOrderedSet\[InterfaceElement\]', 'rtOrderedSet[InstanceElement]'),
    ('error_verifier.go', r'f__setOfOnMaps\.Put\(declaration, rtNewOrderedSet\[InterfaceElement\]\(\)\)', 'f__setOfOnMaps.Put(declaration, rtNewOrderedSet[InstanceElement]())'),
    ('error_verifier.go', r'rtConvOrderedSet\[InstanceElement, InterfaceElement\]\((this\.f_libraryContext\.SetOfOn\(MixinElementImplExtension_asElement2\(declarationFragment\)\))\)', r'\1'),
    # ffi_verifier: model stand-ins and AST shapes
    ('ffi_verifier.go', r'rtMapFromGo\((_t\d+)\.ToMapValue\(\)\)', r'dartObjectToMapValue(\1)'),
    ('ffi_verifier.go', r'\.AnnotationAst\(\)\.Name\(\)', '.AnnotationAst().(*ast.Annotation).Name()'),
    ('ffi_verifier.go', r'expr\.ComputeConstantValue\(\)', 'computeConstantValue(expr)'),
    ('ffi_verifier.go', r'return rtPtr\((_t\d+)\.String\(\)\)', r'return rtPtr(\1.Name())'),
    ('ffi_verifier.go', r'\.Arguments\(\)\[(\d)\]', r'.Arguments().At(\1)'),
    ('ffi_verifier.go', r'F0: dimensions\.Elements\(\)', 'F0: rtConvSlice[ASTAstNode](dimensions.Elements().Slice())'),
    ('ffi_verifier.go', r'F0: dimensions,', 'F0: rtConvSlice[ASTAstNode](dimensions.Slice()),'),
    ('records_gen.go', r'(type Rec_F0_NodeList_AstNode_F1_Expression struct \{\n\tF0 )NodeList\[ASTAstNode\]', r'\1[]ASTAstNode'),
    # node.declaration?.declaredFragment!.element: the whole chain short-circuits
    ('best_practices_verifier.go', r'var element ConstructorElement = rtAsNil\[ConstructorElement\]\(func\(\) ConstructorFragment \{\n\t\tif (_t\d+) := node\.Declaration\(\); \1 != nil \{\n\t\t\treturn \1\.DeclaredFragment\(\)\n\t\t\}\n\t\treturn nil\n\t\}\(\)\.Element\(\)\)',
     'var element ConstructorElement\n\tif d := node.Declaration(); d != nil {\n\t\telement = rtAsNil[ConstructorElement](d.DeclaredFragment().Element())\n\t}'),
    ('element_usage_frontier_detector.go', r'(?s)(var inElementStack \[\]bool = this\.(f__inElementStacks\w+)\[i\]\n.*?)inElementStack = append\(inElementStack, newValue\)',
     r'\1this.\2[i] = append(inElementStack, newValue)'),
    ('imports_verifier.go', r'(this\.(f__duplicate\w+NamesMap)\.PutIfAbsent\(directive, (?s:.*?))duplicateNames = append\(duplicateNames, name\)',
     r'\1duplicateNames = append(duplicateNames, name)\n\t\t\t\t\t\tthis.\2.Put(directive, duplicateNames)'),
    ('inheritance_override.go', r'if (_v\d+) := _missingOverrides\.Get\(node\); \1 != nil \{\n(\t+)return \1\n',
     r'if \1 := _missingOverrides.Get(node); \1 != nil {\n\2return rtConvSlice[ExecutableElement](\1)\n'),
    ('type_arguments_verifier.go', r'node\.Function\(\)\.StaticType\(\), node\.StaticInvokeType\(\)', 'node.MethodName().StaticType(), node.StaticInvokeType()'),
    ('member_duplicate_definition_verifier.go',
     r'(?s)(case \(rtIs\[_ScopeEntryGetterSetterPair\]\((_s\d+)\)[^\n]*\n)(\t+)if !\(previous == fragment\.Element\(\)\.\(ElementImpl\)\) \{',
     r'''\1\3var previous ElementImpl
\3switch e := \2.(type) {
\3case _ScopeEntryGetterSetterPair:
\3\tif rtIs[ElementImpl](e.Setter()) && rtIs[SetterFragmentImpl](fragment) {
\3\t\tprevious = e.Setter()
\3\t} else {
\3\t\tprevious = e.Getter()
\3\t}
\3case _ScopeEntryElement:
\3\tprevious = e.Element().(ElementImpl)
\3}
\3if !(previous == fragment.Element().(ElementImpl)) {'''),
    ('inheritance_override.go', r'\.Members\(\)\.\(NodeListImpl\[ClassMemberImpl\]\)', '.Members().Slice()'),
    ('inheritance_override.go', r'\.Superclass\(\)\.\(NamedTypeImpl\)', '.Superclass()'),
    ('inheritance_override.go', r'\.WithClause\(\)\.\(WithClauseImpl\)', '.WithClause()'),
    ('error_verifier.go', r'node\.Initializers\(\)\.\(NodeListImpl\[ConstructorInitializerImpl\]\)', 'node.Initializers()'),
    ('error_verifier.go', r'IsEnabled\(feature\)', 'IsEnabled(feature.Feature)'),
    ('error_verifier.go', r'nullAwareKindNew\(\)', 'nullAwareKindNew(false)'),
    ('error_verifier.go', r'(?s)var importedUri \*string = func\(\) \*string \{.*?\n\t\}\(\)\n',
     'var importedUri *string\n\tif l := importElement.ImportedLibrary(); l != nil {\n\t\timportedUri = rtPtr(l.Uri())\n\t}\n'),
    ('error_verifier.go', r'NewHiddenElements_forElements\(this\.f__hiddenElements, rtMapSeq\(', 'NewHiddenElements_forElements(this.f__hiddenElements, rtMapSeqAs[Element](') ,
    ('best_practices_verifier.go', r'expression\.ComputeConstantValue\(\)', 'computeConstantValue(expression)'),
    # a nullable SourceRange or DiagnosticMessage (Go structs) is a pointer
    ('error_verifier.go', r'(_v\d+) := func\(\) SourceRange \{', r'\1 := func() *SourceRange {'),
    ('error_verifier.go', r'return nodeSourceRange\((_t\d+)\)', r'return rtPtr(nodeSourceRange(\1))'),
    ('error_verifier.go', r'(_v\d+) := func\(\) DiagnosticMessageImpl \{', r'\1 := func() *DiagnosticMessageImpl {'),
    ('error_verifier.go', r'var contextMessage DiagnosticMessageImpl = func\(\) DiagnosticMessageImpl \{', 'var contextMessage *DiagnosticMessageImpl = func() *DiagnosticMessageImpl {'),
    # one UsageSetAndReporter list holds all three: their tag info is any (Dart's Object)
    ('deprecated_member_use_verifier.go', r'Element(UsageReporter|UsageSet)\[(?:string|Rec_)\]', r'Element\1[any]'),
    ('deprecated_member_use_verifier.go', r'tagInfo (?:string|Rec_), isInSamePackage', 'tagInfo any, isInSamePackage'),
    ('deprecated_member_use_verifier.go', r'\) GetTagInfo\(_ Element, elementMetadata Metadata\) \*(?:string|Rec_) \{', ') GetTagInfo(_ Element, elementMetadata Metadata) any {'),
    ('deprecated_member_use_verifier.go', r'return func\(\) \*Rec_ \{', 'return func() any {'),
    # one UsageSetAndReporter list holds all three: their tag info is any (Dart's Object)
    ('experimental_member_use_verifier.go', r'Element(UsageReporter|UsageSet)\[(?:string|Rec_)\]', r'Element\1[any]'),
    ('experimental_member_use_verifier.go', r'tagInfo (?:string|Rec_), isInSamePackage', 'tagInfo any, isInSamePackage'),
    ('experimental_member_use_verifier.go', r'\) GetTagInfo\(_ Element, elementMetadata Metadata\) \*(?:string|Rec_) \{', ') GetTagInfo(_ Element, elementMetadata Metadata) any {'),
    ('experimental_member_use_verifier.go', r'return func\(\) \*Rec_ \{', 'return func() any {'),
    # one UsageSetAndReporter list holds all three: their tag info is any (Dart's Object)
    ('do_not_submit_member_use_verifier.go', r'Element(UsageReporter|UsageSet)\[(?:string|Rec_)\]', r'Element\1[any]'),
    ('do_not_submit_member_use_verifier.go', r'tagInfo (?:string|Rec_), isInSamePackage', 'tagInfo any, isInSamePackage'),
    ('do_not_submit_member_use_verifier.go', r'\) GetTagInfo\(_ Element, elementMetadata Metadata\) \*(?:string|Rec_) \{', ') GetTagInfo(_ Element, elementMetadata Metadata) any {'),
    ('do_not_submit_member_use_verifier.go', r'return func\(\) \*Rec_ \{', 'return func() any {'),
    ('deprecated_member_use_verifier.go', r'NormalizeDeprecationMessage\(tagInfo\)', 'NormalizeDeprecationMessage(*tagInfo.(*string))'),
]

# (regex, replacement) over every file
REGEX_FIXES = [
    # whereType<int>() of a List<int?> (Go *int)
    (r'rtWhereType\[(int|string|bool)\]\((_t\d+)\)', r'rtDerefNonNil(\2)'),
    # if (_scope[name] case (var a, var b)): the record is nullable
    (r'(_s\d+) := (this\.f__scope\.GetPtr\([^\n]*\))\n(\t+)_ = \1\n(\t+)if true \{', r'\1 := \2\n\3_ = \1\n\4if \1 != nil {'),
    # getDisplayString({withNullability = true}) is (preferTypeAlias, withNullability) in the model
    (r'\.GetDisplayString\(\)', '.GetDisplayString(false, true)'),
    (r'\.GetDisplayString\((true|false)\)', r'.GetDisplayString(false, \1)'),
    (r'\b(initializers)\.Accept\(this\.self\)', r'nodeListAccept(\1, this.self)'),
    # the model's tracking already returns ordered sets
    (r'rtSetFromGo\(((?:tracker|importsTracking)\.ElementsOf2?\(\w+\))\)', r'\1'),
    (r'rtAsNil\[(\w+)\]\(([\w.]+)\.ThisOrAncestorOfType\(\)\)', r'ast.ThisOrAncestorOfType[\1](\2)'),
    # rtPtrEq(p *T, v T) with the operands swapped (a switch on a String?)
    (r'rtPtrEq\(("[^"]*"), (\w+)\)', r'rtPtrEq(\2, \1)'),
    # super.visitX(node as XImpl) of a RecursiveAstVisitor
    (r'(?m)^(\t+)nil\((\w+)\.\(\w+\)\)$', r'\1\2.VisitChildren(this.self)'),
]


def ensure_import(s, path):
    line = '\t"%s"\n' % path
    if line in s:
        return s
    return s.replace('import (\n', 'import (\n' + line, 1)


def main():
    bad = 0
    for f, old, new in FIXES:
        p = os.path.join(ROOT, f)
        s = open(p).read()
        if s.count(old) != 1:
            print('fixups: %s: %d matches for %r' % (f, s.count(old), old[:60]), file=sys.stderr)
            bad += 1
            continue
        s = s.replace(old, new)
        for pkg, path in (('tosource.', 'github.com/codenameakshay/dartgo/internal/tosource'), ('features.', 'github.com/codenameakshay/dartgo/internal/features'), ('ast.', 'github.com/codenameakshay/dartgo/internal/ast'), ('strconv.', 'strconv'), ('strings.', 'strings')):
            if pkg in new:
                s = ensure_import(s, path)
        open(p, 'w').write(s)
    for f, m in DROP:
        p = os.path.join(ROOT, f)
        s = open(p).read()
        s = re.sub(r'^\t' + m + r'\(.*\n', '', s, count=1, flags=re.M)
        s, n = re.subn(r'^func \(this \*\w+\) ' + m + r'\(.*?\n}\n\n?', '', s, count=1, flags=re.M | re.S)
        if n != 1:
            print('fixups: %s: no method %s' % (f, m), file=sys.stderr)
            bad += 1
        open(p, 'w').write(s)
    for f, rx, rep in FILE_REGEX:
        p = os.path.join(ROOT, f)
        s = open(p).read()
        s = re.sub(rx, rep, s)
        if 'diagnostic.' in rep:
            s = ensure_import(s, 'github.com/codenameakshay/dartgo/internal/diagnostic')
        if 'ast.' in rep:
            s = ensure_import(s, 'github.com/codenameakshay/dartgo/internal/ast')
        open(p, 'w').write(s)
    for name in sorted(os.listdir(ROOT)):
        if not name.endswith('.go') or name.endswith('_hand.go'):
            continue
        p = os.path.join(ROOT, name)
        s = open(p).read()
        n = s
        for rx, rep in REGEX_FIXES:
            n = re.sub(rx, rep, n)
        if n != s:
            if re.search(r'(?<![\w.])ast\.', n):
                n = ensure_import(n, 'github.com/codenameakshay/dartgo/internal/ast')
            open(p, 'w').write(n)
    return 1 if bad else 0


if __name__ == '__main__':
    sys.exit(main())
