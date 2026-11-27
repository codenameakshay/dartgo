package main

import (
	"bytes"
	"fmt"
	"os"
	"runtime/debug"

	"github.com/codenameakshay/dartgo/internal/parser"
	"github.com/codenameakshay/dartgo/internal/parser/testlistener"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// parserThrew ends the trace of a file the parser panics on, like oracle/bin/parse.dart.
const parserThrew = "// PARSER THREW\n"

// features enables what the parser oracle enables: the scanner's configuration
// plus every experiment that is on by default.
type features struct{}

func (features) IsExperimentEnabled(flag parser.ExperimentalFlag) bool {
	switch flag {
	case parser.ExperimentalFlagTripleShift:
		return true
	case parser.ExperimentalFlagAugmentations:
		return false
	}
	return flag.IsEnabledByDefault()
}

// parseUnit parses tokens and reports whether the parser panicked, which is
// what an exception in the Dart parser becomes.
func parseUnit(listener parser.Listener, tokens *scanner.Token, experiments parser.ExperimentalFeatures) (threw bool) {
	defer func() {
		if r := recover(); r != nil {
			if os.Getenv("DARTGO_DEBUG") != "" {
				fmt.Fprintf(os.Stderr, "panic: %v\n%s", r, debug.Stack())
			}
			threw = true
		}
	}()
	parser.NewParser(listener, experiments, true).ParseUnit(tokens)
	return false
}

// parseTrace scans and parses data and returns the event trace.
func parseTrace(data []byte) string {
	result := scanner.Scan(data, parser.BuildScannerConfiguration(features{}), true, nil, false)
	listener := testlistener.NewParserTestListener(false)
	threw := parseUnit(listener, result.Tokens, features{})
	trace := listener.Sb().String()
	if threw {
		trace += parserThrew
	}
	return trace
}

func parseDump(b []byte, data []byte) ([]byte, int) {
	b = append(b, parseTrace(data)...)
	return b, bytes.Count(b, []byte{'\n'})
}
