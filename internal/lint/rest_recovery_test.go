package lint

import (
	"testing"

	"github.com/codenameakshay/dartgo/internal/astbuilder"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/libanalyzer"
)

func TestRestRulesOnIncompleteCode(t *testing.T) {
	names := []string{"avoid_null_checks_in_equality_operators", "avoid_private_typedef_functions",
		"avoid_types_on_closure_parameters", "migrate_design_widgets", "omit_local_variable_types",
		"omit_obvious_local_variable_types", "omit_obvious_property_types", "one_member_abstracts",
		"prefer_double_quotes", "prefer_final_parameters", "public_member_api_docs", "unnecessary_final",
		"use_if_null_to_convert_nulls_to_bools", "always_use_package_imports"}
	for _, source := range []string{
		"", "class", "class C {", "class C { bool operator ==(", "class C { bool operator ==(other) => other?.",
		"void f(", "void f() { for (final", "void f() { for (final x in", "void f() { final",
		"typedef _F =", "typedef _F = void Function(", "extension on int {", "enum E {",
		"mixin M {", "var x = true ==", "var x = (int", "import", "/// docs\nfinal x =",
	} {
		t.Run(source, func(t *testing.T) {
			set := features.Latest()
			parsed := astbuilder.ParseFile(source, set, set, features.Version{Major: 3, Minor: 13})
			if parsed.Threw || parsed.Unit == nil {
				t.Fatalf("parser failed on %q", source)
			}
			file := &libanalyzer.File{Path: "test.dart", Content: source, Unit: parsed.Unit, Reporter: diagnostic.NewReporter()}
			_, err := libanalyzer.Analyze(&libanalyzer.Library{Files: []*libanalyzer.File{file}, Options: testOptions{rules: names}}, nil)
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
