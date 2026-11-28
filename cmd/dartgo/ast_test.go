package main

import (
	"testing"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/astbuilder"
	analysisfeatures "github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

func TestPrintTreeDiscardsPartialOutput(t *testing.T) {
	// A missing first token fails after the unit header is already written.
	unit := ast.NewCompilationUnit(nil, nil, nil, scanner.NewEOFToken(0, nil),
		nil, nil, analysisfeatures.LibraryLanguageVersion{}, nil, nil)
	p := &astPrinter{b: []byte("previous\n")}
	if printTree(p, astbuilder.Result{Unit: unit}) {
		t.Fatal("printing a tree without a first token succeeded")
	}
	if got := string(p.b); got != "previous\n" {
		t.Fatalf("failed tree leaked bytes into the dump: %q", got)
	}
}
