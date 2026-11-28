#!/usr/bin/env python3
"""Turn tool/portgen output (out/portgen/flow/*_test.go.txt) into the Go test harness in this directory.

Usage: python3 internal/flow/postgen.py   (run from the repo root, after internal/flow/regen.sh)
The rules cover what the translator cannot express (F-bounded and raw generics, Dart name clashes across libraries).
"""
import re, os, sys

ROOT = os.path.dirname(os.path.abspath(__file__))
OUT = os.path.join(ROOT, '..', '..', 'out', 'portgen', 'flow')
NAMES = ['mini_ast', 'mini_ir', 'mini_types', 'mini_type_constraint_gatherer', 'flow_analysis_mini_ast',
         'type_analyzer', 'type_analyzer_operations', 'type_analysis_result', 'type_constraint',
         'variable_bindings', 'null_shorting', 'body_inference_context', 'nullability_suffix',
         'flow_analysis_cases', 'flow_link_cases', 'assigned_variables_cases']

def sub(s, pat, rep, flags=0):
    return re.sub(pat, rep, s, flags=flags)

def common(s):
    def tp(m):
        return re.sub(r'(\b[A-Za-z]\w* )any\b', r'\1comparable', m.group(0))
    s = re.sub(r'\[[A-Z]\w* (?:any|comparable)(?:, [A-Z]\w* (?:any|comparable))*\]', tp, s)
    s = sub(s, r'(TypeAnalyzerOptions(?:\(\))?\.)(PatternsEnabled|InferenceUpdate3Enabled|RespectImplicitlyTypedVarInitializers|FieldPromotionEnabled|InferenceUpdate4Enabled|ThisPromotionEnabled|SoundFlowAnalysisEnabled)\(\)', r'\1\2')
    s = sub(s, r'\bTest\("', 'DartTest("')
    s = s.replace('PromotionKeyStore[any]', 'PromotionKeyStoreBase')
    s = sub(s, r'^panic\("unreachable"\)$', 'return nil', re.M) if False else s
    # ProtoStatement and ProtoCollectionElement are mixins used raw in the Dart source; CheckIR is unused by the flow tests
    s = sub(s, r'\[Self Proto(?:Statement|CollectionElement)(?:\[any\])?\]', '')
    s = sub(s, r'\b(Proto(?:Statement|CollectionElement)|proto(?:Statement|CollectionElement)Obj)\[Self\]', r'\1')
    s = sub(s, r'^\tCheckIR\(expectedIR string\) Self\n', '', re.M)
    s = s.replace('func(CascadePlaceholder) ProtoExpression', 'func(CascadePlaceholder) Expression')
    for _ in range(3):
        s = sub(s, r'\b(Proto(?:Statement|CollectionElement)|proto(?:Statement|CollectionElement)Obj)\[[A-Za-z]*\]', r'\1')
    def fixif(m):
        return re.sub(r'(?<!\()(SharedTypeView\{f__typeStructure: [A-Za-z0-9_]+\})', r'(\1)', m.group(0))
    s = re.sub(r'^(?:\} else )?if [^\n]*$', fixif, s, flags=re.M)
    return s

LITERAL = {
    'mini_ast': [
        ('return (*match[0])', 'return match'),
        ('var match = ', 'var match = '),
        ('SharedTypeStructureMapEntryExtension_wrapSharedTypeMapEntryView(_t308)', 'SharedTypeStructureMapEntryExtension_wrapSharedTypeMapEntryView(Rec_KeyType_SharedType_ValueType_SharedType{KeyType: _t308.KeyType, ValueType: _t308.ValueType})'),
        ('SharedTypeStructureMapEntryExtension_wrapSharedTypeMapEntryView(_t309)', 'SharedTypeStructureMapEntryExtension_wrapSharedTypeMapEntryView(Rec_KeyType_SharedType_ValueType_SharedType{KeyType: _t309.KeyType, ValueType: _t309.ValueType})'),
        ('TypeConstraintGenerationDataForTesting[any, any]', 'TypeConstraintGenerationDataForTesting[Var, Node]'),
        ('strconv.FormatBool(argument)', 'strconv.FormatBool(argument.(bool))'),
        ('strconv.Itoa(argument)', 'strconv.Itoa(argument.(int))'),
        ('return argument.Name()', 'return argument.(rtEnum).Name()'),
        ('NewMapPatternEntry[Expression, Pattern](', 'NewSharedMapPatternEntry[Expression, Pattern]('),
    ],
    'type_analyzer_operations': [
        ('MergedTypeConstraint[any, any, any, any]', 'MergedTypeConstraint[Variable, TypeDeclarationType, TypeDeclaration, AstNode]'),
        ('TypeDeclarationMatchResult[any, any]', 'TypeDeclarationMatchResult[TypeDeclarationType, TypeDeclaration]'),
    ],
    'type_constraint': [
        ('GeneratedTypeConstraint[any]', 'GeneratedTypeConstraint[Variable]'),
    ],
    'variable_bindings': [
        ('_SharedCaseScopeVariable[any]', '_SharedCaseScopeVariable[Variable]'),
    ],
}

def regex_fixes(name, s):
    if name == 'mini_ir':
        s = re.sub(r'func \(this \*miniIRBuilderObj\) ReferToLabel\(.*?\n\}\n(?=\n(?:func|type|var) )', '''func (this *miniIRBuilderObj) ReferToLabel(label MiniIRLabel, location string) {
	if label._name() == nil {
		label.set_name(rtPtr("L" + strconv.Itoa(this.f__labelCounter)))
		this.f__labelCounter++
	}
	this.self._push(NewIRNode(*label._name(), Kind_label, location))
}
''', s, flags=re.S)
        s = re.sub(r'func \(this \*miniIRBuilderObj\) _nodeWithKind\(.*?\n\}\n(?=\n(?:func|type|var) )', '''func (this *miniIRBuilderObj) _nodeWithKind(expectedKind Kind) matcher {
	return func(actual any) string {
		if n, ok := actual.(IRNode); ok && n.Kind() == expectedKind {
			return ""
		}
		return fmt.Sprintf("Expected an IR node of kind %v, got %v", expectedKind, actual)
	}
}
''', s, flags=re.S)
        s = s.replace('_nodeWithKind(expectedKind Kind) any', '_nodeWithKind(expectedKind Kind) matcher')
        s = s.replace('this.f__stack.SetLength(newLength)', 'this.f__stack = this.f__stack[:newLength]')
        s = s.replace('Guard(node Node, callback func() any) any', 'Guard(node Node, callback any) any')
        s = s.replace('var result any = callback()', 'var result any = callGuard(callback)')
    if name == 'mini_type_constraint_gatherer':
        s = s.replace('this.f_constraints.SetLength(int(state))', 'this.f_constraints = this.f_constraints[:int(state)]')
        s = s.replace('{ return this.f_typeParametersToConstrain }', '{\nout := make([]SharedTypeParameter, 0, len(this.f_typeParametersToConstrain))\nfor k := range this.f_typeParametersToConstrain {\nout = append(out, k)\n}\nreturn out\n}')
    if name == 'flow_analysis_mini_ast':
        s = s.replace('this.f_typeAnalyzer.', 'this.TypeAnalyzer().')
    if name == 'mini_ast':
        s = s.replace('this.f_typeAnalyzer = new_MiniAstTypeAnalyzer(this.self, this.self.ComputeTypeAnalyzerOptions())\n', '')
        s = re.sub(r'func \(this \*harnessObj\) TypeAnalyzer\(\) _MiniAstTypeAnalyzer\s*\{ return this\.f_typeAnalyzer \}',
                   'func (this *harnessObj) TypeAnalyzer() _MiniAstTypeAnalyzer {\nif this.f_typeAnalyzer == nil {\nthis.f_typeAnalyzer = new_MiniAstTypeAnalyzer(this.self, this.self.ComputeTypeAnalyzerOptions())\n}\nreturn this.f_typeAnalyzer\n}', s)
        s = re.sub(r'this\.f_typeAnalyzer\.(?=[A-Z_])', 'this.TypeAnalyzer().', s)
        s = s.replace('return this.f_typeAnalyzer._irBuilder()', 'return this.TypeAnalyzer()._irBuilder()')
        def _ra(a):
            m = re.match(r'^map\[string\]any\{(.*)\}$', a[1], re.S)
            items = split_args(m.group(1)) if m.group(1).strip() else []
            out = []
            for it in items:
                k, v = it.split(':', 1)
                out.append('{%s, %s}' % (k.strip(), v.strip()))
            return 'this.self._recordError(%s, []recordArg{%s})' % (a[0], ', '.join(out))
        s = rewrite_calls(s, r'this\.self\._recordError\(', _ra)
        s = s.replace('_recordError(name string, namedArguments map[string]any)', '_recordError(name string, namedArguments []recordArg)')
        s = s.replace('rtMapSeq(rtEntries(namedArguments), func(entry rtEntry[string, any]) string {\nreturn entry.Key + ": " + argumentStr(entry.Value)', 'rtMapSeq(namedArguments, func(entry recordArg) string {\nreturn entry.Key + ": " + argumentStr(entry.Value)')
        s += '\ntype recordArg struct {\n\tKey   string\n\tValue any\n}\n'
        s = re.sub(r'catch_\.Exception\(\)\.set_type\((func\(\) Type \{.*?\}\(\))\)', r'if catch_.Exception() != nil {\ncatch_.Exception().set_type(\1)\n}', s, flags=re.S)
        s = s.replace('catch_.StackTrace().set_type(NewType("StackTrace"))', 'if catch_.StackTrace() != nil {\ncatch_.StackTrace().set_type(NewType("StackTrace"))\n}')
        s = re.sub(r'\} else if rtIs\[Type\]\(argument\) \{\s*return argument\.\(Type\)\.Type\(\)', '} else if v, ok := argument.(SharedTypeView); ok {\nreturn v.Unwrap().(Type).Type()\n} else if v, ok := argument.(SharedTypeSchemaView); ok {\nreturn v.Unwrap().(Type).Type()\n} else if rtIs[Type](argument) {\nreturn argument.(Type).Type()', s)
        s = re.sub(r'^var _locationRegExp any = rtTodo.*\n', '', s, flags=re.M)
        s = s.replace('type Statement interface {\n', 'type Statement interface {\n\tCheckIR(expectedIR string) Statement\n', 1)
        s = s.replace('type CollectionElement interface {\n', 'type CollectionElement interface {\n\tCheckIR(expectedIR string) CollectionElement\n', 1)
        s = s.replace('import (\n', 'import (\n\t"path/filepath"\n\t"runtime"\n', 1)
        s = re.sub(r'func ComputeLocation\(\) string \{.*?\n\}\n(?=\n(?:func|type|var) )', '''func ComputeLocation() string {
	for skip := 2; ; skip++ {
		_, file, line, ok := runtime.Caller(skip)
		if !ok {
			return "unknown:0:0"
		}
		if !strings.HasSuffix(file, "mini_ast_test.go") && !strings.HasSuffix(file, "flow_analysis_mini_ast_test.go") {
			return filepath.Base(file) + ":" + strconv.Itoa(line) + ":1"
		}
	}
}
''', s, flags=re.S)
        s = s.replace('Guard(node Node, callback func() any) any', 'Guard(node Node, callback any) any')
        s = s.replace('func(CascadePlaceholder) ProtoExpression', 'func(CascadePlaceholder) Expression')
        s = s.replace('rtInsert(statement.(LabeledStatement).Labels(), 0, this.self)', 'append([]Label{this.self}, statement.(LabeledStatement).Labels()...)')
        s = s.replace('_l273 = append(_l273, this.f_sections...)', 'for _, e := range this.f_sections {\n_l273 = append(_l273, e)\n}')
        s = s.replace('_l299 = append(_l299, this.f_labels...)', 'for _, e := range this.f_labels {\n_l299 = append(_l299, e)\n}')
        s = s.replace('return _t[parameterIndex]', 'return &_t[parameterIndex]')
        s = s.replace('var typeParametersShared []TypeParameter = tsv.TypeParametersShared()', 'var typeParametersShared []TypeParameter = rtConvSlice[TypeParameter, SharedTypeParameter](tsv.TypeParametersShared())')
        s = re.sub(r'case \(rtIs\[PrimaryType\]\(_s319\) && (.*?) \|\| rtIs\[FutureOrType\]\(_s319\)\):\n(\s*)return s\n',
                   r'case rtIs[PrimaryType](_s319) && \1:\n\2return _s319.(PrimaryType).Args()[0]\n\2case rtIs[FutureOrType](_s319):\n\2return _s319.(FutureOrType).TypeArgument()\n', s)
        s = s.replace('func (this *recordPatternFieldObj) is_RecordPatternField() {}', 'func (this *recordPatternFieldObj) is_RecordPatternField() {}\nfunc (this *recordPatternFieldObj) is_SharedRecordPatternField() {}')
        s = re.sub(r'(type Promotable interface \{\n\t)PreVisit\(visitor PreVisitor\)', r'\1PreVisitPromotable(visitor PreVisitor)', s)
        s += '''
func callGuard(callback any) any {
	switch f := callback.(type) {
	case func() any:
		return f()
	case func():
		f()
		return nil
	case func() ExpressionTypeAnalysisResult:
		return f()
	case func() StatementTypeAnalysisResult:
		return f()
	}
	panic("Guard: unsupported callback")
}
'''
        s = re.sub(r'(func \(this \*(\w+)Obj\) _getPromotedType\()', lambda m: 'func (this *%sObj) PreVisitPromotable(visitor PreVisitor) { preVisitPromotable(this.self, visitor) }\n\n' % m.group(2) + m.group(1), s)
        s += '''
func preVisitPromotable(p any, v PreVisitor) {
	switch x := p.(type) {
	case interface{ PreVisit(PreVisitor) }:
		x.PreVisit(v)
	case interface {
		PreVisit(PreVisitor, _LValueDisposition)
	}:
		x.PreVisit(v, _LValueDisposition(0))
	}
}
'''
        s = s.replace('f_promotable.PreVisit(', 'f_promotable.PreVisitPromotable(')
        s = s.replace('_nodeWithKind(expectedKind Kind) matcher', '_nodeWithKind(expectedKind Kind) matcher')
        s = fix_errors_returns(s)
    if name == 'type_analyzer':
        s = s.replace('if rtIs[SharedRecordTypeView](matchedValueType) {', 'if _, isRecord := matchedValueType.Unwrap().(SharedRecordType); isRecord {')
        s = s.replace('matchedValueType.(SharedRecordTypeView)', 'SharedRecordTypeView{f__typeStructure: matchedValueType.Unwrap().(SharedRecordType)}')
        s = re.sub(r'if rtIs\[SharedUnknownTypeSchemaView\]\(_s150\) \{\n\s*var context SharedUnknownTypeSchemaView = _s150.\(SharedUnknownTypeSchemaView\)\n\s*operandContext = context',
                   'if _, isUnknown := _s150.Unwrap().(SharedUnknownType); isUnknown {\noperandContext = _s150', s)
        s = re.sub(r'rtPtr\(rtAsNil\[\*(SharedTypeView|RelationalOperatorKind)\]\((.*?)\)\)', r'rtPtr(\2)', s)
        s = re.sub(r'rtPtrEq\((RelationalOperatorKind_\w+), (_s\d+)\)', r'rtPtrEq(\2, \1)', s)
    if name == 'variable_bindings':
        s = s.replace('_c180.Add(newVariable)', '_c180.SetVariables(append(_c180.Variables(), newVariable))')
    if name == 'assigned_variables_cases':
        s = s.replace('return ThrowsA(TypeMatcher())', 'return ThrowsA(nil)').replace('return returnsNormally', 'return ReturnsNormally')
    return s

ERRORS_SRC = ''

def fix_errors_returns(s):
    iface = re.search(r'type TypeAnalyzerErrors\[.*?\] interface \{(.*?)\n\}', ERRORS_SRC, re.S)
    names = re.findall(r'^\t(\w+)\(.*\) Error$', iface.group(1), re.M)
    for n in names:
        s = re.sub(r'(func \(this \*_miniAstErrorsObj\) %s\([^\n]*\)) \{\n(.*?)\n\}\n' % n,
                   lambda m: m.group(1) + ' struct{} {\n' + m.group(2) + '\nreturn struct{}{}\n}\n', s, flags=re.S)
    return s

def rewrite_calls(s, prefix_rx, fn):
    out, pos = [], 0
    for m in re.finditer(prefix_rx, s):
        if m.start() < pos: continue
        i = m.end()
        depth, j = 1, i
        while depth:
            c = s[j]
            if c in '([{': depth += 1
            elif c in ')]}': depth -= 1
            j += 1
        args = split_args(s[i:j - 1])
        out.append(s[pos:m.start()]); out.append(fn(args)); pos = j
    out.append(s[pos:])
    return ''.join(out)

def split_args(x):
    depth, cur, out = 0, '', []
    for ch in x:
        if ch in '([{': depth += 1
        if ch in ')]}': depth -= 1
        if ch == ',' and depth == 0:
            out.append(cur.strip()); cur = ''
        else:
            cur += ch
    out.append(cur.strip())
    return out

LE = r'NewListEquality\(rtTodo\[Equality\[any\]\]\("const DefaultEquality<Never>\(\)"\)\)\.'

def mini_types_fixes(s):
    unconv = lambda a: re.sub(r'^rtConvSlice\[E, \w+\]\((.*)\)$', r'\1', a, flags=re.S)
    s = rewrite_calls(s, LE + r'Hash\(', lambda a: 'listHash(%s)' % unconv(a[0]))
    s = rewrite_calls(s, LE + r'Equals\(', lambda a: 'listEq(%s, %s)' % (unconv(a[0]), unconv(a[1])))
    s = re.sub(r'^var \w+Regexp any = rtTodo\[any\]\("core creation RegExp.new"\)\n', '', s, flags=re.M)
    s = re.sub(r'^var _locationRegExp any = rtTodo.*\n', '', s, flags=re.M)
    s = re.sub(r'this\.Sublist\(0, rtPtr\((\w+)\)\)', r'sublistCopy(this, \1)', s)
    s = re.sub(r'func _TypeParser__tokenizeTypeStr\(.*?\n\}\n(?=\n(?:func|type|var) )', '''func _TypeParser__tokenizeTypeStr(typeStr string) []string {
	var result []string = []string{}
	lastMatchEnd := 0
	for _, m := range typeTokenRegexp.FindAllStringIndex(typeStr, -1) {
		extraChars := strings.TrimSpace(typeStr[lastMatchEnd:m[0]])
		if len(extraChars) > 0 {
			panic(NewParseError("Unrecognized character(s) in type `" + typeStr + "`: " + extraChars))
		}
		result = append(result, typeStr[m[0]:m[1]])
		lastMatchEnd = m[1]
	}
	extraChars := strings.TrimSpace(typeStr[lastMatchEnd:])
	if len(extraChars) > 0 {
		panic(NewParseError("Unrecognized character(s) in type `" + typeStr + "`: " + extraChars))
	}
	return append(result, "<END>")
}
''', s, flags=re.S)
    s = re.sub(r'(append\(_l\d+, this\.f_positionalParameters\[0:this\.f_requiredPositionalParameterCount\])\.\.\.\)',
               r'\1...)', s)
    s = s.replace('_l205 = append(_l205, this.f_positionalParameters[0:this.f_requiredPositionalParameterCount]...)', 'for _, p := range this.f_positionalParameters[0:this.f_requiredPositionalParameterCount] {\n_l205 = append(_l205, p)\n}')
    s = s.replace('rtAsNil[FunctionType](NewNamedFunctionParameter(', 'rtAsNil[NamedFunctionParameter](NewNamedFunctionParameter(').replace('rtAsNil[FunctionType](NewNamedType(', 'rtAsNil[NamedType](NewNamedType(')
    for n in ['NewDynamicType_', 'NewFunctionType', 'NewFutureOrType', 'NewInvalidType_', 'NewNeverType_', 'NewNullType_',
              'NewPrimaryType', 'NewPrimaryType_', 'NewPrimaryType_special', 'NewRecordType', 'NewTypeParameterType',
              'NewUnknownType', 'NewVoidType_']:
        s = re.sub(r'(func %s\([^\n]*\) (\w+) \{\no := [^\n]*\n[^\n]*\n)return o\n' % n,
                   lambda m: m.group(1) + 'return internType[%s](o)\n' % m.group(2), s)
    return s


MATCHERS_GO = """func _asserts_() matcher { return IsNot(ThrowsA(nil)) }

func _typeStrings(x any) []string { return stringsOf(x) }

func _matchOfInterestSet_(expectedTypes []string) matcher {
	return func(actual any) string {
		return UnorderedEquals(expectedTypes)(_typeStrings(actual))
	}
}

func _matchPromotionChain_(expectedTypes []string) matcher {
	return func(actual any) string {
		return Equals(expectedTypes)(_typeStrings(actual))
	}
}

func _matchVariableModel_(assigned any, chain any, ofInterest any, unassigned any, writeCaptured any) matcher {
	if chain == nil {
		chain = anything
	}
	if ofInterest == nil {
		ofInterest = anything
	}
	if assigned == nil {
		assigned = anything
	}
	if unassigned == nil {
		unassigned = anything
	}
	if writeCaptured == nil {
		writeCaptured = anything
	}
	var chainMatcher matcher
	if c, ok := chain.([]string); ok {
		chainMatcher = _matchPromotionChain_(c)
	} else {
		chainMatcher = wrapMatcher(chain).(matcher)
	}
	var ofInterestMatcher matcher
	if c, ok := ofInterest.([]string); ok {
		ofInterestMatcher = _matchOfInterestSet_(c)
	} else {
		ofInterestMatcher = wrapMatcher(ofInterest).(matcher)
	}
	assignedMatcher := wrapMatcher(assigned).(matcher)
	unassignedMatcher := wrapMatcher(unassigned).(matcher)
	writeCapturedMatcher := wrapMatcher(writeCaptured).(matcher)
	return func(actual any) string {
		model, ok := actual.(PromotionModel)
		if !ok {
			return fmt.Sprintf("Expected a PromotionModel, got %v", actual)
		}
		for _, c := range []struct {
			name string
			m    matcher
			v    any
		}{
			{"chain", chainMatcher, model.PromotedTypes()},
			{"ofInterest", ofInterestMatcher, model.Tested()},
			{"assigned", assignedMatcher, model.Assigned()},
			{"unassigned", unassignedMatcher, model.Unassigned()},
			{"writeCaptured", writeCapturedMatcher, model.WriteCaptured()},
		} {
			if msg := c.m(c.v); msg != "" {
				return "VariableModel " + c.name + ": " + msg
			}
		}
		return ""
	}
}

"""

CONSERVATIVE_JOIN_GO = """func ext5__conservativeJoin(this FlowModel, h FlowAnalysisTestHarness, writtenVariables []Var, capturedVariables []Var) FlowModel {
	keys := func(vs []Var) map[int]struct{} {
		m := map[int]struct{}{}
		for _, v := range vs {
			m[h.PromotionKeyStore().(PromotionKeyStore[Var]).KeyForVariable(v)] = struct{}{}
		}
		return m
	}
	return this.ConservativeJoin(h, keys(writtenVariables), keys(capturedVariables), nil)
}

"""

def cases_fixes(s):
    a = s.index('func _asserts_() Matcher {')
    b = s.index('type _MockNonPromotionReason interface')
    s = s[:a] + MATCHERS_GO + s[b:]
    s = re.sub(r'func ext5__conservativeJoin\(.*?\n\}\n(?=\n(?:func|type|var) )', lambda m: CONSERVATIVE_JOIN_GO.rstrip('\n') + '\n', s, flags=re.S)
    s = s.replace('return rtPtr(Fail("Unexpected call to documentationLink").(*NonPromotionDocumentationLink))', 'Fail("Unexpected call to documentationLink")\nreturn nil')
    s = s.replace('import (\n', 'import (\n\\t"fmt"\n', 1) if 'import (' in s else s.replace('package flow\n', 'package flow\n\nimport "fmt"\n', 1)
    return s

def ident_fix(s):
    def rep(m):
        before = s[:m.start()]
        v = re.findall(r'var (\w+) string = this\.self\._currentToken\(\)', before)[-1]
        return '!identRe.MatchString(%s)' % v
    return re.sub(r'rtTodo\[any\]\("core method RegExp\.matchAsPrefix"\) == nil', rep, s)

LAZY = ['Harness__coreMemberTypes', 'MiniAstOperations__coreGlbs', 'MiniAstOperations__coreLubs',
        'MiniAstOperations__coreDownwardInferenceResults', 'MiniAstOperations__coreNormalizeResults',
        'TypeSystem__objectQuestionType', 'TypeSystem__objectType']

def lazy_vars(s):
    for n in LAZY:
        m = re.search(r'^var %s (.+?) = (.*)$' % n, s, re.M)
        if not m: continue
        s = s.replace(m.group(0), 'var %s_v %s\nvar %s_ok bool\nfunc %s() %s {\nif !%s_ok {\n%s_v = %s\n%s_ok = true\n}\nreturn %s_v\n}' %
                      (n, m.group(1), n, n, m.group(1), n, n, m.group(2), n, n))
        s = re.sub(r'\b%s\b(?!_v|_ok|\(\) )(?!\()' % n, n + '()', s)
        s = s.replace('func %s() ' % (n + '()'), 'func %s() ' % n)
    return s

def record_fixes(s):
    pat = 'rtCast[Rec_F0_string_F1_SharedType](named), rtCast[SharedType](positional)'
    s = s.replace(pat, 'unwrapNamedView(named), unwrapPositional(positional)', 1)
    s = s.replace(pat, 'unwrapNamedSchema(named), unwrapPositional(positional)', 1)
    return s

def per_file(name, s):
    if name == 'type_analyzer_operations':
        s = record_fixes(s)
    s = re.sub(r'_ = append\(\(func\(\) \[\]Variable \{ if context\.ComponentVariables\(\)\[variableName\] == nil \{.*?\}\(\)\), variable\)',
               'context.ComponentVariables()[variableName] = append(context.ComponentVariables()[variableName], variable)', s, flags=re.S)
    s = lazy_vars(s)
    s = s.replace('rtTodo[any]("core static StackTrace.current")', '"stack"')
    s = s.replace('rtTodo[string]("core property JoinedPatternVariableInconsistency.name")', 'this.f_inconsistency.Name()')
    s = s.replace('rtTodo[SharedTypeView]("core property Iterator.current")', 'positionalIterator.Current()')
    if name == 'flow_analysis_cases':
        s = cases_fixes(s)
    if name == 'records_gen':
        s = s.replace('any]', 'comparable]')
    if name == 'flow_link_cases':
        s = s.replace('Rec_Ancestor_Link_Entries_FlowLinkDiffEntry_Link_1', 'Rec_Ancestor_Link_Entries_FlowLinkDiffEntry_Link[_Link]')
        s = re.sub(r'\bfunc\(\) any \{', 'func() any {', s)
    if name == 'mini_types':
        s = mini_types_fixes(s)
        s = ident_fix(s)
        s = re.sub(r'(func \(this \*(\w+)Obj\) Substitute\(substitution map\[TypeParameter\]Type, (?:_|dropTypeFormals) bool\)) FunctionType \{',
                   lambda m: m.group(1) + ' ' + {'namedFunctionParameter': 'NamedFunctionParameter', 'namedType': 'NamedType'}.get(m.group(2), 'Type') + ' {', s)
        s = s.replace('Substitute(substitution map[TypeParameter]Type, _ bool) FunctionType\n', 'Substitute(substitution map[TypeParameter]Type, _ bool) T\n')
    for a, b in LITERAL.get(name, []):
        s = s.replace(a, b)
    s = regex_fixes(name, s)
    if name == 'type_analyzer':
        for a, b in (('MapPatternEntry', 'SharedMapPatternEntry'), ('RecordPatternField', 'SharedRecordPatternField'),
                     ('mapPatternEntryObj', 'sharedMapPatternEntryObj'), ('recordPatternFieldObj', 'sharedRecordPatternFieldObj')):
            s = sub(s, r'\b(init_|New|is_)?%s\b' % a, lambda m: (m.group(1) or '') + b)
    if name == 'mini_ast':
        for a, b in (('MapPatternEntry', 'SharedMapPatternEntry'), ('RecordPatternField', 'SharedRecordPatternField'),
                     ('mapPatternEntryObj', 'sharedMapPatternEntryObj'), ('recordPatternFieldObj', 'sharedRecordPatternFieldObj')):
            s = sub(s, r'\b%s\[' % a, b + '[')
    if name.endswith('_cases'):
        s = sub(s, r'^panic\("unreachable"\)$', 'return nil', re.M)
    return s

def main():
    global ERRORS_SRC
    ERRORS_SRC = open(os.path.join(OUT, 'type_analyzer_test.go.txt')).read()
    ERRORS_SRC = sub(ERRORS_SRC, r'\[Node any, Statement any, Expression any, Variable any, Pattern any, Error any\]', '[Node comparable, Statement comparable, Expression comparable, Variable comparable, Pattern comparable, Error comparable]')
    for n in NAMES:
        src = os.path.join(OUT, n + '_test.go.txt')
        s = open(src).read()
        s = common(per_file(n, s))
        open(os.path.join(ROOT, n + '_test.go'), 'w').write(s)

if __name__ == '__main__':
    main()
