package lint

import (
	"regexp"
	"strings"
	"sync"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

var lowerCamel = sync.OnceValue(func() *regexp.Regexp {
	return regexp.MustCompile(`^_*[?$a-z][a-z\d?$]*(?:(?:[A-Z]|_\d)[a-z\d?$]*)*_?$`)
})

func lowerCamelCase(name string) bool {
	return name == "_" || len(name) == 1 && name[0] >= '@' && name[0] <= 'Z' || lowerCamel().MatchString(name)
}

func augmented(n ast.Node) bool {
	a, ok := n.(interface{ AugmentKeyword() *scanner.Token })
	return ok && a.AugmentKeyword() != nil
}

func fieldNameShortcut(n ast.Node) bool {
	if _, ok := n.(*ast.NullCheckPattern); ok {
		n = n.Parent()
	}
	if _, ok := n.(*ast.NullAssertPattern); ok {
		n = n.Parent()
	}
	p, ok := n.(*ast.PatternField)
	return ok && p.Name() != nil && p.Name().Name() == nil
}

func registerNames() {
	define(codeCamelCaseTypes.Name, func(r *registry) {
		namePart := func(c *context, node ast.Node, p ast.ClassNamePart) {
			if p != nil && !augmented(node) {
				checkName(c, codeCamelCaseTypes, p.TypeName(), camelCase().MatchString)
			}
		}
		on(r, func(c *context, n *ast.ClassDeclaration) { namePart(c, n, n.NamePart()) })
		on(r, func(c *context, n *ast.EnumDeclaration) { namePart(c, n, n.NamePart()) })
		on(r, func(c *context, n *ast.ExtensionTypeDeclaration) { namePart(c, n, n.NamePart()) })
		on(r, func(c *context, n *ast.ClassTypeAlias) {
			checkName(c, codeCamelCaseTypes, n.Name(), camelCase().MatchString)
		})
		on(r, func(c *context, n *ast.FunctionTypeAlias) {
			checkName(c, codeCamelCaseTypes, n.Name(), camelCase().MatchString)
		})
		on(r, func(c *context, n *ast.GenericTypeAlias) {
			checkName(c, codeCamelCaseTypes, n.Name(), camelCase().MatchString)
		})
		on(r, func(c *context, n *ast.MixinDeclaration) {
			if !augmented(n) {
				checkName(c, codeCamelCaseTypes, n.Name(), camelCase().MatchString)
			}
		})
	})
	define(codeConstantIdentifierNames.Name, func(r *registry) {
		check := func(c *context, name *scanner.Token) { checkName(c, codeConstantIdentifierNames, name, lowerCamelCase) }
		on(r, func(c *context, n *ast.DeclaredVariablePattern) {
			if !fieldNameShortcut(n.Parent()) {
				check(c, n.Name())
			}
		})
		on(r, func(c *context, n *ast.EnumConstantDeclaration) {
			if !augmented(n) {
				check(c, n.Name())
			}
		})
		on(r, func(c *context, n *ast.VariableDeclarationList) {
			if augmented(n.Parent()) {
				return
			}
			for _, v := range n.Variables().Slice() {
				if v.IsConst() {
					check(c, v.Name())
				}
			}
		})
	})
	define(codeNonConstantIdentifierNames.Name, func(r *registry) {
		check := func(c *context, name *scanner.Token) {
			checkName(c, codeNonConstantIdentifierNames, name, lowerCamelCase)
		}
		checkUnderscores := func(c *context, name *scanner.Token) {
			if name != nil && !underscores(name.Lexeme()) {
				check(c, name)
			}
		}
		on(r, func(c *context, n *ast.CatchClause) { catchNames(c, n, checkUnderscores) })
		on(r, func(c *context, n *ast.ConstructorDeclaration) {
			if !augmented(n) {
				checkUnderscores(c, n.Name())
			}
		})
		on(r, func(c *context, n *ast.DeclaredVariablePattern) {
			if !fieldNameShortcut(n.Parent()) {
				check(c, n.Name())
			}
		})
		on(r, func(c *context, n *ast.ForEachPartsWithDeclaration) { check(c, n.LoopVariable().Name()) })
		on(r, func(c *context, n *ast.FormalParameterList) {
			parent := n.Parent()
			if fn, ok := parent.(*ast.FunctionExpression); ok {
				parent = fn.Parent()
			}
			for _, p := range n.Parameters().Slice() {
				_, field := p.(*ast.FieldFormalParameter)
				if !field && !(p.IsNamed() && augmented(parent)) {
					checkUnderscores(c, p.Name())
				}
			}
		})
		on(r, func(c *context, n *ast.FunctionDeclaration) {
			if !augmented(n) {
				check(c, n.Name())
			}
		})
		on(r, func(c *context, n *ast.MethodDeclaration) {
			if !n.IsOperator() && !augmented(n) {
				check(c, n.Name())
			}
		})
		on(r, func(c *context, n *ast.PrimaryConstructorName) {
			if ancestor[*ast.ExtensionTypeDeclaration](n) != nil {
				check(c, n.Name())
			} else {
				checkUnderscores(c, n.Name())
			}
		})
		on(r, func(c *context, n *ast.RecordLiteralNamedField) { check(c, n.Name()) })
		on(r, func(c *context, n *ast.RecordTypeAnnotation) {
			for _, field := range n.PositionalFields().Slice() {
				check(c, field.Name())
			}
			if named := n.NamedFields(); named != nil {
				for _, field := range named.Fields().Slice() {
					check(c, field.Name())
				}
			}
		})
		on(r, func(c *context, n *ast.VariableDeclaration) {
			if !n.IsConst() && !augmented(n.Parent().Parent()) {
				check(c, n.Name())
			}
		})
	})
	define(codeNoLeadingUnderscoresForLocalIdentifiers.Name, func(r *registry) {
		check := func(c *context, name *scanner.Token, node ast.Node, element model.Element) {
			if name != nil && strings.HasPrefix(name.Lexeme(), "_") && !underscores(name.Lexeme()) {
				code := codeNoLeadingUnderscoresForLocalIdentifiers
				// Before Dart 3.14, shadowed local identifiers used the single code.
				if !sdkver.Before(3, 14, 0) && lintRenameShadows(node, element, strings.TrimPrefix(name.Lexeme(), "_")) {
					code = codeNoLeadingUnderscoresForLocalIdentifiersShadowed
				}
				c.report(code, name, name.Lexeme())
			}
		}
		on(r, func(c *context, n *ast.CatchClause) {
			for _, p := range []*ast.CatchClauseParameter{n.ExceptionParameter(), n.StackTraceParameter()} {
				if p != nil {
					check(c, p.Name(), p, declarationElement(p.DeclaredFragment()))
				}
			}
		})
		on(r, func(c *context, n *ast.DeclaredIdentifier) {
			check(c, n.Name(), n, declarationElement(n.DeclaredFragment()))
		})
		on(r, func(c *context, n *ast.DeclaredVariablePattern) {
			if !fieldNameShortcut(n.Parent()) {
				check(c, n.Name(), n, declarationElement(n.DeclaredFragment()))
			}
		})
		on(r, func(c *context, n *ast.FormalParameterList) {
			if primary, ok := n.Parent().(*ast.PrimaryConstructorDeclaration); ok {
				if _, ok := primary.Parent().(*ast.ExtensionTypeDeclaration); ok {
					return
				}
			}
			for _, p := range n.Parameters().Slice() {
				switch p.(type) {
				case *ast.FieldFormalParameter, *ast.SuperFormalParameter:
					return
				}
				if f := p.DeclaredFragment(); f != nil && !sdkver.Before(3, 12, 0) {
					if _, ok := f.Element().(interface{ IsDeclaring() bool }); ok {
						return
					}
				}
				if !p.IsNamed() {
					check(c, p.Name(), p, declarationElement(p.DeclaredFragment()))
				}
			}
		})
		on(r, func(c *context, n *ast.ForPartsWithDeclarations) {
			for _, v := range n.Variables().Variables().Slice() {
				check(c, v.Name(), v, declarationElement(v.DeclaredFragment()))
			}
		})
		on(r, func(c *context, n *ast.VariableDeclarationStatement) {
			for _, v := range n.Variables().Variables().Slice() {
				check(c, v.Name(), v, declarationElement(v.DeclaredFragment()))
			}
		})
		on(r, func(c *context, n *ast.FunctionDeclarationStatement) {
			check(c, n.FunctionDeclaration().Name(), n, declarationElement(n.FunctionDeclaration().DeclaredFragment()))
		})
	})
}

func catchNames(c *context, n *ast.CatchClause, check func(*context, *scanner.Token)) {
	if p := n.ExceptionParameter(); p != nil {
		check(c, p.Name())
	}
	if p := n.StackTraceParameter(); p != nil {
		check(c, p.Name())
	}
}
