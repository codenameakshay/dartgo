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

// astPrinter is oracle/lib/vendor/resolved_ast_printer.dart with resolution on and no
// token ids. element_text.dart prints with offsets and without parameter elements;
// resolved_dump.dart with both. Resolution properties (staticType, element, ...) are
// read by their analyzer getter names; a node without the getter prints them as null.
type astPrinter struct {
	sink                TreeStringSink
	ep                  ElementPrinter
	params              bool
	noOffsets           bool
	mayCompleteNormally bool
}

func writeAstNode(sink TreeStringSink, ep ElementPrinter, node any) {
	n, ok := node.(ast.Node)
	if !ok || isNilValue(node) {
		sink.Writeln("<null>")
		return
	}
	(&astPrinter{sink: sink, ep: ep}).node(n)
}

// Each entry is the resolution lines a node kind writes after its children:
// T type, E element, L type list, R raw value, D declared fragment,
// M matched value type, I read/write of an increment operator, G generic function type fragment,
// P corresponding parameter, C doc comment details, U configuration resolvedUri,
// X directive element (libraryImport, libraryExport, partInclude).
var astExtras = sync.OnceValue(func() map[string][]string {
	return map[string][]string{
		"AdjacentStrings":                   {"P", "T staticType", "R stringValue"},
		"Annotation":                        {"E element"},
		"AsExpression":                      {"P", "T staticType"},
		"AssignedVariablePattern":           {"E element", "M"},
		"AssignmentExpression":              {"P", "E readElement", "T readType", "E writeElement", "T writeType", "E element", "T staticType"},
		"AwaitExpression":                   {"P", "T staticType"},
		"BinaryExpression":                  {"P", "E element", "T staticInvokeType", "T staticType"},
		"BooleanLiteral":                    {"P", "T staticType"},
		"CascadeExpression":                 {"P", "T staticType"},
		"CastPattern":                       {"M"},
		"CatchClauseParameter":              {"D"},
		"ClassDeclaration":                  {"D"},
		"ClassTypeAlias":                    {"D"},
		"Comment":                           {"C"},
		"ConditionalExpression":             {"P", "T staticType"},
		"Configuration":                     {"U"},
		"ConstantPattern":                   {"M"},
		"ConstructorDeclaration":            {"D"},
		"ConstructorFieldInitializer":       {"E fieldElement"},
		"ConstructorName":                   {"E element"},
		"ConstructorReference":              {"P", "T staticType"},
		"DeclaredIdentifier":                {"D"},
		"DeclaredVariablePattern":           {"D", "M"},
		"DotShorthandConstructorInvocation": {"P", "T staticType"},
		"DotShorthandInvocation":            {"P", "T staticInvokeType", "T staticType", "L typeArgumentTypes"},
		"DotShorthandPropertyAccess":        {"P", "T staticType"},
		"DoubleLiteral":                     {"P", "T staticType"},
		"EnumConstantDeclaration":           {"E constructorElement", "D"},
		"EnumDeclaration":                   {"D"},
		"ExportDirective":                   {"X libraryExport"},
		"ExtensionDeclaration":              {"D"},
		"ExtensionOverride":                 {"E element", "T extendedType", "T staticType", "L typeArgumentTypes"},
		"ExtensionTypeDeclaration":          {"D"},
		"FieldDeclaration":                  {"D"},
		"FieldFormalParameter":              {"D"},
		"ForEachPartsWithIdentifier":        {"W"},
		"FunctionDeclaration":               {"D"},
		"FunctionExpression":                {"D", "P", "T staticType"},
		"FunctionExpressionInvocation":      {"E element", "T staticInvokeType", "T staticType", "L typeArgumentTypes"},
		"FunctionReference":                 {"P", "T staticType", "L typeArgumentTypes"},
		"FunctionTypeAlias":                 {"D"},
		"GenericFunctionType":               {"G", "T type"},
		"GenericTypeAlias":                  {"D"},
		"ImplicitCallReference":             {"P", "E element", "T staticType", "L typeArgumentTypes"},
		"ImportDirective":                   {"X libraryImport"},
		"ImportPrefixReference":             {"E element"},
		"IndexExpression":                   {"P", "E element", "T staticType"},
		"InstanceCreationExpression":        {"P", "T staticType"},
		"IntegerLiteral":                    {"P", "T staticType"},
		"IsExpression":                      {"P", "T staticType"},
		"Label":                             {"D"},
		"LabelReference":                    {"E element"},
		"LibraryDirective":                  {"E element"},
		"ListLiteral":                       {"P", "T staticType"},
		"ListPattern":                       {"M", "T requiredType"},
		"LogicalAndPattern":                 {"M"},
		"LogicalOrPattern":                  {"M"},
		"MapPattern":                        {"M", "T requiredType"},
		"MethodDeclaration":                 {"D"},
		"MethodInvocation":                  {"P", "T staticInvokeType", "T staticType", "L typeArgumentTypes"},
		"MixinDeclaration":                  {"D"},
		"NamedArgument":                     {"P"},
		"NamedType":                         {"E element", "T type"},
		"NullAssertPattern":                 {"M"},
		"NullCheckPattern":                  {"M"},
		"NullLiteral":                       {"P", "T staticType"},
		"ObjectPattern":                     {"M"},
		"ParenthesizedExpression":           {"P", "T staticType"},
		"ParenthesizedPattern":              {"M"},
		"PartDirective":                     {"X partInclude"},
		"PatternAssignment":                 {"T patternTypeSchema", "T staticType"},
		"PatternField":                      {"E element"},
		"PatternVariableDeclaration":        {"T patternTypeSchema"},
		"PostfixExpression":                 {"P", "I", "E element", "T staticType"},
		"PrefixExpression":                  {"P", "I", "E element", "T staticType"},
		"PrefixedIdentifier":                {"P", "E element", "T staticType"},
		"PrimaryConstructorDeclaration":     {"D"},
		"PropertyAccess":                    {"P", "T staticType"},
		"RecordLiteral":                     {"T staticType"},
		"RecordPattern":                     {"M"},
		"RecordTypeAnnotation":              {"T type"},
		"RedirectingConstructorInvocation":  {"E element"},
		"RegularFormalParameter":            {"D"},
		"RelationalPattern":                 {"E element", "M"},
		"RethrowExpression":                 {"P", "T staticType"},
		"SetOrMapLiteral":                   {"R isMap", "P", "T staticType"},
		"SimpleIdentifier":                  {"P", "E element", "T staticType", "L tearOffTypeArgumentTypes"},
		"StringInterpolation":               {"P", "T staticType", "R stringValue"},
		"SuperConstructorInvocation":        {"E element"},
		"SuperExpression":                   {"T staticType"},
		"SuperFormalParameter":              {"D"},
		"SwitchExpression":                  {"P", "T staticType"},
		"SymbolLiteral":                     {"P"},
		"ThisExpression":                    {"P", "T staticType"},
		"ThrowExpression":                   {"P", "T staticType"},
		"TopLevelVariableDeclaration":       {"D"},
		"TypeLiteral":                       {"P", "T staticType"},
		"TypeParameter":                     {"D"},
		"VariableDeclaration":               {"D"},
		"WildcardPattern":                   {"M"},
	}
})

func (p *astPrinter) node(n ast.Node) {
	kind := n.NodeKind().String()
	p.sink.Writeln(kind)
	p.sink.WithIndent(func() {
		p.children(n)
		if s, ok := n.(ast.Statement); ok && p.mayCompleteNormally {
			p.sink.WritelnWithIndent("mayCompleteNormally: " + strconv.FormatBool(s.MayCompleteNormally()))
		}
		for _, op := range astExtras()[kind] {
			code, name, _ := strings.Cut(op, " ")
			switch code {
			case "W":
				p.namedWriteResolution(n.(*ast.ForEachPartsWithIdentifier).Write())
			case "T":
				p.ep.WriteNamedType(name, asType(prop(n, name)))
			case "E":
				target := n
				if pi, ok := n.(*ast.PrefixedIdentifier); ok {
					target = pi.Identifier()
				}
				p.ep.WriteNamedElement2(name, asElement(prop(target, name)))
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
			case "P":
				p.parameterElement(n)
			case "C":
				p.comment(n.(*ast.Comment))
			case "U":
				p.sink.WriteWithIndent("resolvedUri: ")
				uri, _ := prop(n, "resolvedUri").(DirectiveUri)
				p.ep.WriteDirectiveUri(uri)
			case "X":
				switch v := prop(n, name); name {
				case "libraryImport":
					e, _ := v.(LibraryImport)
					p.ep.WriteLibraryImport(name, e)
				case "libraryExport":
					e, _ := v.(LibraryExport)
					p.ep.WriteLibraryExport(name, e)
				default:
					e, _ := v.(PartInclude)
					p.ep.WritePartInclude(name, e)
				}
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
	p.sink.Write(lx)
	if !p.noOffsets {
		p.sink.Write(" @" + strconv.Itoa(t.Offset))
	}
	if t.IsSynthetic() {
		p.sink.Write(" <synthetic>")
	}
}

// parameterElement writes the parameter an argument, a right operand or an index binds to.
func (p *astPrinter) parameterElement(n ast.Node) {
	if !p.params {
		return
	}
	parent := n.Parent()
	write := false
	if _, ok := n.(ast.Argument); ok {
		_, write = parent.(*ast.ArgumentList)
	}
	if e, ok := n.(ast.Expression); ok && !write {
		switch x := parent.(type) {
		case *ast.AssignmentExpression:
			write = ast.Node(x.RightHandSide()) == ast.Node(e)
		case *ast.BinaryExpression:
			write = ast.Node(x.RightOperand()) == ast.Node(e)
		case *ast.IndexExpression:
			write = ast.Node(x.Index()) == ast.Node(e)
		}
	}
	if write {
		var param Element
		if a, ok := n.(ast.Argument); ok {
			if e := ast.ArgumentCorrespondingParameter(a); !isNilValue(e) {
				param = e
			}
		}
		p.ep.WriteNamedElement2("correspondingParameter", param)
	}
}

// docDirectiveNames are the Dart enum names of the doc directive types whose directive
// name is not one.
var docDirectiveNames = sync.OnceValue(func() map[string]string {
	return map[string]string{
		"end-inject-html": "endInjectHtml",
		"end-tool":        "endTool",
		"endtemplate":     "endTemplate",
		"inject-html":     "injectHtml",
	}
})

func (p *astPrinter) comment(c *ast.Comment) {
	if blocks := c.CodeBlocks(); len(blocks) > 0 {
		p.sink.WritelnWithIndent("codeBlocks")
		p.sink.WithIndent(func() {
			for _, b := range blocks {
				p.sink.WritelnWithIndent("MdCodeBlock")
				p.sink.WithIndent(func() {
					info := "<empty>"
					if b.InfoString != nil {
						info = *b.InfoString
					}
					p.sink.WritelnWithIndent("infoString: " + info)
					typ := "CodeBlockType.fenced"
					if b.Type == ast.CodeBlockIndented {
						typ = "CodeBlockType.indented"
					}
					p.sink.WritelnWithIndent("type: " + typ)
					p.sink.WritelnWithIndent("lines")
					p.sink.WithIndent(func() {
						for _, l := range b.Lines {
							p.sink.WritelnWithIndent("MdCodeBlockLine")
							p.sink.WithIndent(func() {
								p.sink.WritelnWithIndent("offset: " + strconv.Itoa(l.Offset))
								p.sink.WritelnWithIndent("length: " + strconv.Itoa(l.Length))
							})
						}
					})
				})
			}
		})
	}
	if imports := c.DocImports(); len(imports) > 0 {
		p.sink.WritelnWithIndent("docImports")
		p.sink.WithIndent(func() {
			for _, d := range imports {
				p.sink.WritelnWithIndent("DocImport")
				p.sink.WithIndent(func() {
					p.sink.WritelnWithIndent("offset: " + strconv.Itoa(d.Offset))
					if d.Import != nil {
						p.sink.WriteWithIndent("import: ")
						p.node(d.Import)
					}
				})
			}
		})
	}
	if directives := c.DocDirectives(); len(directives) > 0 {
		p.sink.WritelnWithIndent("docDirectives")
		p.sink.WithIndent(func() {
			for _, d := range directives {
				switch d := d.(type) {
				case *ast.SimpleDocDirective:
					p.sink.WritelnWithIndent("SimpleDocDirective")
					p.sink.WithIndent(func() {
						p.sink.WritelnWithIndent("tag")
						p.docDirectiveTag(d.Tag)
					})
				case *ast.BlockDocDirective:
					p.sink.WritelnWithIndent("BlockDocDirective")
					p.sink.WithIndent(func() {
						p.sink.WritelnWithIndent("openingTag")
						p.docDirectiveTag(d.OpeningTag)
						if d.ClosingTag != nil {
							p.sink.WritelnWithIndent("closingTag")
							p.docDirectiveTag(d.ClosingTag)
						}
					})
				}
			}
		})
	}
	if c.HasNodoc() {
		p.sink.WritelnWithIndent("hasNodoc: true")
	}
}

func (p *astPrinter) docDirectiveTag(t *ast.DocDirectiveTag) {
	p.sink.WithIndent(func() {
		p.sink.WritelnWithIndent("offset: [" + strconv.Itoa(t.Offset) + ", " + strconv.Itoa(t.End) + "]")
		name := t.Type.Name
		if n, ok := docDirectiveNames()[name]; ok {
			name = n
		}
		p.sink.WritelnWithIndent("type: [DocDirectiveType." + name + "]")
		if positional := t.PositionalArguments; len(positional) > 0 {
			p.sink.WritelnWithIndent("positionalArguments")
			p.sink.WithIndent(func() {
				for _, a := range positional {
					p.sink.WritelnWithIndent(a.Value)
				}
			})
		}
		if named := t.NamedArguments; len(named) > 0 {
			p.sink.WritelnWithIndent("namedArguments")
			p.sink.WithIndent(func() {
				for _, a := range named {
					p.sink.WriteWithIndent(rawString(a.Name))
					p.sink.Writeln("=" + a.Value)
				}
			})
		}
	})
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

func (p *astPrinter) namedWriteResolution(resolution ast.NamedWriteResolution) {
	var kind string
	var element Element
	var typ TypeImpl
	switch r := resolution.(type) {
	case nil:
		p.sink.WritelnWithIndent("write: <null>")
		return
	case *ast.InvalidNamedWriteResolution:
		p.sink.WritelnWithIndent("write: InvalidNamedWriteResolution")
		p.sink.WithIndent(func() { p.ep.WriteNamedElement2("recoveryElement", r.RecoveryElement) })
		return
	case *ast.SetterInvocationResolution:
		kind, element, typ = "SetterInvocationResolution", r.Element, r.AcceptedType
	case *ast.VariableWriteResolution:
		kind, element, typ = "VariableWriteResolution", r.Element, r.AcceptedType
	case *ast.DynamicPropertyWriteResolution:
		kind, typ = "DynamicPropertyWriteResolution", r.AcceptedType
	}
	p.sink.WritelnWithIndent("write: " + kind)
	p.sink.WithIndent(func() {
		if kind != "DynamicPropertyWriteResolution" {
			p.ep.WriteNamedElement2("element", element)
		}
		p.ep.WriteNamedType("acceptedType", typ)
	})
}
