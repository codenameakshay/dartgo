package oracleprint

import (
	. "github.com/codenameakshay/dartgo/internal/model"
	"strings"
	"testing"
)

func TestPrimaryConstructorRanges(t *testing.T) {
	l := newLib(testLibraryUri)
	f, e := l.addClass("C", 6, 0)
	c := NewConstructorFragmentImpl("new")
	c.SetIsOriginDeclaration(true)
	c.SetTypeName(ptr("C"))
	c.SetPrimaryHeaderCodeRange(NewSourceRange(6, 8))
	c.SetPrimaryBodyCodeRange(NewSourceRange(16, 4))
	f.AddConstructor(c)
	NewConstructorElementImpl(c, ptr("new"), e.Reference().(MemberContainerReference).DeclareConstructor("new"))
	got := printLib(l, NewConfig())
	header := strings.Index(got, "primaryHeaderCodeRange: 6 + 8")
	body := strings.Index(got, "primaryBodyCodeRange: 16 + 4")
	if header < 0 || body < header {
		t.Fatalf("missing primary ranges:\n%s", got)
	}
	c.SetPrimaryHeaderCodeRange(nil)
	c.SetPrimaryBodyCodeRange(nil)
	if text := printLib(l, NewConfig()); strings.Contains(text, "CodeRange:") {
		t.Fatalf("absent ranges printed:\n%s", text)
	}
}

func TestDifferentGetterAndSetterInferenceErrorText(t *testing.T) {
	var text strings.Builder
	writer := new_Element2Writer(NewConfig(), nil, NewTreeStringSink("", &text))
	writer._writeTypeInferenceError(NewTopLevelInferenceErrorDifferentGetterAndSetterTypes("int", "String"))
	want := "typeInferenceError: differentGetterAndSetterTypes\n  getterType: int\n  setterType: String\n"
	if text.String() != want {
		t.Fatalf("got %q, want %q", text.String(), want)
	}
}
