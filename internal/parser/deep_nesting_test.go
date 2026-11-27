package parser

import (
	"strings"
	"testing"
	"time"

	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

type deepNestingTestExperiments struct{}

func (deepNestingTestExperiments) IsExperimentEnabled(flag ExperimentalFlag) bool {
	return flag.IsEnabledByDefault()
}

func TestExpressionDepthRecoveryStopsAtEOF(t *testing.T) {
	features := deepNestingTestExperiments{}
	scanned := scanner.Scan([]byte("x"), BuildScannerConfiguration(features), false, nil, false)
	p := NewParser(&NopListener{}, features, false)
	p.ExpressionDepth = 501
	done := make(chan *scanner.Token, 1)
	go func() { done <- p.ParseExpression(scanned.Tokens.Previous) }()
	select {
	case recovered := <-done:
		if !recovered.IsSynthetic() || !recovered.Next.IsEOF() {
			t.Fatal("expected recovery to insert an identifier before EOF")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("expression recovery kept advancing on the self-linked EOF token")
	}
}

func TestDeepNestingRecovers(t *testing.T) {
	const depth = 10_000
	tests := []struct {
		name   string
		source string
	}{
		{
			name:   "closed parentheses",
			source: "void f() { " + strings.Repeat("(", depth) + "1" + strings.Repeat(")", depth) + "; }",
		},
		{
			name:   "unclosed parentheses at eof",
			source: "void f() { " + strings.Repeat("(", depth) + "1",
		},
		{
			name:   "nested blocks",
			source: "void f() { " + strings.Repeat("{", depth) + strings.Repeat("}", depth) + " }",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			finished := make(chan []*ParserError, 1)
			go func() {
				configuration := BuildScannerConfiguration(deepNestingTestExperiments{})
				scanned := scanner.Scan([]byte(test.source), configuration, true, nil, true)
				finished <- Parse(scanned.Tokens, deepNestingTestExperiments{}, false)
			}()

			var errors []*ParserError
			select {
			case errors = <-finished:
			case <-time.After(10 * time.Second):
				t.Fatal("parser did not recover from 10,000 nested delimiters")
			}

			for _, parseError := range errors {
				if parseError.Message == diag.StackOverflow {
					return
				}
			}
			t.Fatal("expected a stack-overflow recovery diagnostic")
		})
	}
}
