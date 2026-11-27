package parser

import (
	"slices"
	"testing"

	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

type outlineListener struct {
	NopListener
	bodies, diagnostics []string
	literals            int
	classEnd            *scanner.Token
}

func (l *outlineListener) HandleFunctionBodySkipped(begin, end *scanner.Token, _ bool) {
	l.bodies = append(l.bodies, begin.Lexeme()+end.Lexeme())
}

func (l *outlineListener) HandleLiteralInt(*scanner.Token) { l.literals++ }

func (l *outlineListener) EndClassDeclaration(_, end *scanner.Token) { l.classEnd = end }

func (l *outlineListener) HandleRecoverableError(message *diag.Message, _, _ *scanner.Token) {
	l.diagnostics = append(l.diagnostics, message.Code.Name)
}

func TestOutlineParsersSkipBodiesAndPreserveRecovery(t *testing.T) {
	const source = `class C { int member() { return 1; } } int f() => 2; int bad() => 3 + ;`
	features := errorListenerTestFeatures{}
	tokens := scanner.Scan([]byte(source), BuildScannerConfiguration(features), false, nil, false).Tokens
	listener := &outlineListener{}
	end := NewClassMemberParser(listener, features, true).ParseUnit(tokens)
	want := []string{"{}", "=>;", "=>;"}
	if !end.IsEOF() || !slices.Equal(listener.bodies, want) || listener.literals != 0 {
		t.Fatalf("end=%s, skipped=%v, literal events=%d; want EOF, %v, 0", end, listener.bodies, listener.literals, want)
	}
	if !slices.Equal(listener.diagnostics, []string{"ExpectedIdentifier"}) {
		t.Fatalf("diagnostics = %v, want ExpectedIdentifier", listener.diagnostics)
	}
}

func TestTopLevelParserPreservesSDKClassBoundary(t *testing.T) {
	features := errorListenerTestFeatures{}
	tokens := scanner.Scan([]byte(`class C { int member() { return 1; } }`), BuildScannerConfiguration(features), false, nil, false).Tokens
	listener := &outlineListener{}
	next := NewTopLevelParser(listener, features, true).ParseTopLevelDeclaration(tokens)
	if listener.classEnd == nil || listener.classEnd.Lexeme() != "{" || listener.classEnd.Next != next || next.Lexeme() != "int" {
		t.Fatalf("end class=%v, next=%v; want opening brace followed by the first member", listener.classEnd, next)
	}
	if len(listener.bodies) != 0 || listener.literals != 0 {
		t.Fatalf("class contents emitted events: skipped=%v, literals=%d", listener.bodies, listener.literals)
	}
}
