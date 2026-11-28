package ast

import (
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

func init() { model.SyntheticSuperInvocationFactory = syntheticSuperInvocation }

func syntheticStringIdentifier(name *string) *SimpleIdentifier {
	lexeme := "new"
	if name != nil {
		lexeme = *name
	}
	return NewSimpleIdentifier(scanner.NewStringTokenImplFromString(scanner.TokenTypeString, lexeme, -1, nil))
}

// syntheticSuperInvocation is the `super(...)` initializer of a mixin
// application constructor, as ClassElementImpl._buildMixinAppConstructors builds it.
func syntheticSuperInvocation(superConstructor model.InternalConstructorElement, parameters []model.FormalParameterElementImpl) model.ConstructorInitializer {
	var arguments []Argument
	for _, p := range parameters {
		name := ""
		if n := p.Name(); n != nil {
			name = *n
		}
		id := syntheticStringIdentifier(&name)
		id.SetElement(p)
		if t, ok := p.Type().(model.TypeImpl); ok {
			id.SetStaticType(t)
		}
		arguments = append(arguments, id)
	}
	base, _ := superConstructor.BaseElement().(model.ConstructorElementImpl)
	var period *scanner.Token
	var constructorName *SimpleIdentifier
	if n := superConstructor.Name(); n == nil || *n != "new" {
		period = scanner.NewToken(scanner.TokenTypePeriod, 0, nil)
		constructorName = syntheticStringIdentifier(n)
		constructorName.SetElement(base)
	}
	invocation := NewSuperConstructorInvocation(
		NewArgumentList(arguments, scanner.NewToken(scanner.TokenTypeOpenParen, 0, nil), scanner.NewToken(scanner.TokenTypeCloseParen, 0, nil)),
		constructorName, period, scanner.NewKeywordToken(scanner.KeywordSuper, 0, nil))
	LinkNodeTokens(invocation)
	invocation.SetElement(base)
	return invocation
}
