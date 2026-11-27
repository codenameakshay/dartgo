package main

import (
	"strconv"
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
		seen = append(strconv.AppendInt(seen, int64(id), 10), '\t')
		seen = append(strconv.AppendInt(seen, int64(token.Offset), 10), '\t')
		seen = append(seen, token.Type.Name...)
		seen = append(seen, '\t')
		seen = append(strconv.AppendBool(seen, token.IsSynthetic()), '\n')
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
