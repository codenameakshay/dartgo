package main

import (
	"path/filepath"
	"testing"

	"github.com/codenameakshay/dartgo/internal/libgraph"
	"github.com/codenameakshay/dartgo/internal/link"
	"github.com/codenameakshay/dartgo/internal/project"
)

func TestConstantFieldsUseDartStringOrder(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	dir := writeDiagsFixture(t, map[string]string{"test.dart": `const value = (豈: 1, 𐐀: 2);
class C {
  final int 豈, 𐐀;
  const C(this.豈, this.𐐀);
}
const object = C(1, 2);
`})
	path := filepath.Join(dir, "test.dart")
	ctx := libgraph.NewContext(project.Locate(dir)[0], sdk, nil)
	texts, err := resolvedUnitTexts(link.NewShared(), libgraph.New(ctx), []string{path}, constsUnitText)
	if err != nil {
		t.Fatal(err)
	}
	const want = `variable value [6, 27)
  Record({int 𐐀, int 豈})
    namedFields
      𐐀: int 2
      豈: int 1
    variable: test.dart::@topLevelVariable::value
variable object [94, 110)
  C
    𐐀: int 2
    豈: int 1
    constructorInvocation
      constructor: test.dart::@class::C::@constructor::new
      positionalArguments
        0: int 1
        1: int 2
    variable: test.dart::@topLevelVariable::object
`
	if got := texts[path]; got != want {
		t.Errorf("consts dump:\n%s\nwant:\n%s", got, want)
	}
}
