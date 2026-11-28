package parser

import "github.com/codenameakshay/dartgo/internal/scanner"

type parseMode uint8

const (
	parseFull parseMode = iota
	parseClassMembers
	parseTopLevel
)

// NewClassMemberParser parses member signatures but skips function bodies.
func NewClassMemberParser(listener Listener, features ExperimentalFeatures, useImplicitCreationExpression bool) *Parser {
	p := NewParser(listener, features, useImplicitCreationExpression)
	p.mode = parseClassMembers
	return p
}

// NewTopLevelParser emits no class, mixin, or extension body events. Like the
// SDK's TopLevelParser, the declaration ends at the opening brace.
func NewTopLevelParser(listener Listener, features ExperimentalFeatures, useImplicitCreationExpression bool) *Parser {
	p := NewParser(listener, features, useImplicitCreationExpression)
	p.mode = parseTopLevel
	return p
}

func (p *Parser) skipExpression(token *scanner.Token) *scanner.Token {
	if p.skipParser == nil {
		p.skipParser = NewParser(NewErrorDelegationListener(p.Listener), p.ExperimentalFeatures, p.UseImplicitCreationExpression)
	}
	skip := p.skipParser
	skip.MayParseFunctionExpressions = p.MayParseFunctionExpressions
	skip.AsyncState = p.AsyncState
	skip.LoopState = p.LoopState
	return skip.ParseExpression(token)
}

// SetSkipDeclarationBodies makes declaration-level block bodies outside mixins
// empty blocks; the caller must pass a token stream the scanner reported clean.
func (p *Parser) SetSkipDeclarationBodies(skip bool) { p.skipDeclarationBodies = skip }

func (p *Parser) parseDeclarationBody(token *scanner.Token, allowAbstract bool) *scanner.Token {
	if p.skipDeclarationBodies && !p.inMixin && p.mode == parseFull {
		if begin := nonNull(token.Next); begin.IsA(scanner.TokenTypeOpenCurlyBracket) {
			if end := begin.EndGroup(); end != nil && !end.IsSynthetic() {
				p.Listener.BeginBlockFunctionBody(begin)
				p.Listener.EndBlockFunctionBody(0, begin, end)
				return end
			}
		}
	}
	return p.ParseFunctionBody(token, false, allowAbstract)
}
