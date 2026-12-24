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

// SetSkipDeclarationBodies enables outlining. The caller must pass a token
// stream the scanner reported clean.
func (p *Parser) SetSkipDeclarationBodies(skip bool) { p.skipDeclarationBodies = skip }

// BodyUse is what outlining did with a declaration body.
type BodyUse uint8

const (
	BodyParsed  BodyUse = iota
	BodySkipped         // the listener got an empty body
	// BodySuper is a method body parsed only because it has a super reference.
	BodySuper
)

// OnDeclarationBody calls f for each declaration body while outlining, with its first
// token, and its last one unless use is BodyParsed.
func (p *Parser) OnDeclarationBody(f func(begin, end *scanner.Token, use BodyUse)) {
	p.onDeclarationBody = f
}

func (p *Parser) declarationBody(begin, end *scanner.Token, use BodyUse) {
	if p.onDeclarationBody != nil {
		p.onDeclarationBody(begin, end, use)
	}
}

func (p *Parser) parseDeclarationBody(token *scanner.Token, allowAbstract, preserveSuper bool) *scanner.Token {
	begin := nonNull(token.Next)
	if p.skipDeclarationBodies && !p.inMixin && p.mode == parseFull {
		if begin.IsA(scanner.TokenTypeOpenCurlyBracket) {
			if end := begin.EndGroup(); end != nil && !end.IsSynthetic() {
				if !preserveSuper || !bodyHasSuper(begin, end) {
					p.Listener.BeginBlockFunctionBody(begin)
					p.Listener.EndBlockFunctionBody(0, begin, end)
					p.declarationBody(begin, end, BodySkipped)
					return end
				}
				p.declarationBody(begin, end, BodySuper)
				return p.ParseFunctionBody(token, false, allowAbstract)
			}
		} else if begin.IsA(scanner.TokenTypeFunction) {
			if end := findExpressionBodySemicolon(begin, preserveSuper); end != nil {
				p.Listener.HandleLiteralNull(begin)
				p.Listener.HandleExpressionFunctionBody(begin, end)
				p.declarationBody(begin, end, BodySkipped)
				return end
			}
			if end := findExpressionBodySemicolon(begin, false); preserveSuper && end != nil {
				p.declarationBody(begin, end, BodySuper)
				return p.ParseFunctionBody(token, false, allowAbstract)
			}
		}
	}
	p.declarationBody(begin, nil, BodyParsed)
	return p.ParseFunctionBody(token, false, allowAbstract)
}

// findExpressionBodySemicolon finds the terminating semicolon of a clean `=> expr;`
// declaration body, returning nil to fall back to full parsing on any ambiguity,
// missing semicolon, or super reference when preserveSuper is set.
func findExpressionBodySemicolon(arrow *scanner.Token, preserveSuper bool) *scanner.Token {
	t := arrow.Next
	if t == nil || t.IsEOF() || t.IsA(scanner.TokenTypeSemicolon) {
		return nil
	}
	prevTok := arrow
	prevAtom := false
	for t != nil && !t.IsEOF() {
		if t.IsA(scanner.TokenTypeSemicolon) {
			return t
		}
		if t.IsBeginToken() {
			if end := t.EndGroup(); end != nil && !end.IsSynthetic() {
				if preserveSuper && bodyHasSuper(t, end) {
					return nil
				}
				prevTok = end
				prevAtom = end.IsA(scanner.TokenTypeCloseParen) ||
					end.IsA(scanner.TokenTypeCloseSquareBracket) ||
					end.IsA(scanner.TokenTypeCloseCurlyBracket) ||
					end.IsA(scanner.TokenTypeGt) ||
					end.IsA(scanner.TokenTypeGtGt) ||
					end.IsA(scanner.TokenTypeGtGtGt)
				t = end.Next
				continue
			}
			if !t.IsA(scanner.TokenTypeLt) {
				return nil
			}
		}
		if t.IsA(scanner.TokenTypeCloseCurlyBracket) ||
			t.IsA(scanner.TokenTypeCloseParen) ||
			t.IsA(scanner.TokenTypeCloseSquareBracket) ||
			t.IsA(scanner.TokenTypeAt) {
			return nil
		}
		if t.IsA(scanner.TokenTypeFunction) {
			if !prevTok.IsA(scanner.TokenTypeCloseParen) {
				return nil
			}
			prevTok = t
			prevAtom = false
			t = t.Next
			continue
		}
		if kw := t.Keyword(); kw != nil {
			if preserveSuper && kw == scanner.KeywordSuper {
				return nil
			}
			if prevAtom && kw != scanner.KeywordIs && kw != scanner.KeywordAs {
				return nil
			}
			switch kw {
			case scanner.KeywordClass, scanner.KeywordEnum, scanner.KeywordVar, scanner.KeywordFinal,
				scanner.KeywordReturn, scanner.KeywordWhile, scanner.KeywordDo, scanner.KeywordTry,
				scanner.KeywordFor, scanner.KeywordIf, scanner.KeywordBreak, scanner.KeywordContinue,
				scanner.KeywordAssert, scanner.KeywordWith, scanner.KeywordExtends, scanner.KeywordImplements,
				scanner.KeywordImport, scanner.KeywordExport, scanner.KeywordPart, scanner.KeywordLibrary,
				scanner.KeywordTypedef, scanner.KeywordStatic, scanner.KeywordAbstract,
				scanner.KeywordExternal, scanner.KeywordFactory,
				scanner.KeywordVoid, scanner.KeywordLate, scanner.KeywordCovariant,
				scanner.KeywordMixin, scanner.KeywordExtension, scanner.KeywordOperator,
				scanner.KeywordGet, scanner.KeywordSet:
				return nil
			}
			prevTok = t
			prevAtom = kw == scanner.KeywordThis || kw == scanner.KeywordTrue ||
				kw == scanner.KeywordFalse || kw == scanner.KeywordNull || kw == scanner.KeywordSuper ||
				(kw.IsBuiltInOrPseudo() && kw != scanner.KeywordAs && kw != scanner.KeywordAwait && kw != scanner.KeywordYield)
			t = t.Next
			continue
		}
		switch t.Type {
		case scanner.TokenTypeIdentifier:
			if prevAtom {
				return nil
			}
			prevAtom = true
		case scanner.TokenTypeInt, scanner.TokenTypeIntWithSeparators,
			scanner.TokenTypeDouble, scanner.TokenTypeDoubleWithSeparators,
			scanner.TokenTypeHexadecimal, scanner.TokenTypeHexadecimalWithSeparators:
			if prevAtom {
				return nil
			}
			prevAtom = true
		case scanner.TokenTypeString, scanner.TokenTypeIndex, scanner.TokenTypeQuestion:
			prevAtom = true
		case scanner.TokenTypeBang, scanner.TokenTypePlusPlus, scanner.TokenTypeMinusMinus:
			// Postfix `!`, `++`, `--` preserve prevAtom; prefix variants keep prevAtom false.
		default:
			prevAtom = false
		}
		prevTok = t
		t = t.Next
	}
	return nil
}

// The linker derives invokesSuperSelf from the AST, including parser recovery.
func bodyHasSuper(begin, end *scanner.Token) bool {
	for t := begin.Next; t != nil && t != end && !t.IsA(scanner.TokenTypeEof); t = t.Next {
		if t.Keyword() == scanner.KeywordSuper {
			return true
		}
	}
	return false
}
