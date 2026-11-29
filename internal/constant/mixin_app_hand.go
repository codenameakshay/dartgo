package constant

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	. "github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// The `super(...)` initializer of a mixin application constructor
// (ClassElementImpl._buildMixinAppConstructors), which constant evaluation of
// such a constructor runs.
func init() {
	SyntheticSuperInvocationFactory = func(superConstructor InternalConstructorElement, parameters []FormalParameterElementImpl) ConstructorInitializer {
		var arguments []ast.Argument
		for _, p := range parameters {
			name := ""
			if n := p.Name(); n != nil {
				name = *n
			}
			id := ast.NewSimpleIdentifier(scanner.NewStringTokenImplFromString(scanner.TokenTypeString, name, -1, nil))
			id.SetElement(p)
			id.SetStaticType(p.Type().(TypeImpl))
			arguments = append(arguments, id)
		}
		var period *scanner.Token
		var constructorName *ast.SimpleIdentifier
		if n := superConstructor.Name(); n != nil && *n != "new" {
			period = scanner.NewToken(scanner.TokenTypePeriod, 0, nil)
			constructorName = ast.NewSimpleIdentifier(scanner.NewStringTokenImplFromString(scanner.TokenTypeString, *n, -1, nil))
			constructorName.SetElement(superConstructor.BaseElement())
		}
		invocation := ast.NewSuperConstructorInvocation(
			ast.NewArgumentList(arguments, scanner.NewToken(scanner.TokenTypeOpenParen, 0, nil), scanner.NewToken(scanner.TokenTypeCloseParen, 0, nil)),
			constructorName, period, scanner.NewKeywordToken(scanner.KeywordSuper, 0, nil))
		ast.LinkNodeTokens(invocation)
		invocation.SetElement(superConstructor.BaseElement().(InternalConstructorElement))
		return invocation
	}
}
