package oracleprint

import (
	"reflect"
	"strconv"
	"strings"
	"sync"

	"github.com/codenameakshay/dartgo/internal/ast"
	. "github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// astPrinter is oracle/lib/vendor/resolved_ast_printer.dart as element_text.dart
// configures it: offsets on, resolution on, no parameter elements, no token ids.
// Resolution properties (staticType, element, ...) are read by their analyzer
// getter names; a node without the getter prints them as null.
type astPrinter struct {
	sink TreeStringSink
	ep   ElementPrinter
}

func writeAstNode(sink TreeStringSink, ep ElementPrinter, node any) {
	n, ok := node.(ast.Node)
	if !ok || isNilValue(node) {
		sink.Writeln("<null>")
		return
	}
	(&astPrinter{sink, ep}).node(n)
}

// Each entry is the resolution lines a node kind writes after its children:
// T type, E element, L type list, R raw value, D declared fragment,
// M matched value type, I read/write of an increment operator, G generic function type fragment.
var astExtras = map[string][]string{
	"AdjacentStrings":                   {"T staticType", "R stringValue"},
	"Annotation":                        {"E element"},
	"AsExpression":                      {"T staticType"},
	"AssignedVariablePattern":           {"E element", "M"},
	"AssignmentExpression":              {"E readElement", "T readType", "E writeElement", "T writeType", "E element", "T staticType"},
	"AwaitExpression":                   {"T staticType"},
	"BinaryExpression":                  {"E element", "T staticInvokeType", "T staticType"},
	"BooleanLiteral":                    {"T staticType"},
	"CascadeExpression":                 {"T staticType"},
	"CastPattern":                       {"M"},
	"CatchClauseParameter":              {"D"},
	"ClassDeclaration":                  {"D"},
	"ClassTypeAlias":                    {"D"},
	"ConditionalExpression":             {"T staticType"},
	"ConstantPattern":                   {"M"},
	"ConstructorDeclaration":            {"D"},
	"ConstructorName":                   {"E element"},
	"ConstructorReference":              {"T staticType"},
	"DeclaredIdentifier":                {"D"},
	"DeclaredVariablePattern":           {"D", "M"},
	"DotShorthandConstructorInvocation": {"R isDotShorthand", "T staticType"},
	"DotShorthandInvocation":            {"R isDotShorthand", "T staticInvokeType", "T staticType", "L typeArgumentTypes"},
	"DotShorthandPropertyAccess":        {"R isDotShorthand", "T staticType"},
	"DoubleLiteral":                     {"T staticType"},
	"EnumConstantDeclaration":           {"E constructorElement", "D"},
	"EnumDeclaration":                   {"D"},
	"ExtensionDeclaration":              {"D"},
	"ExtensionOverride":                 {"E element", "T extendedType", "T staticType", "L typeArgumentTypes"},
	"ExtensionTypeDeclaration":          {"D"},
	"FieldDeclaration":                  {"D"},
	"FieldFormalParameter":              {"D"},
	"FunctionDeclaration":               {"D"},
	"FunctionExpression":                {"D", "T staticType"},
	"FunctionExpressionInvocation":      {"E element", "T staticInvokeType", "T staticType", "L typeArgumentTypes"},
	"FunctionReference":                 {"T staticType", "L typeArgumentTypes"},
	"FunctionTypeAlias":                 {"D"},
	"GenericFunctionType":               {"G", "T type"},
	"GenericTypeAlias":                  {"D"},
	"ImplicitCallReference":             {"E element", "T staticType", "L typeArgumentTypes"},
	"ImportPrefixReference":             {"E element"},
	"IndexExpression":                   {"E element", "T staticType"},
	"InstanceCreationExpression":        {"T staticType"},
	"IntegerLiteral":                    {"T staticType"},
	"IsExpression":                      {"T staticType"},
	"Label":                             {"D"},
	"LabelReference":                    {"E element"},
	"LibraryDirective":                  {"E element"},
	"ListLiteral":                       {"T staticType"},
	"ListPattern":                       {"M", "T requiredType"},
	"LogicalAndPattern":                 {"M"},
	"LogicalOrPattern":                  {"M"},
	"MapPattern":                        {"M", "T requiredType"},
	"MethodDeclaration":                 {"D"},
	"MethodInvocation":                  {"T staticInvokeType", "T staticType", "L typeArgumentTypes"},
	"MixinDeclaration":                  {"D"},
	"NamedType":                         {"E element", "T type"},
	"NullAssertPattern":                 {"M"},
	"NullCheckPattern":                  {"M"},
	"NullLiteral":                       {"T staticType"},
	"ObjectPattern":                     {"M"},
	"ParenthesizedExpression":           {"T staticType"},
	"ParenthesizedPattern":              {"M"},
	"PatternAssignment":                 {"T patternTypeSchema", "T staticType"},
	"PatternField":                      {"E element"},
	"PatternVariableDeclaration":        {"T patternTypeSchema"},
	"PostfixExpression":                 {"I", "E element", "T staticType"},
	"PrefixedIdentifier":                {"E element", "T staticType"},
	"PrefixExpression":                  {"I", "E element", "T staticType"},
	"PrimaryConstructorDeclaration":     {"D"},
	"PropertyAccess":                    {"T staticType"},
	"RecordLiteral":                     {"T staticType"},
	"RecordPattern":                     {"M"},
	"RecordTypeAnnotation":              {"T type"},
	"RedirectingConstructorInvocation":  {"E element"},
	"RegularFormalParameter":            {"D"},
	"RelationalPattern":                 {"E element", "M"},
	"RethrowExpression":                 {"T staticType"},
	"SetOrMapLiteral":                   {"R isMap", "T staticType"},
	"SimpleIdentifier":                  {"E element", "T staticType", "L tearOffTypeArgumentTypes"},
	"StringInterpolation":               {"T staticType", "R stringValue"},
	"SuperConstructorInvocation":        {"E element"},
	"SuperExpression":                   {"T staticType"},
	"SuperFormalParameter":              {"D"},
	"SwitchExpression":                  {"T staticType"},
	"ThisExpression":                    {"T staticType"},
	"ThrowExpression":                   {"T staticType"},
	"TopLevelVariableDeclaration":       {"D"},
	"TypeLiteral":                       {"T staticType"},
	"TypeParameter":                     {"D"},
	"VariableDeclaration":               {"D"},
	"WildcardPattern":                   {"M"},
}

// ponytail: Comment doc blocks and directive resolution (resolvedUri, libraryImport,
// libraryExport, partInclude) are not printed; no element-text node holds them.
func (p *astPrinter) node(n ast.Node) {
	kind := n.NodeKind().String()
	p.sink.Writeln(kind)
	p.sink.WithIndent(func() {
		p.children(n)
		for _, op := range astExtras[kind] {
			code, name, _ := strings.Cut(op, " ")
			switch code {
			case "T":
				p.ep.WriteNamedType(name, asType(prop(n, name)))
			case "E":
				p.ep.WriteNamedElement2(name, asElement(prop(n, name)))
			case "L":
				if types := asTypes(prop(n, name)); types != nil {
					p.ep.WriteTypeList(name, types)
				}
			case "R":
				v := prop(n, name)
				if v == nil && strings.HasPrefix(name, "is") {
					v = false
				}
				p.sink.WritelnWithIndent(name + ": " + rawString(v))
			case "M":
				p.ep.WriteNamedType("matchedValueType", asType(prop(n, "matchedValueType")))
			case "D":
				p.declaredFragment(prop(n, "declaredFragment"))
			case "I":
				if op := prop(n, "operator"); op != nil {
					if lx := op.(*scanner.Token).Lexeme(); lx == "++" || lx == "--" {
						p.ep.WriteNamedElement2("readElement", asElement(prop(n, "readElement")))
						p.ep.WriteNamedType("readType", asType(prop(n, "readType")))
						p.ep.WriteNamedElement2("writeElement", asElement(prop(n, "writeElement")))
						p.ep.WriteNamedType("writeType", asType(prop(n, "writeType")))
					}
				}
			case "G":
				p.genericFunctionTypeFragment(prop(n, "declaredFragment"))
			}
		}
	})
}

func (p *astPrinter) children(n ast.Node) {
	es := ast.NamedChildEntities(n)
	for i := 0; i < len(es); {
		e := es[i]
		j := i + 1
		if isListProp(n, e.Name) {
			for j < len(es) && es[j].Name == e.Name {
				j++
			}
			p.sink.WritelnWithIndent(e.Name)
			p.sink.WithIndent(func() {
				for _, c := range es[i:j] {
					if c.Token != nil {
						p.sink.WriteIndentedLine(func() { p.token(c.Token) })
					} else {
						p.sink.WriteIndent()
						p.node(c.Node)
					}
				}
			})
		} else if e.Token != nil {
			p.sink.WriteIndentedLine(func() {
				p.sink.Write(e.Name + ": ")
				p.token(e.Token)
			})
		} else {
			p.sink.WriteWithIndent(e.Name + ": ")
			p.node(e.Node)
		}
		i = j
	}
}

func (p *astPrinter) token(t *scanner.Token) {
	lx := t.Lexeme()
	if lx == "" {
		lx = "<empty>"
	}
	p.sink.Write(lx + " @" + strconv.Itoa(t.Offset))
	if t.IsSynthetic() {
		p.sink.Write(" <synthetic>")
	}
}

func (p *astPrinter) declaredFragment(f any) {
	switch fr := f.(type) {
	case LocalVariableFragmentImpl:
		p.sink.WriteIndentedLine(func() {
			p.sink.Write("declaredFragment: ")
			p.sink.WriteIf(fr.IsConst(), "isConst ")
			p.sink.WriteIf(fr.IsFinal(), "isFinal ")
			p.sink.WriteIf(fr.IsLate(), "isLate ")
			p.sink.WriteIf(fr.IsPrivate(), "isPrivate ")
			p.sink.WriteIf(fr.IsPublic(), "isPublic ")
			p.sink.WriteIf(fr.IsStatic(), "isStatic ")
			name := ""
			if fr.Name() != nil {
				name = *fr.Name()
			}
			p.sink.Write(name + "@" + rawString(fr.NameOffset()))
		})
		p.sink.WithIndent(func() {
			el := fr.Element().(VariableElementImpl)
			p.sink.WriteIndentedLine(func() {
				p.sink.Write("element:")
				p.variableFlags(el)
			})
			p.sink.WithIndent(func() { p.ep.WriteNamedType("type", el.Type()) })
		})
	case TypeParameterFragmentImpl:
		p.ep.WriteNamedFragment("declaredFragment", fr)
		p.sink.WithIndent(func() {
			p.ep.WriteNamedType("defaultType", fr.Element().(TypeParameterElementImpl).DefaultType())
		})
	default:
		frag, _ := f.(Fragment)
		p.ep.WriteNamedFragment("declaredFragment", frag)
		switch fr := f.(type) {
		case ExecutableFragmentImpl:
			p.sink.WithIndent(func() {
				el := fr.Element().(ExecutableElementImpl)
				p.ep.WriteNamedElement2("element", el)
				p.sink.WithIndent(func() { p.ep.WriteNamedType("type", el.Type()) })
			})
		case FormalParameterFragmentImpl:
			p.sink.WithIndent(func() {
				el := fr.Element().(FormalParameterElementImpl)
				p.sink.WriteIndentedLine(func() {
					p.sink.Write("element:")
					p.variableFlags(el)
				})
				p.sink.WithIndent(func() {
					p.ep.WriteNamedType("type", el.Type())
					if ff, ok := el.(FieldFormalParameterElementImpl); ok {
						var field Element
						if fe := ff.Field(); !isNilValue(fe) {
							field = fe
						}
						p.ep.WriteNamedElement2("field", field)
					}
				})
			})
		}
	}
}

func (p *astPrinter) variableFlags(e VariableElementImpl) {
	p.sink.WriteIf(e.HasImplicitType(), " hasImplicitType")
	p.sink.WriteIf(e.IsConst(), " isConst")
	p.sink.WriteIf(e.IsFinal(), " isFinal")
	p.sink.WriteIf(e.IsLate(), " isLate")
	p.sink.WriteIf(e.IsPrivate(), " isPrivate")
	p.sink.WriteIf(e.IsPublic(), " isPublic")
	p.sink.WriteIf(e.IsStatic(), " isStatic")
}

func (p *astPrinter) genericFunctionTypeFragment(f any) {
	p.sink.WriteWithIndent("declaredFragment: ")
	fr, ok := f.(GenericFunctionTypeFragmentImpl)
	if !ok {
		p.sink.Writeln("<null>")
		return
	}
	p.sink.WithIndent(func() {
		p.sink.Writeln("GenericFunctionTypeElement")
		p.sink.WritelnWithIndent("parameters")
		p.sink.WithIndent(func() {
			for _, param := range fr.FormalParameters() {
				pf := param.(FormalParameterFragmentImpl)
				name := "<empty>"
				if pf.Name() != nil {
					name = *pf.Name()
				}
				p.sink.WritelnWithIndent(name)
				p.sink.WithIndent(func() {
					switch {
					case pf.IsOptionalNamed():
						p.sink.WritelnWithIndent("kind: optional named")
					case pf.IsOptionalPositional():
						p.sink.WritelnWithIndent("kind: optional positional")
					case pf.IsRequiredNamed():
						p.sink.WritelnWithIndent("kind: required named")
					default:
						p.sink.WritelnWithIndent("kind: required positional")
					}
					el := pf.Element().(FormalParameterElementImpl)
					p.sink.WriteIndentedLine(func() {
						p.sink.Write("element:")
						p.sink.WriteIf(el.HasImplicitType(), " hasImplicitType")
						p.sink.WriteIf(el.IsConst(), " isConst")
						p.sink.WriteIf(el.IsFinal(), " isFinal")
					})
					p.sink.WithIndent(func() { p.ep.WriteNamedType("type", el.Type()) })
				})
			}
		})
		el := fr.Element().(GenericFunctionTypeElementImpl)
		p.ep.WriteNamedType("returnType", el.ReturnType())
		p.ep.WriteNamedType("type", el.Type())
	})
}

// prop calls the getter of the analyzer property name on the node, or returns nil.
func prop(n ast.Node, name string) any {
	m := reflect.ValueOf(n).MethodByName(strings.ToUpper(name[:1]) + name[1:])
	if !m.IsValid() || m.Type().NumIn() != 0 || m.Type().NumOut() != 1 {
		return nil
	}
	v := m.Call(nil)[0]
	if (v.Kind() == reflect.Interface || v.Kind() == reflect.Pointer || v.Kind() == reflect.Slice || v.Kind() == reflect.Map) && v.IsNil() {
		return nil
	}
	return v.Interface()
}

var listProps sync.Map

// isListProp reports whether the property is a NodeList or a token list, which the
// analyzer prints as a header line over its items.
func isListProp(n ast.Node, name string) bool {
	key := reflect.TypeOf(n).String() + "." + name
	if v, ok := listProps.Load(key); ok {
		return v.(bool)
	}
	list := false
	if m, ok := reflect.TypeOf(n).MethodByName(strings.ToUpper(name[:1]) + name[1:]); ok && m.Type.NumOut() == 1 {
		t := m.Type.Out(0)
		list = t.Kind() == reflect.Slice || t.Kind() == reflect.Pointer && strings.HasPrefix(t.Elem().Name(), "NodeList[")
	}
	listProps.Store(key, list)
	return list
}

func isNilValue(x any) bool {
	if x == nil {
		return true
	}
	v := reflect.ValueOf(x)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Slice, reflect.Map, reflect.Func:
		return v.IsNil()
	}
	return false
}

func asType(x any) DartType {
	t, _ := x.(DartType)
	return t
}

func asElement(x any) Element {
	e, _ := x.(Element)
	return e
}

func asTypes(x any) []DartType {
	switch v := x.(type) {
	case []DartType:
		return v
	case nil:
		return nil
	}
	rv := reflect.ValueOf(x)
	if rv.Kind() != reflect.Slice {
		return nil
	}
	out := make([]DartType, 0, rv.Len())
	for i := 0; i < rv.Len(); i++ {
		out = append(out, asType(rv.Index(i).Interface()))
	}
	return out
}

func rawString(x any) string {
	switch v := x.(type) {
	case nil:
		return "null"
	case *string:
		if v == nil {
			return "null"
		}
		return *v
	case *int:
		if v == nil {
			return "null"
		}
		return strconv.Itoa(*v)
	case bool:
		return strconv.FormatBool(v)
	}
	return rtStr(x)
}
