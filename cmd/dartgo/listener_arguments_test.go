package main

import (
	"fmt"
	"testing"

	"github.com/codenameakshay/dartgo/internal/parser/testlistener"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

func suiteListenerArguments(data []byte, explicit map[string]bool) ([]byte, error) {
	result, f := scanParserSuite(data, explicit)
	listener := testlistener.NewParserTestListener(false)
	ids := map[*scanner.Token]int{}
	var seen []byte
	listener.OnSeen = func(token *scanner.Token) {
		if token == nil {
			seen = append(seen, "null\n"...)
			return
		}
		id, ok := ids[token]
		if !ok {
			id = len(ids)
			ids[token] = id
		}
		seen = fmt.Appendf(seen, "%d\t%d\t%s\t%t\n", id, token.Offset, token.Type.Name, token.IsSynthetic())
	}
	if parseUnit(listener, result.Tokens, f) {
		listener.Sb().WriteString(parserThrew)
	}
	trace := append([]byte(listener.Sb().String()), "// TOKEN ARGUMENTS\n"...)
	return append(trace, seen...), nil
}

func TestListenerArgumentParity(t *testing.T) {
	checkParserCorpus(t, "args", suiteListenerArguments)
}
