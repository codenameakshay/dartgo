package link

import (
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	. "github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// applyInformativeData is InformativeDataApplier.applyFromBytes with the informative
// data read straight from the unit's syntax tree instead of from the bytes
// _InfoBuilder writes: code ranges, name and keyword offsets and documentation
// comments, paired with the fragments in the same order (summary2/informative_data.dart).
// Constant offsets need no applying: the constant ASTs are the tree's own nodes.
func applyInformativeData(fragment LibraryFragmentImpl, unit *ast.CompilationUnit) {
	var classes, classTypeAliases, enums, extensions, extensionTypes, mixins []ast.Node
	var functions, getters, setters, typeAliases []ast.Node
	var variables []*ast.VariableDeclaration
	for _, d := range unit.Declarations().Slice() {
		switch d := d.(type) {
		case *ast.ClassDeclaration:
			classes = append(classes, d)
		case *ast.ClassTypeAlias:
			classTypeAliases = append(classTypeAliases, d)
		case *ast.EnumDeclaration:
			enums = append(enums, d)
		case *ast.ExtensionDeclaration:
			extensions = append(extensions, d)
		case *ast.ExtensionTypeDeclaration:
			extensionTypes = append(extensionTypes, d)
		case *ast.MixinDeclaration:
			mixins = append(mixins, d)
		case *ast.FunctionDeclaration:
			switch {
			case d.IsGetter():
				getters = append(getters, d)
			case d.IsSetter():
				setters = append(setters, d)
			default:
				functions = append(functions, d)
			}
		case *ast.TopLevelVariableDeclaration:
			variables = append(variables, d.Variables().Variables().Slice()...)
		case *ast.FunctionTypeAlias, *ast.GenericTypeAlias:
			typeAliases = append(typeAliases, d)
		}
	}
	var imports []*ast.ImportDirective
	var exports []*ast.ExportDirective
	var parts []*ast.PartDirective
	var libraryDirective *ast.LibraryDirective
	for _, d := range unit.Directives().Slice() {
		switch d := d.(type) {
		case *ast.ImportDirective:
			imports = append(imports, d)
		case *ast.ExportDirective:
			exports = append(exports, d)
		case *ast.PartDirective:
			parts = append(parts, d)
		case *ast.LibraryDirective:
			if libraryDirective == nil {
				libraryDirective = d
			}
		}
	}

	library := fragment.Element().(LibraryElementImpl)
	if library.Internal().FirstFragment() == fragment {
		nameOffset, nameLength := -1, 0
		if libraryDirective != nil && libraryDirective.Name() != nil {
			nameOffset, nameLength = libraryDirective.Name().Offset(), libraryDirective.Name().Length()
		}
		library.SetNameOffset(nameOffset)
		library.SetNameLength(nameLength)
		var doc *string
		if first := rtFirstOrNull(unit.Directives().Slice()); first != nil {
			doc = docOf(first)
		}
		library.SetDocumentationComment(doc)
	}
	fragment.SetCodeRange(unit.Offset(), unit.Length())
	fragment.SetLineInfo(NewLineInfo(unit.LineInfo().LineStarts))

	pairs(fragment.LibraryImports(), imports, func(i LibraryImport, node *ast.ImportDirective) {
		element := i.(LibraryImportImpl)
		element.SetImportKeywordOffset(node.ImportKeyword().Offset)
		if prefix := rtAsNil[PrefixFragmentImpl](element.Prefix()); prefix != nil {
			var prefixOffset *int
			if p := node.Prefix(); p != nil {
				prefixOffset = offsetIfNotEmpty(p.Token())
			}
			prefix.SetNameOffset(prefixOffset)
			if prefixOffset != nil {
				prefix.SetOffset(*prefixOffset)
			} else {
				prefix.SetOffset(node.ImportKeyword().Offset)
			}
		}
		applyCombinators(element.Combinators(), node.Combinators())
	})
	pairs(fragment.LibraryExports(), exports, func(e LibraryExport, node *ast.ExportDirective) {
		element := e.(LibraryExportImpl)
		element.SetExportKeywordOffset(node.ExportKeyword().Offset)
		applyCombinators(element.Combinators(), node.Combinators())
	})
	pairs(fragment.Parts(), parts, func(element PartIncludeImpl, node *ast.PartDirective) {
		element.SetPartKeywordOffset(node.PartKeyword().Offset)
	})

	applyExecutables(withOrigin(fragmentsOf(fragment.Getters())), getters)
	applyExecutables(withOrigin(fragmentsOf(fragment.Setters())), setters)
	var plainClasses, mixinApplications []FragmentImpl
	for _, c := range fragmentsOf(fragment.Classes()) {
		if c.(ClassFragmentImpl).IsMixinApplication() {
			mixinApplications = append(mixinApplications, c)
		} else {
			plainClasses = append(plainClasses, c)
		}
	}
	pairs(plainClasses, classes, applyInstance)
	pairs(mixinApplications, classTypeAliases, func(f FragmentImpl, node ast.Node) {
		n := node.(*ast.ClassTypeAlias)
		applyNode(f, n, n.Name())
		applyTypeParameters(fragmentsOf(f.(ClassFragmentImpl).TypeParameters()), n.TypeParameters())
	})
	pairs(fragmentsOf(fragment.Enums()), enums, applyInstance)
	pairs(fragmentsOf(fragment.Extensions()), extensions, applyInstance)
	pairs(fragmentsOf(fragment.ExtensionTypes()), extensionTypes, applyInstance)
	applyExecutables(fragmentsOf(fragment.Functions()), functions)
	pairs(fragmentsOf(fragment.Mixins()), mixins, applyInstance)
	pairs(withOrigin(fragmentsOf(fragment.TopLevelVariables())), variables, applyVariable)
	pairs(fragmentsOf(fragment.TypeAliases()), typeAliases, func(f FragmentImpl, node ast.Node) {
		var name *scanner.Token
		var typeParameters *ast.TypeParameterList
		switch n := node.(type) {
		case *ast.FunctionTypeAlias:
			name, typeParameters = n.Name(), n.TypeParameters()
		case *ast.GenericTypeAlias:
			name, typeParameters = n.Name(), n.TypeParameters()
		}
		applyNode(f, node, name)
		applyTypeParameters(fragmentsOf(f.(TypeAliasFragmentImpl).TypeParameters()), typeParameters)
	})
}

// pairs is forCorrespondingPairs: f on the elements at the same index, as far as
// the shorter list goes.
func pairs[F, N any](fragments []F, nodes []N, f func(F, N)) {
	for i := 0; i < len(fragments) && i < len(nodes); i++ {
		f(fragments[i], nodes[i])
	}
}

func fragmentsOf[T any](s []T) []FragmentImpl {
	out := make([]FragmentImpl, 0, len(s))
	for _, x := range s {
		out = append(out, any(x).(FragmentImpl))
	}
	return out
}

func withOrigin(fragments []FragmentImpl) []FragmentImpl {
	var out []FragmentImpl
	for _, f := range fragments {
		if o, ok := f.(interface{ IsOriginDeclaration() bool }); !ok || o.IsOriginDeclaration() {
			out = append(out, f)
		}
	}
	return out
}

func offsetIfNotEmpty(t *scanner.Token) *int {
	if t == nil || t.Lexeme() == "" {
		return nil
	}
	return rtPtr(t.Offset)
}

// docOf is getCommentNodeRawText of the node's documentation comment. A variable
// without its own comment has the one of its field or top-level declaration, as
// VariableDeclarationImpl.documentationComment does.
func docOf(node ast.Node) *string {
	annotated, ok := node.(ast.AnnotatedNode)
	if !ok || isNilNode(annotated) {
		return nil
	}
	comment := annotated.DocumentationComment()
	if v, ok := node.(*ast.VariableDeclaration); ok && comment == nil {
		if declaration, ok := v.Parent().Parent().(ast.AnnotatedNode); ok {
			comment = declaration.DocumentationComment()
		}
	}
	if comment == nil {
		return nil
	}
	tokens := comment.Tokens()
	if len(tokens) == 1 {
		return rtPtr(strings.ReplaceAll(tokens[0].Lexeme(), "\r\n", "\n"))
	}
	lexemes := make([]string, len(tokens))
	for i, t := range tokens {
		lexemes[i] = t.Lexeme()
	}
	return rtPtr(strings.Join(lexemes, "\n"))
}

func setNameOffset(f FragmentImpl, offset *int) {
	if s, ok := f.(interface{ SetNameOffset(*int) }); ok {
		s.SetNameOffset(offset)
	}
}

func setRange(f FragmentImpl, firstTokenOffset, codeOffset, codeLength int, nameOffset *int, doc *string) {
	f.SetCodeRange(codeOffset, codeLength)
	f.SetFirstTokenOffset(rtPtr(firstTokenOffset))
	setNameOffset(f, nameOffset)
	f.SetDocumentationComment(doc)
}

// applyNode is the common part of the _Info* of a declaration spanning node.
func applyNode(f FragmentImpl, node ast.Node, name *scanner.Token) {
	setRange(f, node.Offset(), node.Offset(), node.Length(), offsetIfNotEmpty(name), docOf(node))
}

func applyCombinators(elements []NamespaceCombinator, nodes *ast.NodeList[ast.Combinator]) {
	pairs(elements, nodes.Slice(), func(element NamespaceCombinator, node ast.Combinator) {
		switch element := element.(type) {
		case ShowElementCombinatorImpl:
			element.SetOffset(node.Offset())
			element.SetEnd(node.End())
		case HideElementCombinatorImpl:
			element.SetOffset(node.Offset())
			element.SetEnd(node.End())
		}
	})
}

func applyTypeParameters(fragments []FragmentImpl, list *ast.TypeParameterList) {
	if list == nil {
		return
	}
	pairs(fragments, list.TypeParameters().Slice(), func(f FragmentImpl, node *ast.TypeParameter) {
		f.SetCodeRange(node.Offset(), node.Length())
		f.SetFirstTokenOffset(rtPtr(node.Offset()))
		setNameOffset(f, offsetIfNotEmpty(node.Name()))
	})
}

func applyFormalParameters(fragments []FragmentImpl, list *ast.FormalParameterList) {
	if list == nil {
		return
	}
	pairs(withOrigin(fragments), list.Parameters().Slice(), func(f FragmentImpl, node ast.FormalParameter) {
		applyNode(f, node, node.Name())
	})
}

func executableParts(node ast.Node) (name *scanner.Token, typeParameters *ast.TypeParameterList, parameters *ast.FormalParameterList) {
	switch n := node.(type) {
	case *ast.FunctionDeclaration:
		return n.Name(), n.FunctionExpression().TypeParameters(), n.FunctionExpression().Parameters()
	case *ast.MethodDeclaration:
		return n.Name(), n.TypeParameters(), n.Parameters()
	}
	return nil, nil, nil
}

// applyExecutables is _applyToAccessors, _applyToFunctionDeclaration and
// _applyToMethods; only the accessors leave their type parameters alone.
func applyExecutables(fragments []FragmentImpl, nodes []ast.Node) {
	pairs(fragments, nodes, func(f FragmentImpl, node ast.Node) {
		name, typeParameters, parameters := executableParts(node)
		applyNode(f, node, name)
		executable := f.(ExecutableFragmentImpl)
		if _, isAccessor := f.(PropertyAccessorFragmentImpl); !isAccessor {
			applyTypeParameters(fragmentsOf(executable.TypeParameters()), typeParameters)
		}
		applyFormalParameters(fragmentsOf(executable.FormalParameters()), parameters)
	})
}

func codeOffsetForVariable(node *ast.VariableDeclaration) int {
	list := node.Parent().(*ast.VariableDeclarationList)
	if list.Variables().Slice()[0] == node {
		return list.Parent().Offset()
	}
	return node.Offset()
}

func applyVariable(f FragmentImpl, node *ast.VariableDeclaration) {
	codeOffset := codeOffsetForVariable(node)
	setRange(f, node.Offset(), codeOffset, node.End()-codeOffset, offsetIfNotEmpty(node.Name()), docOf(node))
}

// applyInstance is _applyToClassDeclaration, _applyToEnumDeclaration,
// _applyToExtensionDeclaration, _applyToExtensionTypeDeclaration and
// _applyToMixinDeclaration, with the members applied eagerly as applyFromBytes does.
func applyInstance(f FragmentImpl, node ast.Node) {
	var name *scanner.Token
	var typeParameters *ast.TypeParameterList
	var primary *ast.PrimaryConstructorDeclaration
	var members []ast.ClassMember
	var enumConstants []*ast.EnumConstantDeclaration
	namePart := func(p ast.ClassNamePart) {
		name, typeParameters = p.TypeName(), p.TypeParameters()
		primary, _ = p.(*ast.PrimaryConstructorDeclaration)
	}
	switch n := node.(type) {
	case *ast.ClassDeclaration:
		namePart(n.NamePart())
		members = n.Body().Members().Slice()
	case *ast.EnumDeclaration:
		namePart(n.NamePart())
		members = n.Body().Members().Slice()
		enumConstants = n.Body().Constants().Slice()
	case *ast.ExtensionDeclaration:
		name, typeParameters = n.Name(), n.TypeParameters()
		members = n.Body().Members().Slice()
	case *ast.ExtensionTypeDeclaration:
		namePart(n.NamePart())
		members = n.Body().Members().Slice()
	case *ast.MixinDeclaration:
		name, typeParameters = n.Name(), n.TypeParameters()
		members = n.Body().Members().Slice()
	}
	applyNode(f, node, name)
	instance := f.(InstanceFragmentImpl)
	applyTypeParameters(fragmentsOf(instance.TypeParameters()), typeParameters)

	var getters, setters, methods []ast.Node
	var constructors []ast.Node
	var body *ast.PrimaryConstructorBody
	var fieldNodes []ast.Node
	for _, c := range enumConstants {
		fieldNodes = append(fieldNodes, c)
	}
	for _, member := range members {
		switch m := member.(type) {
		case *ast.MethodDeclaration:
			switch {
			case m.IsGetter():
				getters = append(getters, m)
			case m.IsSetter():
				setters = append(setters, m)
			default:
				methods = append(methods, m)
			}
		case *ast.FieldDeclaration:
			for _, v := range m.Fields().Variables().Slice() {
				fieldNodes = append(fieldNodes, v)
			}
		case *ast.ConstructorDeclaration:
			constructors = append(constructors, m)
		case *ast.PrimaryConstructorBody:
			if body == nil {
				body = m
			}
		}
	}
	if primary != nil {
		constructors = append([]ast.Node{primary}, constructors...)
	}
	if iface, ok := f.(InterfaceFragmentImpl); ok {
		pairs(withOrigin(fragmentsOf(iface.Constructors())), constructors, func(f FragmentImpl, node ast.Node) {
			switch n := node.(type) {
			case *ast.PrimaryConstructorDeclaration:
				applyPrimaryConstructor(f, n, body)
			case *ast.ConstructorDeclaration:
				applyConstructor(f, n)
			}
		})
	}
	pairs(withOrigin(fragmentsOf(instance.Fields())), fieldNodes, func(f FragmentImpl, node ast.Node) {
		switch n := node.(type) {
		case *ast.VariableDeclaration:
			applyVariable(f, n)
		case *ast.EnumConstantDeclaration:
			setRange(f, n.Offset(), n.Offset(), n.End()-n.Offset(), offsetIfNotEmpty(n.Name()), docOf(n))
		}
	})
	applyExecutables(withOrigin(fragmentsOf(instance.Getters())), getters)
	applyExecutables(withOrigin(fragmentsOf(instance.Setters())), setters)
	applyExecutables(fragmentsOf(instance.Methods()), methods)
}

func endOf(t *scanner.Token) *int {
	if t == nil {
		return nil
	}
	return rtPtr(t.End())
}

func offsetOf(t *scanner.Token) *int {
	if t == nil {
		return nil
	}
	return rtPtr(t.Offset)
}

func applyConstructor(f FragmentImpl, node *ast.ConstructorDeclaration) {
	applyNode(f, node, node.Name())
	c := f.(ConstructorFragmentImpl)
	c.SetNewKeywordOffset(offsetOf(node.NewKeyword()))
	c.SetFactoryKeywordOffset(offsetOf(node.FactoryKeyword()))
	var typeNameOffset, nameEnd *int
	if t := node.TypeName(); t != nil {
		typeNameOffset, nameEnd = rtPtr(t.Offset()), rtPtr(t.End())
	}
	c.SetTypeNameOffset(typeNameOffset)
	c.SetPeriodOffset(offsetOf(node.Period()))
	if node.Name() != nil {
		nameEnd = endOf(node.Name())
	}
	c.SetNameEnd(nameEnd)
	c.SetThisKeywordOffset(nil)
	applyFormalParameters(fragmentsOf(c.FormalParameters()), node.Parameters())
}

func applyPrimaryConstructor(f FragmentImpl, node *ast.PrimaryConstructorDeclaration, body *ast.PrimaryConstructorBody) {
	var name, period *scanner.Token
	if cn := node.ConstructorName(); cn != nil {
		name, period = cn.Name(), cn.Period()
	}
	var doc *string
	if body != nil {
		doc = docOf(body)
	}
	setRange(f, node.Offset(), node.Offset(), node.Length(), offsetIfNotEmpty(name), doc)
	c := f.(ConstructorFragmentImpl)
	c.SetNewKeywordOffset(nil)
	c.SetFactoryKeywordOffset(nil)
	c.SetTypeNameOffset(rtPtr(node.TypeName().Offset))
	c.SetPeriodOffset(offsetOf(period))
	if name != nil {
		c.SetNameEnd(endOf(name))
	} else {
		c.SetNameEnd(endOf(node.TypeName()))
	}
	if body != nil {
		c.SetThisKeywordOffset(rtPtr(body.ThisKeyword().Offset))
	} else {
		c.SetThisKeywordOffset(nil)
	}
	headerOffset := node.FormalParameters().Offset()
	if cn := node.ConstructorName(); cn != nil {
		headerOffset = cn.Offset()
	}
	c.SetPrimaryHeaderCodeRange(NewSourceRange(headerOffset, node.End()-headerOffset))
	if body != nil {
		c.SetPrimaryBodyCodeRange(NewSourceRange(body.Offset(), body.Length()))
	} else {
		c.SetPrimaryBodyCodeRange(nil)
	}

	applyFormalParameters(fragmentsOf(c.FormalParameters()), node.FormalParameters())
}
