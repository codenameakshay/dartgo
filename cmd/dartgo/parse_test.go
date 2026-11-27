package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/parser"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

func TestParseTrace(t *testing.T) {
	trace := parseTrace([]byte("class A { void f() { var x = 1 + 2; } }\n"))
	if !strings.HasPrefix(trace, "beginCompilationUnit(class)\n  beginMetadataStar(class)\n") {
		t.Fatalf("unexpected start of trace:\n%s", trace)
	}
	if !strings.HasSuffix(trace, "endCompilationUnit(1, )\n") {
		t.Fatalf("unexpected end of trace:\n%s", trace)
	}
}

type panickingListener struct{ parser.NopListener }

func (*panickingListener) BeginCompilationUnit(token *scanner.Token) { panic("boom") }

func TestParseUnitRecoversFromPanic(t *testing.T) {
	result := scanner.Scan([]byte("var x = 1;\n"), parser.BuildScannerConfiguration(features{}), true, nil, false)
	if !parseUnit(&panickingListener{}, result.Tokens, features{}) {
		t.Fatal("parseUnit() = false, want true for a listener that panics")
	}
}

func TestRunHashParse(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"a.dart":     "var a = 1;\n",
		"sub/b.dart": "class B { int f() => 1; }\n",
		"bad.dart":   "class { ) ]\n",
	} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var first, second bytes.Buffer
	if err := runHash(&first, dir, parseDump); err != nil {
		t.Fatal(err)
	}
	if err := runHash(&second, dir, parseDump); err != nil {
		t.Fatal(err)
	}
	if first.String() != second.String() {
		t.Fatalf("runHash() is not deterministic:\n%s\n%s", first.String(), second.String())
	}
	if lines := strings.Count(first.String(), "\n"); lines != 3 {
		t.Fatalf("runHash() printed %d lines, want 3:\n%s", lines, first.String())
	}
}
