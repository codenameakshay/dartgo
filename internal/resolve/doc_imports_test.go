package resolve

import (
	"github.com/codenameakshay/dartgo/internal/astbuilder"
	"github.com/codenameakshay/dartgo/internal/features"
	. "github.com/codenameakshay/dartgo/internal/model"
	"testing"
)

type docSource string

func (s docSource) Uri() string      { return string(s) }
func (s docSource) FullName() string { return string(s) }
func (s docSource) Hash() int        { return 0 }

type docFragment struct {
	LibraryFragmentImpl
	source Source
}

func (f *docFragment) Source() Source { return f.source }

type docLibrary struct {
	LibraryElementImpl
	fragment Fragment
}

func (l *docLibrary) FirstFragment() Fragment { return l.fragment }

func TestDocImportBindingAfterUnresolvedImport(t *testing.T) {
	fs := features.Latest()
	parsed := astbuilder.ParseFile("/// @docImport 'missing.dart';\n/// @docImport 'foo.dart' show A;\nlibrary;", fs, fs, features.Version{Major: 3, Minor: 14})
	fragment := &docFragment{source: docSource("package:test/test.dart")}
	imported := &docLibrary{fragment: &docFragment{source: docSource("package:test/foo.dart")}}
	imports := bindDocImports(parsed.Unit, fragment, []LibraryElement{imported}, nil)
	if len(imports) != 2 {
		t.Fatal("unresolved imports must retain their place in the documentation scope")
	}
	docs := parsed.Unit.Directives().At(0).(LibraryDirectiveImpl).DocumentationComment().DocImports()
	if docs[0].Import.LibraryImport().ImportedLibrary() != nil {
		t.Fatal("unresolved import bound to the following library")
	}
	got := docs[1].Import.LibraryImport()
	if got == nil || got.ImportedLibrary() != imported {
		t.Fatal("resolved import was not bound")
	}
	if len(got.Combinators()) != 1 {
		t.Fatal("show combinator was lost")
	}
}
